package cmd

import (
	"ads-systweak/pkg/native"
	"encoding/json"
	"fmt"
	"github.com/spf13/cobra"
)

func newNativeCommand() *cobra.Command {
	var asJSON bool
	c := &cobra.Command{Use: "native [section]", Short: "Read-only macOS framework diagnostics", Args: cobra.MaximumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			if asJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(native.Sections)
			}
			for _, s := range native.Sections {
				fmt.Fprintf(cmd.OutOrStdout(), "%-14s %s\n", s.ID, s.Name)
			}
			return nil
		}
		r, err := native.Collect(cmd.Context(), args[0])
		if err != nil {
			return err
		}
		if asJSON {
			return json.NewEncoder(cmd.OutOrStdout()).Encode(r)
		}
		fmt.Fprint(cmd.OutOrStdout(), native.Format(r))
		return nil
	}}
	c.Flags().BoolVar(&asJSON, "json", false, "Print structured diagnostic results")
	c.ValidArgsFunction = func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		ids := []string{}
		for _, s := range native.Sections {
			ids = append(ids, s.ID+"\t"+s.Name)
		}
		return ids, cobra.ShellCompDirectiveNoFileComp
	}
	return c
}
func init() { rootCmd.AddCommand(newNativeCommand()) }
