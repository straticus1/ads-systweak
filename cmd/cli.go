package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strings"
	"text/tabwriter"

	"ads-systweak/pkg/analytics"
	"ads-systweak/pkg/state"
	"ads-systweak/pkg/tweaks"

	"github.com/spf13/cobra"
)

const (
	colorReset  = "\033[0m"
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
)

func init() {
	for _, c := range []*cobra.Command{listCmd, statusCmd, planCmd, speedtestCmd, caffeinateCmd, doctorCmd} {
		c.PreRun = func(cmd *cobra.Command, args []string) {
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt)
			cmd.SetContext(ctx)
			cmd.PostRun = func(*cobra.Command, []string) { stop() }
		}
	}
	for _, c := range []*cobra.Command{listCmd, statusCmd, planCmd} {
		c.Flags().Bool("json", false, "Emit JSON with observed state")
	}
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(statusCmd)

	// Single tweaks manipulation
	rootCmd.AddCommand(tweakApplyCmd)
	rootCmd.AddCommand(tweakRevertCmd)

	// State-driven staging
	rootCmd.AddCommand(planCmd)
	rootCmd.AddCommand(applyCmd)
	rootCmd.AddCommand(preapproveCmd)

	// Presets
	presetCmd.AddCommand(presetListCmd)
	presetCmd.AddCommand(presetStageCmd)
	rootCmd.AddCommand(presetCmd)

	// Native Helpers
	rootCmd.AddCommand(speedtestCmd)
	rootCmd.AddCommand(caffeinateCmd)
}

func findTweak(id string) tweaks.Tweak {
	id = strings.ToLower(id)
	for _, t := range tweaks.Registry {
		if strings.ToLower(t.ID()) == id {
			return t
		}
	}
	return nil
}

// ========================
// CLI Direct Tweak Manip
// ========================

type observed struct {
	ID     string            `json:"id"`
	State  tweaks.ProbeState `json:"state"`
	Action tweaks.PlanAction `json:"action,omitempty"`
	Error  string            `json:"error,omitempty"`
}

func observation(t tweaks.Tweak, p tweaks.ProbeResult, action tweaks.PlanAction) observed {
	o := observed{ID: t.ID(), State: p.State, Action: action}
	if p.Err != nil {
		o.Error = p.Err.Error()
	}
	return o
}
func wantsJSON(c *cobra.Command) bool { b, _ := c.Flags().GetBool("json"); return b }

var listCmd = &cobra.Command{Use: "list", Args: cobra.NoArgs, Short: "List tweaks and observed states", RunE: func(cmd *cobra.Command, args []string) error {
	analytics.TrackAppLaunched("cli")
	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	platform, _ := tweaks.CurrentPlatform()
	fmt.Fprintln(w, "ID\tCATEGORY\tNAME\tSTATUS\tMACOS")
	rows := []observed{}
	for _, t := range tweaks.Registry {
		p := tweaks.ProbeContext(cmd.Context(), t)
		if err := cmd.Context().Err(); err != nil {
			return err
		}
		if wantsJSON(cmd) {
			rows = append(rows, observation(t, p, ""))
			continue
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", t.ID(), t.Category(), t.Name(), p.State, tweaks.CompatibilityLabel(t, platform))
	}
	if wantsJSON(cmd) {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(rows)
	}
	return w.Flush()
}}

var tweakApplyCmd = &cobra.Command{
	Use:   "force-apply [id]",
	Short: "Immediately force-apply a specific tweak by ID (bypasses state)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		t := findTweak(id)
		if t == nil {
			fmt.Printf("Tweak '%s' not found.\n", id)
			os.Exit(1)
		}
		fmt.Printf("Applying tweak: %s...\n", t.Name())
		if err := t.Apply(); err != nil {
			fmt.Printf("Failed to apply tweak: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Success.")
	},
}

var tweakRevertCmd = &cobra.Command{
	Use:   "force-revert [id]",
	Short: "Immediately force-revert a specific tweak by ID (bypasses state)",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id := args[0]
		t := findTweak(id)
		if t == nil {
			fmt.Printf("Tweak '%s' not found.\n", id)
			os.Exit(1)
		}
		fmt.Printf("Reverting tweak: %s...\n", t.Name())
		if err := t.Revert(); err != nil {
			fmt.Printf("Failed to revert tweak: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Success.")
	},
}

var statusCmd = &cobra.Command{Use: "status ID", Short: "Inspect a tweak and its current state", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
	t := findTweak(args[0])
	if t == nil {
		return fmt.Errorf("unknown tweak %q", args[0])
	}
	p := tweaks.ProbeContext(cmd.Context(), t)
	if wantsJSON(cmd) {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(observation(t, p, ""))
	}
	platform, _ := tweaks.CurrentPlatform()
	m := tweaks.MetadataFor(t)
	fmt.Fprintf(cmd.OutOrStdout(), "%s (%s risk)\n%s\n%s\n%s\n%s\nActivation: %s\nRollback: %s\nState: %s\n", t.Name(), t.RiskLevel(), t.Description(), m.Preference, tweaks.CompatibilityLabel(t, platform), m.Notes, m.Restart, m.Rollback, p.State)
	if p.Err != nil {
		return fmt.Errorf("%w. %s", p.Err, tweaks.Remediation(p.State))
	}
	return nil
}}

