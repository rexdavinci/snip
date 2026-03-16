package cli

import (
	"fmt"
	"strings"

	"github.com/rexdavinci/snip/internal/storage"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <query>",
	Short: "Search snippets",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		q := strings.Join(args, " ")
		db, err := storage.OpenDefault()
		if err != nil {
			fmt.Println("storage error:", err)
			return
		}
		items, err := db.SearchSnippets(q, 100, 0)
		if err != nil {
			fmt.Println("search error:", err)
			return
		}
		for _, s := range items {
			fmt.Printf("%d\t%s\t%s\t%v\n", s.ID, s.Title, s.Language, s.Tags)
		}
	},
}

func init() {
	rootCmd.AddCommand(searchCmd)
}
