package cmd

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"git-track/internal/git"
	"git-track/internal/monitor"
	"git-track/internal/store"

	"github.com/spf13/cobra"
)

var (
	statusUseGit  bool
	statusBench   bool
)

func init() {
	statusCmd.Flags().BoolVar(&statusUseGit, "git", false, "use system git instead of go-git")
	statusCmd.Flags().BoolVar(&statusBench, "bench", false, "show benchmark info")
	statusCmd.Flags().MarkHidden("bench")
	rootCmd.AddCommand(statusCmd)
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status of all tracked repositories",
	Long:  `Check all tracked git repositories and show those with uncommitted changes.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		s, err := store.New()
		if err != nil {
			return err
		}

		repos, err := s.List()
		if err != nil {
			return err
		}

		if len(repos) == 0 {
			fmt.Println("No repositories tracked. Use 'git-track add <path>' to add one.")
			return nil
		}

		start := time.Now()

		backend := git.Default
		if statusUseGit {
			backend = git.NewCLIBackend()
		}

		workers := runtime.NumCPU() * 2
		if workers > len(repos) {
			workers = len(repos)
		}

		type result struct {
			path string
			st   monitor.Status
		}

		repoCh := make(chan store.Repo, len(repos))
		resultCh := make(chan result, len(repos))

		for i := 0; i < workers; i++ {
			go func() {
				for repo := range repoCh {
					st := monitor.Check(backend, repo.Path)
					resultCh <- result{path: repo.Path, st: st}
				}
			}()
		}

		go func() {
			for _, repo := range repos {
				repoCh <- repo
			}
			close(repoCh)
		}()

		var changedCount int
		for i := 0; i < len(repos); i++ {
			res := <-resultCh
			if res.st.Error != nil {
				fmt.Fprintf(os.Stderr, "Error checking %s: %v\n", res.path, res.st.Error)
				continue
			}
			if res.st.HasChanges {
				fmt.Println(res.st.Path)
				changedCount++
			}
		}

		elapsed := time.Since(start)
		if statusBench {
			fmt.Fprintf(os.Stderr, "Backend : %s\n", backend.Name())
			fmt.Fprintf(os.Stderr, "Repos   : %d\n", len(repos))
			fmt.Fprintf(os.Stderr, "Changed : %d\n", changedCount)
			fmt.Fprintf(os.Stderr, "Time    : %.2fs\n", elapsed.Seconds())
		} else {
			fmt.Fprintf(os.Stderr, "Time: %.2fs\n", elapsed.Seconds())
		}

		return nil
	},
}
