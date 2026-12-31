package recovery

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestCommunityPermissions(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	encode := base64.StdEncoding.EncodeToString
	for _, tc := range []struct {
		fields string
		ok     bool
	}{
		{`"dock-left":true`, true}, {`"dock-left":false`, false}, {`"dock-left":true,"dock-left":true`, false}, {`"dock-magnify":true`, false}, {`"wifi-power":true`, false}, {`"disk-verify":true`, false}, {`"shell":"anything"`, false},
	} {
		data := []byte(`{"version":1,"desired_state":{` + tc.fields + `}}`)
		sig := encode(ed25519.Sign(priv, data))
		allow := []string{"dock-left", "wifi-power", "disk-verify"}
		if err := VerifyCommunity(data, encode(pub), sig, allow); (err == nil) != tc.ok {
			t.Fatalf("%s: %v", data, err)
		}
		if VerifyCommunity(append(data, ' '), encode(pub), sig, allow) == nil {
			t.Fatal("accepted modified document")
		}
	}
}
