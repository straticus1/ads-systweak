package recovery

import (
	"ads-systweak/pkg/tweaks"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
)

// VerifyCommunity checks the exact bytes that will be previewed and staged.
// Only allow low-risk scalar preferences the operator grants by ID.
func VerifyCommunity(data []byte, publicKey, signature string, allow []string) error {
	key, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("expected a base64 Ed25519 public key")
	}
	sig, err := base64.StdEncoding.DecodeString(signature)
	if err != nil || !ed25519.Verify(key, data, sig) {
		return errors.New("invalid community catalog signature")
	}
	doc, err := DecodeConfig(data)
	if err != nil {
		return err
	}
	if len(doc.Desired) == 0 {
		return errors.New("empty community catalog")
	}
	known := knownTweaks()
	for id, want := range doc.Desired {
		t := known[id]
		_, scalar := tweaks.Unwrap(t).(*tweaks.DefaultsTweak)
		if !want || !scalar || t.RiskLevel() != tweaks.RiskLow || tweaks.MetadataFor(t).Retired || !slices.Contains(allow, id) {
			return fmt.Errorf("community catalog not permitted to stage %s", id)
		}
	}
	return nil
}
