package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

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

		start := time.Now()

		repoCh := make(chan string, 100)
		var found, added, skipped, invalid atomic.Int32

		collectorDone := make(chan struct{})
		go func() {
			defer close(collectorDone)
			for repoPath := range repoCh {
				found.Add(1)
				if addErr := s.Add(repoPath); addErr != nil {
					if strings.Contains(addErr.Error(), "already tracked") {
						skipped.Add(1)
					} else {
						invalid.Add(1)
						fmt.Fprintln(os.Stderr, "Error:", addErr)
					}
				} else {
					added.Add(1)
					fmt.Println(repoPath)
				}
			}
		}()

		filepath.WalkDir(absPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.Name() == ".git" {
				repoCh <- filepath.Dir(path)
				return filepath.SkipDir
			}
			return nil
		})

		close(repoCh)
		<-collectorDone

		elapsed := time.Since(start)
		fmt.Fprintf(os.Stderr, "Found: %d\n", found.Load())
		fmt.Fprintf(os.Stderr, "Added: %d\n", added.Load())
		fmt.Fprintf(os.Stderr, "Already tracked: %d\n", skipped.Load())
		fmt.Fprintf(os.Stderr, "Time: %.2fs\n", elapsed.Seconds())

		return nil
	},
}
