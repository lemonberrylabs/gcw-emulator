package stdlib

import (
	"context"
	"testing"

	"github.com/lemonberrylabs/gcw-emulator/pkg/types"
)

func getEnv(t *testing.T, ctx context.Context, name string) string {
	t.Helper()
	val, err := sysGetEnv(ctx, []types.Value{types.NewString(name)})
	if err != nil {
		t.Fatalf("sys.get_env(%s): %v", name, err)
	}
	return val.AsString()
}

func getExecutionID(t *testing.T, ctx context.Context) string {
	t.Helper()
	return getEnv(t, ctx, "GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID")
}

func TestSysGetEnv_ExecutionIDIsTheRunningExecution(t *testing.T) {
	first := WithExecution(context.Background(), "projects/p/locations/l/workflows/w/executions/exec-7", "000001-000")
	second := WithExecution(context.Background(), "projects/p/locations/l/workflows/w/executions/exec-8", "000001-000")

	if got := getExecutionID(t, first); got != "exec-7" {
		t.Errorf("first execution: got %q, want exec-7", got)
	}
	if got := getExecutionID(t, second); got != "exec-8" {
		t.Errorf("second execution: got %q, want exec-8", got)
	}
}

func TestSysGetEnv_ExecutionIDWinsOverProcessEnvironment(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID", "process-wide")
	ctx := WithExecution(context.Background(), "projects/p/locations/l/workflows/w/executions/exec-9", "000001-000")

	if got := getExecutionID(t, ctx); got != "exec-9" {
		t.Errorf("got %q, want exec-9", got)
	}
}

func TestSysGetEnv_ExecutionIDFallsBackOutsideAnExecution(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID", "")
	if got := getExecutionID(t, context.Background()); got != "emulator-exec-1" {
		t.Errorf("default: got %q, want emulator-exec-1", got)
	}

	t.Setenv("GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID", "configured")
	if got := getExecutionID(t, context.Background()); got != "configured" {
		t.Errorf("configured: got %q, want configured", got)
	}
}

func TestSysGetEnv_WorkflowAndRevisionIDAreTheRunningExecutions(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_ID", "process-wide")
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_REVISION_ID", "process-wide")
	first := WithExecution(context.Background(), "projects/p/locations/l/workflows/orders/executions/exec-1", "000003-000")
	second := WithExecution(context.Background(), "projects/p/locations/l/workflows/billing/executions/exec-2", "000007-000")

	for _, tc := range []struct {
		ctx                        context.Context
		wantWorkflow, wantRevision string
	}{
		{first, "orders", "000003-000"},
		{second, "billing", "000007-000"},
	} {
		if got := getEnv(t, tc.ctx, "GOOGLE_CLOUD_WORKFLOW_ID"); got != tc.wantWorkflow {
			t.Errorf("workflow ID: got %q, want %q", got, tc.wantWorkflow)
		}
		if got := getEnv(t, tc.ctx, "GOOGLE_CLOUD_WORKFLOW_REVISION_ID"); got != tc.wantRevision {
			t.Errorf("revision ID: got %q, want %q", got, tc.wantRevision)
		}
	}
}

func TestSysGetEnv_WorkflowAndRevisionIDFallBackOutsideAnExecution(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_ID", "")
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_REVISION_ID", "")
	ctx := context.Background()
	if got := getEnv(t, ctx, "GOOGLE_CLOUD_WORKFLOW_ID"); got != "emulator-workflow" {
		t.Errorf("workflow ID default: got %q", got)
	}
	if got := getEnv(t, ctx, "GOOGLE_CLOUD_WORKFLOW_REVISION_ID"); got != "000001-000" {
		t.Errorf("revision ID default: got %q", got)
	}

	// An execution without a known revision still reports the configured value.
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_REVISION_ID", "configured")
	noRev := WithExecution(ctx, "projects/p/locations/l/workflows/w/executions/e", "")
	if got := getEnv(t, noRev, "GOOGLE_CLOUD_WORKFLOW_REVISION_ID"); got != "configured" {
		t.Errorf("revision ID without execution revision: got %q, want configured", got)
	}
}
