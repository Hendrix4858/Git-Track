package cmd

import (
	"fmt"
	"os"

	"git-track/internal/monitor"
	"git-track/internal/store"

	"github.com/spf13/cobra"
)

func init() {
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

		for _, r := range repos {
			st := monitor.Check(r.Path)
			if st.Error != nil {
				fmt.Fprintf(os.Stderr, "Error checking %s: %v\n", r.Path, st.Error)
				continue
			}
			if st.HasChanges {
				fmt.Println(st.Path)
			}
		}

		return nil
	},
}
