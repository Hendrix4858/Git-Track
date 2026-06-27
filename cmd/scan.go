package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"git-track/internal/git"
	"git-track/internal/store"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(scanCmd)
}

var scanCmd = &cobra.Command{
	Use:   "scan [path]",
	Short: "Scan a directory for git repositories",
	Long: `Scan a directory for git repositories and add them to the tracking list.
If no path is given, the current directory is scanned.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		scanPath := "."
		if len(args) == 1 {
			scanPath = args[0]
		}

		absPath, err := filepath.Abs(scanPath)
		if err != nil {
			return fmt.Errorf("cannot resolve path: %w", err)
		}
		absPath = filepath.Clean(absPath)

		info, err := os.Stat(absPath)
		if err != nil {
			return fmt.Errorf("cannot access path: %w", err)
		}
		if !info.IsDir() {
			return fmt.Errorf("not a directory: %s", absPath)
		}

		s, err := store.New()
		if err != nil {
			return err
		}

		var found, added, skipped, invalid int

		walkErr := filepath.WalkDir(absPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.Name() != ".git" {
				return nil
			}

			parent := filepath.Dir(path)
			if git.IsRepo(parent) {
				found++
				if addErr := s.Add(parent); addErr != nil {
					if strings.Contains(addErr.Error(), "already tracked") {
						skipped++
					} else {
						invalid++
					}
				} else {
					added++
				}
			}
			return filepath.SkipDir
		})

		if walkErr != nil {
			return fmt.Errorf("scan error: %w", walkErr)
		}

		fmt.Printf("Found repositories: %d\n", found)
		fmt.Printf("Added: %d\n", added)
		fmt.Printf("Already tracked: %d\n", skipped)
		fmt.Printf("Invalid: %d\n", invalid)

		return nil
	},
}
