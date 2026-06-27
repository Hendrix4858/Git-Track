package cmd

import (
	"fmt"

	"git-track/internal/store"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(removeCmd)
}

var removeCmd = &cobra.Command{
	Use:   "remove <path>",
	Short: "Remove a git repository from tracking",
	Long:  `Remove a git repository from the tracking list.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New()
		if err != nil {
			return err
		}

		if err := s.Remove(args[0]); err != nil {
			return err
		}

		fmt.Printf("Removed: %s\n", args[0])
		return nil
	},
}
