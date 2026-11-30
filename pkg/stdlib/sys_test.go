package stdlib

import (
	"context"
	"testing"

	"github.com/lemonberrylabs/gcw-emulator/pkg/types"
)

func getExecutionID(t *testing.T, ctx context.Context) string {
	t.Helper()
	val, err := sysGetEnv(ctx, []types.Value{types.NewString("GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID")})
	if err != nil {
		t.Fatalf("sys.get_env: %v", err)
	}
	return val.AsString()
}

func TestSysGetEnv_ExecutionIDIsTheRunningExecution(t *testing.T) {
	first := WithExecution(context.Background(), "projects/p/locations/l/workflows/w/executions/exec-7")
	second := WithExecution(context.Background(), "projects/p/locations/l/workflows/w/executions/exec-8")

	if got := getExecutionID(t, first); got != "exec-7" {
		t.Errorf("first execution: got %q, want exec-7", got)
	}
	if got := getExecutionID(t, second); got != "exec-8" {
		t.Errorf("second execution: got %q, want exec-8", got)
	}
}

func TestSysGetEnv_ExecutionIDWinsOverProcessEnvironment(t *testing.T) {
	t.Setenv("GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID", "process-wide")
	ctx := WithExecution(context.Background(), "projects/p/locations/l/workflows/w/executions/exec-9")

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
