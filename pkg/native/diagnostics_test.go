package native

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"testing"
)

type call struct {
	name string
	args []string
}
type runnerStub struct {
	calls    []call
	output   string
	err      error
	canceled bool
}

func (r *runnerStub) Run(ctx context.Context, name string, args ...string) (string, error) {
	r.calls = append(r.calls, call{name, append([]string(nil), args...)})
	if _, ok := ctx.Deadline(); !ok {
		return "", errors.New("missing deadline")
	}
	if r.canceled {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return r.output, r.err
}
func TestInvalidSectionNeverExecutes(t *testing.T) {
	r := &runnerStub{}
	_, err := collect(context.Background(), "../power;rm", r)
	if err == nil || len(r.calls) != 0 {
		t.Fatal("invalid section executed")
	}
}
func TestNativeResponseValidation(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS process boundary")
	}
	for _, output := range []string{`not json`, `{"id":"logs","status":"ok"}`, `{"id":"power","status":"success"}`} {
		r := &runnerStub{output: output}
		if _, err := collect(context.Background(), "power", r); err == nil {
			t.Fatalf("accepted %s", output)
		}
	}
	r := &runnerStub{output: `{"id":"power","status":"unavailable","summary":"no hardware"}`}
	result, err := collect(context.Background(), "power", r)
	if err != nil || result.Status != "unavailable" {
		t.Fatalf("%+v %v", result, err)
	}
	if len(r.calls) != 1 || strings.Join(r.calls[0].args, " ") != "__ads_native_probe power" {
		t.Fatalf("unexpected execution: %+v", r.calls)
	}
}
func TestCancellationStopsNativeChild(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS process boundary")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := &runnerStub{canceled: true}
	_, err := collect(ctx, "power", r)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("lost cancellation: %v", err)
	}
}
func TestBackupCommandsAreReadOnlyAndFailuresVisible(t *testing.T) {
	r := &runnerStub{err: errors.New("denied")}
	result := backups(context.Background(), r)
	if result.Status != "partial" || len(result.Warnings) != 3 {
		t.Fatalf("%+v", result)
	}
	expected := []string{"apfs listSnapshots /", "listlocalsnapshots /", "status"}
	for i, c := range r.calls {
		if strings.Join(c.args, " ") != expected[i] {
			t.Fatalf("unexpected command: %+v", c)
		}
	}
	r = &runnerStub{output: strings.Repeat("x", 70000)}
	result = backups(context.Background(), r)
	if result.Status != "partial" || len(result.Data.(map[string]string)["apfsSnapshots"]) != 65536 {
		t.Fatal("large output not bounded")
	}
}
func TestFormattingPreservesWarningsAndEmptyScope(t *testing.T) {
	out := Format(Result{Status: "partial", Summary: "Mounted disks", Warnings: []string{"no access"}, Data: []any{}})
	if !strings.Contains(out, "no access") || !strings.Contains(out, "No entries returned") {
		t.Fatal(out)
	}
}
