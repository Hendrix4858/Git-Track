package cmd

import (
	"fmt"
	"os"

	"git-track/internal/store"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(listCmd)
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all tracked repositories",
	Long:  `List all git repositories currently being tracked.`,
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
			fmt.Println("No repositories tracked.")
			return nil
		}

		for _, r := range repos {
			if _, err := os.Stat(r.Path); os.IsNotExist(err) {
				fmt.Printf("%s (not found)\n", r.Path)
			} else {
				fmt.Println(r.Path)
			}
		}
		return nil
	},
}
