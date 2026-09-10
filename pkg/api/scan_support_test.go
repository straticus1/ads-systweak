package api

import (
	"context"
	"errors"
	"testing"
)

type diagnosticStub struct {
	output string
	err    error
}

func (s diagnosticStub) Run(context.Context, string, ...string) (string, error) {
	return s.output, s.err
}
func TestProcessDylibsAreNotSwallowedByRegularFiles(t *testing.T) {
	old := diagnosticRunner
	t.Cleanup(func() { diagnosticRunner = old })
	diagnosticRunner = diagnosticStub{output: "COMMAND PID USER FD TYPE DEVICE SIZE/OFF NODE NAME\napp 42 me txt REG 1 2 3 /usr/lib/example.dylib\napp 42 me 4r REG 1 2 4 /tmp/a file.txt"}
	files, libs, _, _, warnings := parseLsof(context.Background(), "42")
	if len(files) != 1 || len(libs) != 1 || libs[0] != "/usr/lib/example.dylib" || len(warnings) != 0 {
		t.Fatalf("files %v libs %v warnings %v", files, libs, warnings)
	}
	diagnosticRunner = diagnosticStub{err: errors.New("permission denied")}
	_, _, _, _, warnings = parseLsof(context.Background(), "42")
	if len(warnings) != 1 {
		t.Fatal("scan failure silently disappeared")
	}
}
