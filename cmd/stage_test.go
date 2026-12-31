package cmd

import (
	"ads-systweak/pkg/state"
	"testing"
)

func TestStageBatch(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, tc := range []struct {
		args []string
		fail bool
		size int
		want bool
	}{
		{[]string{"dock-left", "unknown"}, true, 0, false},
		{[]string{"dock-left", "dock-magnify"}, false, 2, true},
		{[]string{"--revert", "dock-left"}, false, 2, false},
		{[]string{"--remove", "dock-left"}, false, 1, false},
		{[]string{"flush-dns"}, true, 1, false},
	} {
		c := newStageCommand()
		c.SetArgs(tc.args)
		if err := c.Execute(); (err != nil) != tc.fail {
			t.Fatalf("%v: %v", tc.args, err)
		}
		cfg, err := state.LoadConfig()
		if err != nil || len(cfg.DesiredState) != tc.size || cfg.DesiredState["dock-left"] != tc.want {
			t.Fatalf("%v: %+v %v", tc.args, cfg, err)
		}
	}
}
