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

// BuildPlan revalidates selected keys against a fresh enumeration.
// This is the critical safety step before CloseOpenFile.
func BuildPlan(ctx context.Context, server string, selected []FileKey) (*PlanResult, error) {
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}

	fresh, err := netapi.EnumOpenFiles(server)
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
	results := make([]ExecResult, 0, len(plan.Ready))
	for _, f := range plan.Ready {
		if ctx.Err() != nil {
			break
		}
		err := netapi.CloseOpenFile(server, f.Key.ID)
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
	var closed, failed int
	items := make([]journal.Item, 0, len(results)+len(plan.Gone)+len(plan.Stale))
	for _, r := range results {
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
	for _, k := range plan.Gone {
		items = append(items, journal.Item{ID: k.ID, Path: k.Path, User: k.User, Status: "skipped"})
	}
	for _, k := range plan.Stale {
		items = append(items, journal.Item{ID: k.ID, Path: k.Path, User: k.User, Status: "skipped"})
	}
	return journal.Entry{
		Server: server, Operator: operator, Reason: reason, Attempted: attempted,
		Closed: closed, Failed: failed, Skipped: len(plan.Gone) + len(plan.Stale),
		Items: items,
	}
}
