package cmd

import (
	"ads-systweak/pkg/audit"
	"ads-systweak/pkg/recovery"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/spf13/cobra"
	"io"
	"os"
	"strings"
)

func confirmRecovery(cmd *cobra.Command, yes bool) bool {
	if yes {
		return true
	}
	fmt.Fprint(cmd.OutOrStdout(), "Type confirm to continue: ")
	line, _ := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	return strings.TrimSpace(line) == "confirm"
}
func newRecoveryCommand() *cobra.Command {
	c := &cobra.Command{Use: "recovery", Short: "Inspect backups, preview restores, and view redacted activity"}
	c.AddCommand(&cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		s, err := recovery.NewReceipts()
		if err != nil {
			return err
		}
		items, err := s.List()
		if err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(items)
	}})
	c.AddCommand(&cobra.Command{Use: "export receipt-id...", Short: "Export selected original values (may contain personal information)", Args: cobra.MinimumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		s, err := recovery.NewReceipts()
		if err != nil {
			return err
		}
		data, err := s.Export(args)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}})
	c.AddCommand(&cobra.Command{Use: "preview receipt-id...", Args: cobra.MinimumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		s, err := recovery.NewReceipts()
		if err != nil {
			return err
		}
		plan, err := s.Preview(args)
		if err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(plan)
	}})
	var yes, allowHigh bool
	restore := &cobra.Command{Use: "restore receipt-id...", Short: "Preview and confirm restoration of selected receipts", Args: cobra.MinimumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		s, err := recovery.NewReceipts()
		if err != nil {
			return err
		}
		plan, err := s.Preview(args)
		if err != nil {
			return err
		}
		for _, i := range plan.Items {
			fmt.Fprintf(cmd.OutOrStdout(), "%s: %s [%s]\n%s\n", i.Name, i.Action, i.Risk, i.Activation)
			if i.Risk == tweaks.RiskHigh && !allowHigh {
				return errors.New("selected receipt requires --allow-high-risk")
			}
		}
		if !confirmRecovery(cmd, yes) {
			_ = audit.Record("restore_plan", "canceled", plan.Revision)
			return errors.New("restore canceled")
		}
		outcomes, err := s.Execute(cmd.Context(), recovery.Selection{IDs: args, Revision: plan.Revision}, allowHigh, tweaks.DryRun, func(o recovery.Outcome) { fmt.Fprintf(cmd.OutOrStdout(), "%s: %s %s\n", o.ID, o.Status, o.Error) })
		if err != nil {
			return err
		}
		for _, o := range outcomes {
			if o.Status == "failed" {
				return errors.New("one or more restores failed; inspect remaining receipts")
			}
		}
		return nil
	}}
	restore.Flags().BoolVar(&yes, "yes", false, "Confirm the printed restore plan without prompting")
	restore.Flags().BoolVar(&allowHigh, "allow-high-risk", false, "Explicitly permit high-risk or uncataloged receipt restores")
	c.AddCommand(restore, &cobra.Command{Use: "activity", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		events, err := audit.Recent()
		if err != nil {
			return err
		}
		return json.NewEncoder(cmd.OutOrStdout()).Encode(events)
	}})
	return c
}
func newConfigCommand() *cobra.Command {
	c := &cobra.Command{Use: "config", Short: "Transfer desired state without preapprovals or saved preference values"}
	c.AddCommand(&cobra.Command{Use: "export", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := state.LoadConfig()
		if err != nil {
			return err
		}
		data, err := recovery.ExportConfig(cfg)
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), string(data))
		return err
	}})
	var yes, preview bool
	var mode, signature, key string
	var grants []string
	imp := &cobra.Command{Use: "import file.json", Short: "Validate, preview, and stage imported desired state", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		f, err := os.Open(args[0])
		if err != nil {
			return err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, 65537))
		if err != nil {
			return err
		}
		if cmd.Flags().Changed("signature") || cmd.Flags().Changed("trusted-key") || cmd.Flags().Changed("allow") {
			if mode != "merge" {
				return errors.New("community catalogs require merge mode")
			}
			if err := recovery.VerifyCommunity(data, key, signature, grants); err != nil {
				return err
			}
		}
		cfg, err := state.LoadConfig()
		if err != nil {
			return err
		}
		host, err := tweaks.CurrentPlatform()
		if err != nil {
			return err
		}
		plan, _, err := recovery.PreviewConfig(cfg, data, mode, host)
		if err != nil {
			return err
		}
		if err = json.NewEncoder(cmd.OutOrStdout()).Encode(plan); err != nil {
			return err
		}
		if preview {
			return nil
		}
		if !confirmRecovery(cmd, yes) {
			_ = audit.Record("config_import", "canceled", plan.Revision)
			return errors.New("import canceled")
		}
		_, err = recovery.ImportConfig(data, mode, plan.Revision, tweaks.DryRun)
		return err
	}}
	imp.Flags().StringVar(&signature, "signature", "", "Base64 Ed25519 signature of the exact community file")
	imp.Flags().StringVar(&key, "trusted-key", "", "Independently trusted base64 Ed25519 public key")
	imp.Flags().StringSliceVar(&grants, "allow", nil, "Permitted community preference IDs, comma separated")
	imp.MarkFlagsRequiredTogether("signature", "trusted-key", "allow")
	imp.Flags().StringVar(&mode, "mode", "merge", "merge or replace staged settings")
	imp.Flags().BoolVar(&preview, "preview", false, "Show the diff without saving or prompting")
	imp.Flags().BoolVar(&yes, "yes", false, "Confirm staging after printing the diff")
	c.AddCommand(imp)
	return c
}
func init() { rootCmd.AddCommand(newRecoveryCommand(), newConfigCommand()) }
