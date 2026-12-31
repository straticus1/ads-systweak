package cmd

import (
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"fmt"
	"github.com/spf13/cobra"
	"strings"
)

func completeIDs(_ *cobra.Command, _ []string, prefix string) ([]string, cobra.ShellCompDirective) {
	var ids []string
	for _, tw := range tweaks.Registry {
		if strings.HasPrefix(tw.ID(), prefix) {
			ids = append(ids, tw.ID()+"\t"+tw.Name())
		}
	}
	return ids, cobra.ShellCompDirectiveNoFileComp
}

func newStageCommand() *cobra.Command {
	var revert, remove bool
	c := &cobra.Command{Use: "stage ID [ID...]", Short: "Stage tweaks for plan and apply", Args: cobra.MinimumNArgs(1), ValidArgsFunction: completeIDs}
	c.Flags().BoolVar(&revert, "revert", false, "Stage rollback using existing receipts where supported")
	c.Flags().BoolVar(&remove, "remove", false, "Forget desired state without changing this Mac")
	c.MarkFlagsMutuallyExclusive("remove", "revert")
	c.RunE = func(cmd *cobra.Command, args []string) error {
		cfg, err := state.LoadConfig()
		if err != nil {
			return err
		}
		for _, id := range args {
			id = strings.ToLower(id)
			if remove {
				delete(cfg.DesiredState, id)
				continue
			}
			t := findTweak(id)
			if t == nil {
				return fmt.Errorf("unknown tweak %q", id)
			}
			m := tweaks.MetadataFor(t)
			if m.Retired || m.OneShot {
				return fmt.Errorf("%s cannot be staged as persistent state", id)
			}
			cfg.DesiredState[id] = !revert
		}
		if !tweaks.DryRun {
			if err := state.SaveConfig(cfg); err != nil {
				return err
			}
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Desired settings: %d (dry run: %t). Review with plan.\n", len(cfg.DesiredState), tweaks.DryRun)
		return nil
	}
	return c
}
func init() {
	rootCmd.AddCommand(newStageCommand())
	for _, c := range []*cobra.Command{statusCmd, tweakApplyCmd, tweakRevertCmd} {
		c.ValidArgsFunction = completeIDs
	}
}
