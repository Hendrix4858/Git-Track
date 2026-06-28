package cmd

import (
	"fmt"
	"os"

	"git-track/internal/store"

	"github.com/spf13/cobra"
)

var removeFzf bool

func init() {
	removeCmd.Flags().BoolVar(&removeFzf, "fzf", false, "select repositories to remove via fzf")
	rootCmd.AddCommand(removeCmd)
}

var removeCmd = &cobra.Command{
	Use:   "remove <path>",
	Short: "Remove a git repository from tracking",
	Long:  `Remove a git repository from the tracking list.`,
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		if removeFzf {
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
			paths := make([]string, len(repos))
			for i, r := range repos {
				paths[i] = r.Path
			}
			selected, err := fzfSelect(paths, true)
			if err != nil {
				return err
			}
			if len(selected) == 0 {
				return nil
			}
			for _, p := range selected {
				if err := s.Remove(p); err != nil {
					fmt.Fprintf(os.Stderr, "Error removing %s: %v\n", p, err)
					continue
				}
				fmt.Printf("Removed: %s\n", p)
			}
			return nil
		}

		if len(args) == 0 {
			return fmt.Errorf("requires a path argument or --fzf flag")
		}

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
