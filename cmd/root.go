package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "git-track",
	Short: "Monitor git repositories for uncommitted changes",
	Long: `Git-Track monitors one or more git repositories and reports
any uncommitted changes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
	Version: "0.0.1",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
