package tweaks

import "ads-systweak/pkg/backup"

func (d *DefaultsTweak) ReceiptIDs() []string {
	scope := ""
	if d.currentHost {
		scope = "currentHost"
	}
	return []string{backup.DefaultsReceiptID(scope, d.domain, d.key)}
}
func (g *DefaultsGroup) ReceiptIDs() []string {
	ids := []string{}
	for _, p := range g.parts {
		ids = append(ids, p.ReceiptIDs()...)
	}
	return ids
}
func ReceiptOwners(id string) []Tweak {
	owners := []Tweak{}
	for _, t := range Registry {
		if p, ok := Unwrap(t).(interface{ ReceiptIDs() []string }); ok {
			for _, receipt := range p.ReceiptIDs() {
				if receipt == id {
					owners = append(owners, t)
					break
				}
			}
		}
	}
	return owners
}

// ValidateCommandReceipt validates typed restore builders without executing them.
func ValidateCommandReceipt(t Tweak, original string) error {
	switch v := Unwrap(t).(type) {
	case *managedCommand:
		if v.legacyInverse() {
			return ErrNotReversible
		}
		_, err := v.commands(original, true)
		return err
	case *switchTweak:
		return v.validate(original)
	case *RequiredTweak:
		return ValidateCommandReceipt(v.Tweak, original)
	case *ValueCommandTweak:
		_, err := v.restoreBuilder(original)
		return err
	case *LibraryVisibilityTweak:
		if original == "hidden" || original == "nohidden" {
			return nil
		}
	}
	return ErrNotReversible
}
