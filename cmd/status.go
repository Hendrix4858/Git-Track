package cmd

import (
	"fmt"
	"os"
	"runtime"

	"git-track/internal/git"
	"git-track/internal/monitor"
	"git-track/internal/store"

	"github.com/spf13/cobra"
)

var (
	statusRemote    bool
	flagUncommitted bool
	flagUnpushed    bool
	flagNeedPull    bool
	flagDiverged    bool
	flagNotFound    bool
)

func init() {
	statusCmd.Flags().BoolVar(&statusRemote, "remote", false, "check remote tracking status (ahead/behind)")
	statusCmd.Flags().BoolVarP(&flagUncommitted, "uncommitted", "u", false, "show repos with uncommitted changes")
	statusCmd.Flags().BoolVarP(&flagUnpushed, "unpushed", "p", false, "show repos with unpushed commits")
	statusCmd.Flags().BoolVarP(&flagNeedPull, "need-pull", "l", false, "show repos behind remote")
	statusCmd.Flags().BoolVarP(&flagDiverged, "diverged", "d", false, "show repos that diverged from remote")
	statusCmd.Flags().BoolVarP(&flagNotFound, "not-found", "n", false, "show repos that no longer exist")
	rootCmd.AddCommand(statusCmd)
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status of all tracked repositories",
	Long: `Check all tracked git repositories and show those with abnormal states.

Flags filter which states to show. When no flags given, only local states
(uncommitted, not found) are shown. Use --remote or -p/-l/-d to check
remote tracking status.`,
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

		backend := git.Default

		noFlags := !flagUncommitted && !flagUnpushed && !flagNeedPull && !flagDiverged && !flagNotFound
		needsRemote := statusRemote || flagUnpushed || flagNeedPull || flagDiverged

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
					st := monitor.Check(backend, repo.Path, needsRemote)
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

		var errMsgs []string
		for i := 0; i < len(repos); i++ {
			res := <-resultCh
			if res.st.Error != nil {
				errMsgs = append(errMsgs, fmt.Sprintf("Error checking %s: %v", res.path, res.st.Error))
				continue
			}
			if matchStatus(res.st, noFlags) {
				fmt.Println(res.st.Path)
			}
		}

		for _, m := range errMsgs {
			fmt.Fprintln(os.Stderr, m)
		}

		return nil
	},
}

func matchStatus(st monitor.Status, noFlags bool) bool {
	if noFlags {
		return st.NotFound || st.HasChanges
	}
	if flagNotFound && st.NotFound {
		return true
	}
	if flagUncommitted && st.HasChanges {
		return true
	}
	if flagUnpushed && st.Ahead > 0 {
		return true
	}
	if flagNeedPull && st.Behind > 0 {
		return true
	}
	return flagDiverged && st.Ahead > 0 && st.Behind > 0
}
