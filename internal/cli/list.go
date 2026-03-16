package cli

import (
	"fmt"

	"github.com/rexdavinci/snip/internal/storage"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List snippets",
	Run: func(cmd *cobra.Command, args []string) {
		db, err := storage.OpenDefault()
		if err != nil {
			fmt.Println("storage error:", err)
			return
		}
		items, err := db.ListSnippets(100, 0)
		if err != nil {
			fmt.Println("list error:", err)
			return
		}
		for _, s := range items {
			fmt.Printf("%d\t%s\t%s\t%v\n", s.ID, s.Title, s.Language, s.Tags)
		}
	},
}
