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

var scanFzf bool

func init() {
	scanCmd.Flags().BoolVar(&scanFzf, "fzf", false, "select repositories to add via fzf")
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

		if scanFzf {
			return scanInteractive(absPath, s)
		}
		return scanAuto(absPath, s)
	},
}

func scanAuto(absPath string, s *store.Store) error {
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
}

func scanInteractive(absPath string, s *store.Store) error {
	var allRepos []string
	filepath.WalkDir(absPath, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Name() == ".git" {
			allRepos = append(allRepos, filepath.Dir(path))
			return filepath.SkipDir
		}
		return nil
	})

	if len(allRepos) == 0 {
		fmt.Println("No repositories found.")
		return nil
	}

	existing, err := s.List()
	if err != nil {
		return err
	}
	normalize := func(p string) string {
		p = filepath.Clean(p)
		p = strings.ReplaceAll(p, "/", string(filepath.Separator))
		return strings.ToLower(p)
	}
	existingMap := make(map[string]bool, len(existing))
	for _, r := range existing {
		existingMap[normalize(r.Path)] = true
	}

	newRepos := make([]string, 0, len(allRepos))
	for _, p := range allRepos {
		if !existingMap[normalize(p)] {
			newRepos = append(newRepos, p)
		}
	}

	if len(newRepos) == 0 {
		fmt.Println("No new repositories found.")
		return nil
	}

	selected, err := fzfSelect(newRepos, true)
	if err != nil {
		return err
	}
	if len(selected) == 0 {
		return nil
	}

	for _, p := range selected {
		if err := s.Add(p); err != nil {
			fmt.Fprintf(os.Stderr, "Error adding %s: %v\n", p, err)
			continue
		}
		fmt.Println(p)
	}

	return nil
}
