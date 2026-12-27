package smb

import (
	"context"
	"fmt"

	"smblens/internal/journal"
	"smblens/internal/netapi"
)

// PlanResult categorizes selected keys after revalidation against a fresh snapshot.
type PlanResult struct {
	Ready []OpenFile // matched and safe to close
	Gone  []FileKey  // no longer present
	Stale []FileKey  // ID reused by different path/user
}

// backend abstracts the WinAPI calls so planning/execution can be unit-tested.
type backend interface {
	EnumOpenFiles(server string) ([]netapi.File, error)
	CloseOpenFile(server string, fileID uint32) error
}

type netapiBackend struct{}

func (netapiBackend) EnumOpenFiles(server string) ([]netapi.File, error) {
	return netapi.EnumOpenFiles(server)
}

func (netapiBackend) CloseOpenFile(server string, fileID uint32) error {
	return netapi.CloseOpenFile(server, fileID)
}

var defaultBackend backend = netapiBackend{}

// BuildPlan revalidates selected keys against a fresh enumeration.
// This is the critical safety step before CloseOpenFile.
func BuildPlan(ctx context.Context, server string, selected []FileKey) (*PlanResult, error) {
	return buildPlan(ctx, defaultBackend, server, selected)
}

func buildPlan(ctx context.Context, api backend, server string, selected []FileKey) (*PlanResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	fresh, err := api.EnumOpenFiles(server)
	if err != nil {
		return nil, fmt.Errorf("BuildPlan: %w", err)
	}

	byID := make(map[uint32][]netapi.File, len(fresh))
	for _, f := range fresh {
		byID[f.ID] = append(byID[f.ID], f)
	}

	plan := &PlanResult{}
	for _, key := range selected {
		candidates, exists := byID[key.ID]
		if !exists {
			plan.Gone = append(plan.Gone, key)
			continue
		}
		var match *netapi.File
		for i := range candidates {
			if candidates[i].Path == key.Path && candidates[i].User == key.User {
				match = &candidates[i]
				break
			}
		}
		if match == nil {
			plan.Stale = append(plan.Stale, key)
		} else {
			plan.Ready = append(plan.Ready, OpenFile{
				Key:         key,
				Permissions: match.Permissions,
				Locks:       match.Locks,
			})
		}
	}
	return plan, nil
}

// ExecutePlan closes all Ready files sequentially; returns per-file results.
func ExecutePlan(ctx context.Context, server string, plan *PlanResult) []ExecResult {
	return executePlan(ctx, defaultBackend, server, plan)
}

func executePlan(ctx context.Context, api backend, server string, plan *PlanResult) []ExecResult {
	results := make([]ExecResult, 0, len(plan.Ready))
	for _, f := range plan.Ready {
		if ctx.Err() != nil {
			break
		}
		err := api.CloseOpenFile(server, f.Key.ID)
		results = append(results, ExecResult{Key: f.Key, Err: err})
	}
	return results
}

// ExecResult is the outcome of a single close attempt.
type ExecResult struct {
	Key FileKey
	Err error
}

// BuildJournalEntry assembles the audit journal entry for a close operation.
// Shared by GUI and CLI so the audit trail is identical everywhere.
func BuildJournalEntry(server, operator, reason string, attempted int, plan *PlanResult, results []ExecResult) journal.Entry {
	locksByID := make(map[uint32]int, len(plan.Ready))
	for _, f := range plan.Ready {
		locksByID[f.Key.ID] = int(f.Locks)
	}
	var closed, failed, skipped int
	items := make([]journal.Item, 0, len(plan.Ready)+len(plan.Gone)+len(plan.Stale))
	executed := make(map[uint32]bool, len(results))
	for _, r := range results {
		executed[r.Key.ID] = true
		it := journal.Item{ID: r.Key.ID, Path: r.Key.Path, User: r.Key.User, Locks: locksByID[r.Key.ID]}
		if r.Err == nil {
			it.Status = "closed"
			closed++
		} else {
			it.Status = "failed"
			failed++
			it.Error = r.Err.Error()
		}
		items = append(items, it)
	}
	// Ready files not reached because the context was canceled are recorded
	// as skipped so Attempted always equals Closed+Failed+Skipped.
	for _, f := range plan.Ready {
		if executed[f.Key.ID] {
			continue
		}
		skipped++
		items = append(items, journal.Item{
			ID: f.Key.ID, Path: f.Key.Path, User: f.Key.User, Locks: int(f.Locks),
			Status: "skipped", SkipReason: "canceled",
		})
	}
	for _, k := range plan.Gone {
		skipped++
		items = append(items, journal.Item{
			ID: k.ID, Path: k.Path, User: k.User, Status: "skipped", SkipReason: "gone",
		})
	}
	for _, k := range plan.Stale {
		skipped++
		items = append(items, journal.Item{
			ID: k.ID, Path: k.Path, User: k.User, Status: "skipped", SkipReason: "stale",
		})
	}
	return journal.Entry{
		Server: server, Operator: operator, Reason: reason, Attempted: attempted,
		Closed: closed, Failed: failed, Skipped: skipped,
		Items: items,
	}
}
