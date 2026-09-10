package cmd

import (
	"ads-systweak/pkg/tweaks"
	"bytes"
	"encoding/json"
	"testing"
)

func TestCatalogJSONVersionPreview(t *testing.T) {
	c := newCatalogCommand()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetArgs([]string{"--os", "26.6.2", "--arch", "arm64", "--json"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Platform tweaks.Platform `json:"platform"`
		Tweaks   []catalogEntry  `json:"tweaks"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Platform.Version != "26.6.2" || result.Platform.Build != "" || len(result.Tweaks) != len(tweaks.Registry) {
		t.Fatalf("unexpected catalog %#v", result.Platform)
	}
	found := false
	for _, entry := range result.Tweaks {
		if entry.ID == "launchpad-reset-grid" {
			found = true
			if entry.Metadata.BeforeVersion != "26" {
				t.Fatal("missing upper bound")
			}
		}
	}
	if !found {
		t.Fatal("missing legacy ID")
	}
}
func TestCatalogRejectsInvalidFilters(t *testing.T) {
	for _, args := range [][]string{{"--os", "Tahoe"}, {"--arch", "sparc"}, {"--availability", "verified"}} {
		c := newCatalogCommand()
		c.SetArgs(args)
		c.SetOut(&bytes.Buffer{})
		c.SetErr(&bytes.Buffer{})
		if err := c.Execute(); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
}
func TestCatalogAvailabilityFilter(t *testing.T) {
	c := newCatalogCommand()
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetArgs([]string{"--os", "26.6.2", "--arch", "arm64", "--availability", "available", "--json"})
	if err := c.Execute(); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Tweaks []catalogEntry `json:"tweaks"`
	}
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	for _, entry := range result.Tweaks {
		if entry.ID == "launchpad-reset-grid" || entry.Metadata.Retired {
			t.Fatalf("unsupported entry %s", entry.ID)
		}
	}
	if len(result.Tweaks) == 0 {
		t.Fatal("empty available catalog")
	}
}
