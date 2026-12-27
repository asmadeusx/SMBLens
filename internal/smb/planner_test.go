package smb

import (
	"context"
	"errors"
	"testing"

	"smblens/internal/netapi"
)

type fakeBackend struct {
	files      []netapi.File
	enumErr    error
	enumCalls  int
	closeCalls []uint32
	closeFn    func(id uint32) error
}

func (f *fakeBackend) EnumOpenFiles(string) ([]netapi.File, error) {
	f.enumCalls++
	return f.files, f.enumErr
}

func (f *fakeBackend) CloseOpenFile(_ string, id uint32) error {
	f.closeCalls = append(f.closeCalls, id)
	if f.closeFn != nil {
		return f.closeFn(id)
	}
	return nil
}

func TestPlanResult_EmptySelected(t *testing.T) {
	plan := &PlanResult{}
	if len(plan.Ready) != 0 || len(plan.Gone) != 0 || len(plan.Stale) != 0 {
		t.Fatal("empty plan should have zero entries")
	}
}

func TestExecutePlan_EmptyReady(t *testing.T) {
	plan := &PlanResult{}
	results := ExecutePlan(context.Background(), "", plan)
	if len(results) != 0 {
		t.Fatal("expected no results for empty plan")
	}
}

func TestBuildPlanClassifiesFiles(t *testing.T) {
	fake := &fakeBackend{files: []netapi.File{
		{ID: 1, Path: `C:\a.txt`, User: `DOM\alice`, Permissions: netapi.PermWrite, Locks: 3},
		{ID: 2, Path: `C:\new.txt`, User: `DOM\bob`},
		{ID: 3, Path: `C:\other.txt`, User: `DOM\carol`},
		{ID: 4, Path: `C:\first4.txt`, User: `DOM\dave`},
		{ID: 4, Path: `C:\dup.txt`, User: `DOM\erin`, Locks: 5},
	}}
	selected := []FileKey{
		{ID: 1, Path: `C:\a.txt`, User: `DOM\alice`},
		{ID: 9, Path: `C:\gone.txt`, User: `DOM\zed`},
		{ID: 2, Path: `C:\old.txt`, User: `DOM\bob`},
		{ID: 4, Path: `C:\dup.txt`, User: `DOM\erin`},
		{ID: 3, Path: `C:\other.txt`, User: `DOM\wrong`},
	}

	plan, err := buildPlan(context.Background(), fake, "srv", selected)
	if err != nil {
		t.Fatalf("buildPlan: %v", err)
	}
	if fake.enumCalls != 1 {
		t.Fatalf("enumCalls = %d, want 1", fake.enumCalls)
	}
	if len(plan.Ready) != 2 {
		t.Fatalf("Ready = %d, want 2", len(plan.Ready))
	}
	if plan.Ready[0].Key.ID != 1 || plan.Ready[0].Permissions != netapi.PermWrite || plan.Ready[0].Locks != 3 {
		t.Fatalf("Ready[0] = %+v", plan.Ready[0])
	}
	if plan.Ready[1].Key.ID != 4 || plan.Ready[1].Locks != 5 {
		t.Fatalf("Ready[1] = %+v", plan.Ready[1])
	}
	if len(plan.Gone) != 1 || plan.Gone[0].ID != 9 {
		t.Fatalf("Gone = %+v", plan.Gone)
	}
	if len(plan.Stale) != 2 || plan.Stale[0].ID != 2 || plan.Stale[1].ID != 3 {
		t.Fatalf("Stale = %+v", plan.Stale)
	}
}

func TestBuildPlanContextAndEnumErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	fake := &fakeBackend{}
	if _, err := buildPlan(ctx, fake, "srv", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if fake.enumCalls != 0 {
		t.Fatalf("enumCalls = %d, want 0", fake.enumCalls)
	}

	sentinel := errors.New("enum failed")
	fake = &fakeBackend{enumErr: sentinel}
	if _, err := buildPlan(context.Background(), fake, "srv", nil); !errors.Is(err, sentinel) {
		t.Fatalf("err = %v, want %v", err, sentinel)
	}
}

