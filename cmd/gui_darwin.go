//go:build darwin && cgo

package cmd

import (
	"ads-systweak/ui"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(&cobra.Command{Use: "gui", Short: "Open the native macOS interface", Args: cobra.NoArgs, Run: func(*cobra.Command, []string) { ui.StartApp() }})
}
