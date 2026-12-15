package smb

import (
	"context"
	"testing"
)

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
