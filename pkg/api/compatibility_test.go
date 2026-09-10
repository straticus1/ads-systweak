package api

import (
	"ads-systweak/pkg/tweaks"
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestTweakListIncludesVersionMetadata(t *testing.T) {
	var retired tweaks.Tweak
	for _, tw := range tweaks.Registry {
		if tw.ID() == "safari-no-autoplay" {
			retired = tw
		}
	}
	if retired == nil {
		t.Fatal("missing retired ID")
	}
	response := httptest.NewRecorder()
	writeTweakList(context.Background(), response, []tweaks.Tweak{retired})
	var entries []TweakInfo
	if err := json.Unmarshal(response.Body.Bytes(), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !entries[0].Metadata.Retired || entries[0].State != tweaks.ProbeUnsupported || entries[0].Compatibility == "" || len(entries[0].Metadata.Versions) != 6 {
		t.Fatalf("entries %#v", entries)
	}
}