func TestExecutePlanResultsAndErrors(t *testing.T) {
	denied := errors.New("access denied")
	fake := &fakeBackend{closeFn: func(id uint32) error {
		if id == 2 {
			return denied
		}
		return nil
	}}
	plan := &PlanResult{Ready: []OpenFile{
		{Key: FileKey{ID: 1}},
		{Key: FileKey{ID: 2}},
		{Key: FileKey{ID: 3}},
	}}

	results := executePlan(context.Background(), fake, "srv", plan)
	if len(results) != 3 {
		t.Fatalf("results = %d, want 3", len(results))
	}
	if len(fake.closeCalls) != 3 || fake.closeCalls[0] != 1 || fake.closeCalls[1] != 2 || fake.closeCalls[2] != 3 {
		t.Fatalf("closeCalls = %v", fake.closeCalls)
	}
	if results[0].Err != nil || !errors.Is(results[1].Err, denied) || results[2].Err != nil {
		t.Fatalf("unexpected errors: %+v", results)
	}
}

func TestBuildJournalEntryCanceledAndSkips(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	fake := &fakeBackend{closeFn: func(id uint32) error {
		cancel()
		return nil
	}}
	plan := &PlanResult{
		Ready: []OpenFile{
			{Key: FileKey{ID: 1, Path: `C:\one.txt`, User: `u1`}, Locks: 1},
			{Key: FileKey{ID: 2, Path: `C:\two.txt`, User: `u2`}, Locks: 2},
		},
		Gone:  []FileKey{{ID: 3, Path: `C:\gone.txt`, User: `u3`}},
		Stale: []FileKey{{ID: 4, Path: `C:\stale.txt`, User: `u4`}},
	}

	results := executePlan(ctx, fake, "srv", plan)
	if len(results) != 1 {
		t.Fatalf("results = %d, want 1", len(results))
	}
	if len(fake.closeCalls) != 1 || fake.closeCalls[0] != 1 {
		t.Fatalf("closeCalls = %v", fake.closeCalls)
	}

	entry := BuildJournalEntry("srv", "op", "reason", 4, plan, results)
	if entry.Closed != 1 || entry.Failed != 0 || entry.Skipped != 3 || entry.Attempted != 4 {
		t.Fatalf("counts = %+v", entry)
	}
	if entry.Closed+entry.Failed+entry.Skipped != entry.Attempted {
		t.Fatalf("invariant broken: %+v", entry)
	}
	reasons := map[uint32]string{}
	for _, item := range entry.Items {
		if item.Status == "skipped" {
			reasons[item.ID] = item.SkipReason
		}
	}
	if reasons[2] != "canceled" || reasons[3] != "gone" || reasons[4] != "stale" {
		t.Fatalf("skip reasons = %v", reasons)
	}
	if entry.Items[0].Status != "closed" || entry.Items[0].Locks != 1 {
		t.Fatalf("first item = %+v", entry.Items[0])
	}
}

func TestBuildJournalEntryFailedItem(t *testing.T) {
	plan := &PlanResult{Ready: []OpenFile{
		{Key: FileKey{ID: 7, Path: `C:\x.txt`, User: `u`}, Locks: 2},
	}}
	results := []ExecResult{{Key: plan.Ready[0].Key, Err: errors.New("denied")}}
	entry := BuildJournalEntry("srv", "op", "", 1, plan, results)
	if entry.Failed != 1 || entry.Closed != 0 || entry.Skipped != 0 {
		t.Fatalf("counts = %+v", entry)
	}
	if len(entry.Items) != 1 || entry.Items[0].Status != "failed" || entry.Items[0].Error != "denied" {
		t.Fatalf("items = %+v", entry.Items)
	}
}
