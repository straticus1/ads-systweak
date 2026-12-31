package cmd

import (
	"ads-systweak/pkg/tweaks"
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
	"strings"
	"text/tabwriter"
)

type catalogEntry struct {
	ID            string               `json:"id"`
	Name          string               `json:"name"`
	Description   string               `json:"description"`
	Category      tweaks.TweakCategory `json:"category"`
	Risk          tweaks.RiskLevel     `json:"risk"`
	Compatibility string               `json:"compatibility"`
	Metadata      tweaks.Metadata      `json:"metadata"`
}

func newCatalogCommand() *cobra.Command {
	var version, arch, availability string
	var asJSON bool
	var filter tweaks.Filter
	c := &cobra.Command{Use: "catalog", Short: "Inspect per-macOS tweak metadata without probing or changing preferences", Args: cobra.NoArgs}
	c.Flags().StringVar(&version, "os", "", "Preview a macOS version, e.g. 15.7.4 or 26.6.2")
	c.Flags().StringVar(&arch, "arch", "", "Preview amd64 or arm64")
	c.Flags().StringVar(&availability, "availability", "all", "Filter: all, available, unsupported (version/architecture rules only)")
	c.Flags().StringVar(&filter.Search, "search", "", "Search ID, name, description or preference")
	c.Flags().StringVar(&filter.Category, "category", "", "Category name")
	c.Flags().StringVar(&filter.Risk, "risk", "", "Low, Medium or High")
	c.Flags().StringVar(&filter.Restart, "restart", "", "Activation text contains (e.g. Dock)")
	c.Flags().StringVar(&filter.Tested, "tested", "", "Latest tested macOS version prefix or none")
	c.Flags().BoolVar(&asJSON, "json", false, "Output metadata and target platform as JSON")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		if availability != "all" && availability != "available" && availability != "unsupported" {
			return fmt.Errorf("unknown availability %q", availability)
		}
		p, err := tweaks.CurrentPlatform()
		if version != "" {
			if _, err := tweaks.ParseOSVersion(version); err != nil {
				return err
			}
			p.OS = "darwin"
			p.Version = version
			p.Build = ""
		} else if err != nil {
			return err
		}
		if arch != "" {
			if arch != "amd64" && arch != "arm64" {
				return fmt.Errorf("architecture must be amd64 or arm64")
			}
			p.Architecture = arch
		}
		entries := make([]catalogEntry, 0, len(tweaks.Registry))
		for _, tw := range tweaks.Registry {
			if !filter.Matches(tw, p) {
				continue
			}
			m := tweaks.MetadataFor(tw)
			available := m.Check(p) == nil
			if availability == "available" && !available || availability == "unsupported" && available {
				continue
			}
			entries = append(entries, catalogEntry{tw.ID(), tw.Name(), tw.Description(), tw.Category(), tw.RiskLevel(), tweaks.CompatibilityLabel(tw, p), m})
		}
		if asJSON {
			enc := json.NewEncoder(cmd.OutOrStdout())
			enc.SetIndent("", "  ")
			return enc.Encode(struct {
				Platform tweaks.Platform `json:"platform"`
				Tweaks   []catalogEntry  `json:"tweaks"`
			}{p, entries})
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Target: %s %s/%s. Availability is not UI verification.\n", p.OS, p.Version, p.Architecture)
		w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
		fmt.Fprintln(w, "ID\tNAME\tRISK\tMACOS RANGE\tCOMPATIBILITY")
		for _, entry := range entries {
			fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", entry.ID, entry.Name, entry.Risk, versionRange(entry.Metadata), entry.Compatibility)
		}
		return w.Flush()
	}
	return c
}
func versionRange(m tweaks.Metadata) string {
	parts := []string{}
	if m.MinVersion != "" {
		parts = append(parts, ">="+m.MinVersion)
	}
	if m.BeforeVersion != "" {
		parts = append(parts, "<"+m.BeforeVersion)
	}
	return strings.Join(parts, " ")
}
func init() { rootCmd.AddCommand(newCatalogCommand()) }
