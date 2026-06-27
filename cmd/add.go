package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"git-track/internal/git"
	"git-track/internal/store"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(addCmd)
}

var addCmd = &cobra.Command{
	Use:   "add <path>",
	Short: "Add a git repository to track",
	Long:  `Add a git repository to the tracking list.`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		repoPath, err := filepath.Abs(args[0])
		if err != nil {
			return fmt.Errorf("cannot resolve path: %w", err)
		}
		repoPath = filepath.Clean(repoPath)

		info, err := os.Stat(repoPath)
		if err != nil {
			if os.IsNotExist(err) {
				return fmt.Errorf("path does not exist: %s", repoPath)
			}
			return fmt.Errorf("cannot access path: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("not a directory: %s", repoPath)
		}

		if !git.Default.IsRepo(repoPath) {
			return fmt.Errorf("not a git repository: %s", repoPath)
		}

		s, err := store.New()
		if err != nil {
			return err
		}

		if err := s.Add(repoPath); err != nil {
			return err
		}

		fmt.Printf("Added: %s\n", repoPath)
		return nil
	},
}