var planCmd = &cobra.Command{
	Use:   "plan",
	Short: "View staged changes based on desired config vs actual system state",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := state.LoadConfig()
		if err != nil {
			return err
		}
		plan, err := tweaks.BuildPlanContext(cmd.Context(), tweaks.Registry, cfg.DesiredState, nil)
		if err != nil {
			return err
		}
		if wantsJSON(cmd) {
			rows := []observed{}
			for _, item := range plan {
				rows = append(rows, observation(item.Tweak, item.Probe, item.Action))
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(rows)
		}
		fmt.Println("Execution Plan:")
		fmt.Println("----------------------------------------")

		for _, item := range plan {
			action := colorGreen + "Apply" + colorReset
			if item.Action == tweaks.PlanRevert {
				action = colorYellow + "Revert" + colorReset
			} else if item.Action == tweaks.PlanBlocked {
				action = colorRed + "Blocked: " + string(item.Probe.State) + colorReset
				if item.Probe.Err != nil {
					action += " (" + item.Probe.Err.Error() + ")"
				}
			}
			fmt.Printf("[%s] %s -> %s\n", item.Tweak.Category(), item.Tweak.Name(), action)
		}

		if len(plan) == 0 {
			fmt.Println("System matches desired configuration state. No pending changes.")
		} else {
			fmt.Printf("----------------------------------------\nTotal Pending/Blocked Changes: %d\n", len(plan))
			fmt.Println("Run 'ads-systweak apply' to execute.")
		}
		return nil
	},
}

var applyCmd = &cobra.Command{
	Use:   "apply",
	Short: "Apply all staged changes from the plan",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := state.LoadConfig()
		if err != nil {
			return err
		}

		plan := tweaks.BuildPlan(tweaks.Registry, cfg.DesiredState)
		failed := 0
		reader := bufio.NewReader(os.Stdin)

		for _, item := range plan {
			tw := item.Tweak
			if item.Action == tweaks.PlanBlocked {
				failed++
				fmt.Printf(colorRed+"BLOCKED [%s]: state is %s: %v"+colorReset+"\n", tw.Name(), item.Probe.State, item.Probe.Err)
				continue
			}
			action := "Apply"
			if item.Action == tweaks.PlanRevert {
				action = "Revert"
			}

			preApproved := state.IsPreApproved(cfg, tw.ID(), string(tw.Category()))

			if !preApproved {
				fmt.Printf("Tweak [%s] is pending: %s. Execute? [y/N]: ", tw.Name(), action)
				response, _ := reader.ReadString('\n')
				response = strings.TrimSpace(strings.ToLower(response))
				if response != "y" && response != "yes" {
					fmt.Println("Skipping.")
					continue
				}
			} else {
				fmt.Printf("Auto-approving (pre-approved) [%s]: %s\n", tw.Name(), action)
			}

			var applyErr error
			if item.Action == tweaks.PlanApply {
				applyErr = tw.Apply()
				if applyErr == nil {
					analytics.TrackTweakApplied(tw.ID(), string(tw.Category()))
				}
			} else {
				applyErr = tw.Revert()
				if applyErr == nil {
					analytics.TrackTweakReverted(tw.ID(), string(tw.Category()))
				}
			}

			if applyErr != nil {
				failed++
				fmt.Printf(colorRed+"ERROR: %v"+colorReset+"\n", applyErr)
			} else {
				fmt.Println(colorGreen + "SUCCESS." + colorReset)
			}
		}

		if len(plan) == 0 {
			fmt.Println("No pending changes to apply.")
		}
		if failed > 0 {
			return fmt.Errorf("%d changes failed or were blocked", failed)
		}
		return nil
	},
}

