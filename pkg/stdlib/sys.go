package stdlib

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/lemonberrylabs/gcw-emulator/pkg/types"
)

// registerSys registers sys.* functions.
func (r *Registry) registerSys() {
	r.Register("sys.get_env", sysGetEnv)
	r.Register("sys.log", sysLog)
	r.Register("sys.now", sysNow)
	r.Register("sys.sleep", sysSleep)
	r.Register("sys.sleep_until", sysSleepUntil)
}

type executionContextKey struct{}

// executionInfo identifies the running execution.
type executionInfo struct {
	name       string // full execution resource name
	revisionID string // revision of the workflow the execution runs
}

// WithExecution returns a context identifying the running execution by its
// full resource name and the revision ID of the workflow it runs, so
// sys.get_env reports that execution's built-in variables as real GCW does.
func WithExecution(ctx context.Context, executionName, revisionID string) context.Context {
	return context.WithValue(ctx, executionContextKey{}, executionInfo{name: executionName, revisionID: revisionID})
}

func currentExecution(ctx context.Context) executionInfo {
	info, _ := ctx.Value(executionContextKey{}).(executionInfo)
	return info
}

// executionID returns the last segment of the running execution's name.
func executionID(ctx context.Context) (string, bool) {
	name := currentExecution(ctx).name
	const marker = "/executions/"
	i := strings.LastIndex(name, marker)
	if i < 0 || i+len(marker) == len(name) {
		return "", false
	}
	return name[i+len(marker):], true
}

// workflowID returns the ID of the workflow the running execution belongs to:
// the segment between "/workflows/" and "/executions/" in its name.
func workflowID(ctx context.Context) (string, bool) {
	name := currentExecution(ctx).name
	const wfMarker, execMarker = "/workflows/", "/executions/"
	end := strings.LastIndex(name, execMarker)
	if end < 0 {
		return "", false
	}
	start := strings.LastIndex(name[:end], wfMarker)
	if start < 0 || start+len(wfMarker) == end {
		return "", false
	}
	return name[start+len(wfMarker) : end], true
}

// revisionID returns the revision ID of the workflow the running execution runs.
func revisionID(ctx context.Context) (string, bool) {
	rev := currentExecution(ctx).revisionID
	return rev, rev != ""
}

func sysGetEnv(ctx context.Context, args []types.Value) (types.Value, error) {
	if len(args) == 0 {
		return types.Null, fmt.Errorf("sys.get_env requires a name argument")
	}

	// Can be called with positional arg or map arg
	var name string
	if args[0].Type() == types.TypeString {
		name = args[0].AsString()
	} else if args[0].Type() == types.TypeMap {
		nameVal, ok := args[0].AsMap().Get("name")
		if !ok {
			return types.Null, fmt.Errorf("sys.get_env requires 'name' argument")
		}
		name = nameVal.AsString()
	} else {
		return types.Null, types.NewTypeError("sys.get_env: name must be a string")
	}

	// GCW built-in environment variables with emulator defaults
	switch name {
	case "GOOGLE_CLOUD_PROJECT_ID":
		return types.NewString(envOrDefault("GOOGLE_CLOUD_PROJECT_ID", "emulator-project")), nil
	case "GOOGLE_CLOUD_PROJECT_NUMBER":
		return types.NewString(envOrDefault("GOOGLE_CLOUD_PROJECT_NUMBER", "000000000000")), nil
	case "GOOGLE_CLOUD_LOCATION":
		return types.NewString(envOrDefault("GOOGLE_CLOUD_LOCATION", "us-central1")), nil
	case "GOOGLE_CLOUD_WORKFLOW_ID":
		if id, ok := workflowID(ctx); ok {
			return types.NewString(id), nil
		}
		return types.NewString(envOrDefault("GOOGLE_CLOUD_WORKFLOW_ID", "emulator-workflow")), nil
	case "GOOGLE_CLOUD_WORKFLOW_REVISION_ID":
		if rev, ok := revisionID(ctx); ok {
			return types.NewString(rev), nil
		}
		return types.NewString(envOrDefault("GOOGLE_CLOUD_WORKFLOW_REVISION_ID", "000001-000")), nil
	case "GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID":
		if id, ok := executionID(ctx); ok {
			return types.NewString(id), nil
		}
		return types.NewString(envOrDefault("GOOGLE_CLOUD_WORKFLOW_EXECUTION_ID", "emulator-exec-1")), nil
	case "GOOGLE_CLOUD_WORKFLOW_EXECUTION_ATTEMPT":
		return types.NewString(envOrDefault("GOOGLE_CLOUD_WORKFLOW_EXECUTION_ATTEMPT", "1")), nil
	default:
		val := os.Getenv(name)
		if val == "" {
			return types.Null, types.NewKeyError(
				fmt.Sprintf("environment variable '%s' not found", name))
		}
		return types.NewString(val), nil
	}
}

func envOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func sysLog(_ context.Context, args []types.Value) (types.Value, error) {
	if len(args) == 0 {
		return types.Null, nil
	}

	var data types.Value
	severity := "DEFAULT"

	if args[0].Type() == types.TypeMap {
		// Map-style args from call step
		m := args[0].AsMap()
		if d, ok := m.Get("data"); ok {
			data = d
		} else if d, ok := m.Get("text"); ok {
			data = d
		} else {
			data = args[0]
		}
		if s, ok := m.Get("severity"); ok && s.Type() == types.TypeString {
			severity = s.AsString()
		}
	} else {
		data = args[0]
		if len(args) > 1 && args[1].Type() == types.TypeString {
			severity = args[1].AsString()
		}
	}

	log.Printf("[%s] %s", severity, data.String())
	return types.Null, nil
}

func sysNow(_ context.Context, args []types.Value) (types.Value, error) {
	return types.NewDouble(float64(time.Now().Unix())), nil
}

func sysSleep(ctx context.Context, args []types.Value) (types.Value, error) {
	if len(args) == 0 {
		return types.Null, nil
	}

	var seconds float64
	if args[0].Type() == types.TypeMap {
		if s, ok := args[0].AsMap().Get("seconds"); ok {
			n, ok := s.AsNumber()
			if !ok {
				return types.Null, types.NewTypeError("sys.sleep: seconds must be a number")
			}
			seconds = n
		}
	} else {
		n, ok := args[0].AsNumber()
		if !ok {
			return types.Null, types.NewTypeError("sys.sleep: seconds must be a number")
		}
		seconds = n
	}

	// In emulator mode, we use a shorter sleep to speed up tests
	// but still sleep for at least a token amount
	duration := time.Duration(seconds * float64(time.Second))
	if duration > time.Second {
		duration = time.Second // cap at 1s in emulator
	}
	select {
	case <-ctx.Done():
		return types.Null, ctx.Err()
	case <-time.After(duration):
		return types.Null, nil
	}
}

func sysSleepUntil(_ context.Context, args []types.Value) (types.Value, error) {
	// In emulator mode, this is effectively a no-op or very short sleep
	return types.Null, nil
}
