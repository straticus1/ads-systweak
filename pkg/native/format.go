package native

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode"
)

func Label(key string) string {
	var b strings.Builder
	for i, r := range key {
		if i > 0 && unicode.IsUpper(r) {
			b.WriteByte(' ')
		}
		if i == 0 {
			r = unicode.ToUpper(r)
		}
		b.WriteRune(r)
	}
	return b.String()
}
func Format(r Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\nStatus: %s\n", r.Summary, r.Status)
	for _, w := range r.Warnings {
		fmt.Fprintf(&b, "\nNote: %s\n", w)
	}
	// Normalize native and tool data to the same small presentation vocabulary.
	raw, _ := json.Marshal(r.Data)
	var value any
	_ = json.Unmarshal(raw, &value)
	var write func(any, string)
	write = func(value any, indent string) {
		switch v := value.(type) {
		case map[string]any:
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				fmt.Fprintf(&b, "%s%s: ", indent, Label(k))
				switch v[k].(type) {
				case map[string]any, []any:
					b.WriteByte('\n')
					write(v[k], indent+"  ")
				default:
					fmt.Fprintln(&b, v[k])
				}
			}
		case []any:
			if len(v) == 0 {
				fmt.Fprintf(&b, "%sNo entries returned.\n", indent)
			}
			for i, item := range v {
				fmt.Fprintf(&b, "%s%d.\n", indent, i+1)
				write(item, indent+"  ")
			}
		case nil:
		default:
			fmt.Fprintf(&b, "%s%v\n", indent, v)
		}
	}
	b.WriteByte('\n')
	write(value, "")
	return b.String()
}