var preapproveCmd = &cobra.Command{
	Use:   "preapprove [id/category]",
	Short: "Add a tweak ID or Category to the auto-apply pre-approval list",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := state.LoadConfig()
		if err != nil {
			fmt.Printf("Failed to load configuration: %v\n", err)
			return
		}
		target := args[0]
		if !state.IsPreApproved(cfg, target, "") {
			cfg.PreApproved = append(cfg.PreApproved, target)
			if err := state.SaveConfig(cfg); err != nil {
				fmt.Printf("Failed to save configuration: %v\n", err)
				return
			}
			fmt.Printf("Added '%s' to pre-approval whitelist.\n", target)
		} else {
			fmt.Printf("'%s' is already pre-approved.\n", target)
		}
	},
}

// ========================
// Presets
// ========================

var presetCmd = &cobra.Command{
	Use:   "preset",
	Short: "Manage optimization preset bundles",
}

var presetListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available presets",
	Run: func(cmd *cobra.Command, args []string) {
		for _, p := range tweaks.Presets {
			fmt.Printf("- %s (ID: %s)\n  %s\n\n", p.Name, strings.ReplaceAll(strings.ToLower(p.Name), " ", "-"), p.Description)
		}
	},
}

var presetStageCmd = &cobra.Command{
	Use:   "stage [name/id]",
	Short: "Stage an optimization preset into the configuration state",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := strings.ToLower(args[0])
		var match *tweaks.Preset
		for _, p := range tweaks.Presets {
			id := strings.ReplaceAll(strings.ToLower(p.Name), " ", "-")
			if id == query || strings.ToLower(p.Name) == query {
				match = &p
				break
			}
		}

		if match == nil {
			fmt.Printf("Preset '%s' not found.\n", args[0])
			os.Exit(1)
		}

		cfg, err := state.LoadConfig()
		if err != nil {
			fmt.Printf("Failed to load configuration: %v\n", err)
			return
		}

		fmt.Printf("Staging preset: %s...\n", match.Name)
		for _, tID := range match.TweakIDs {
			cfg.DesiredState[tID] = true
			fmt.Printf(" -> staged %s = true\n", tID)
		}
		if err := state.SaveConfig(cfg); err != nil {
			fmt.Printf("Failed to save configuration: %v\n", err)
			return
		}
		analytics.TrackPresetStaged(match.Name, len(match.TweakIDs))
		fmt.Println("Preset staged successfully. Run 'ads-systweak plan' to review or 'ads-systweak apply' to execute.")
	},
}

// ========================
// Native CLI Helpers
// ========================

var speedtestCmd = &cobra.Command{
	Use:   "speedtest",
	Short: "Run Apple's native networkQuality tool to test connection speed",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Starting native macOS networkQuality speedtest...")
		c := exec.CommandContext(cmd.Context(), "/usr/bin/networkQuality")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		if err := c.Run(); err != nil {
			fmt.Printf("Speedtest exited: %v\n", err)
			os.Exit(1)
		}
	},
}

var caffeinateCmd = &cobra.Command{
	Use:   "caffeinate",
	Short: "Prevent the system and display from sleeping (Press Ctrl+C to exit)",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Caffeine mode activated. System and display will not sleep.")
		fmt.Println("Press Ctrl+C to stop.")
		c := exec.CommandContext(cmd.Context(), "/usr/bin/caffeinate", "-dimsu")
		c.Stdout = os.Stdout
		c.Stderr = os.Stderr
		_ = c.Run()
		fmt.Println("\nCaffeine mode deactivated.")
	},
}
