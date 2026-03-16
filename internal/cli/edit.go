package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/rexdavinci/snip/internal/storage"
	"github.com/spf13/cobra"
)

var editTitle string
var editTags string
var editLang string
var editBody string

var editCmd = &cobra.Command{
	Use:   "edit <id>",
	Short: "Edit snippet metadata or body",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			fmt.Println("invalid id:", args[0])
			return
		}

		db, err := storage.OpenDefault()
		if err != nil {
			fmt.Println("storage error:", err)
			return
		}

		// If no flags were provided, open editor
		if editTitle == "" && editTags == "" && editLang == "" && editBody == "" {
			s, err := db.GetSnippet(id)
			if err != nil {
				fmt.Println("get error:", err)
				return
			}

			edited, err := openEditor(s.Body)
			if err != nil {
				fmt.Println("editor error:", err)
				return
			}

			if err := db.UpdateSnippetBody(id, edited); err != nil {
				fmt.Println("update error:", err)
				return
			}

			fmt.Println("Updated snippet body", id)
			return
		}

		// If --body is provided, update only body
		if editBody != "" {
			if err := db.UpdateSnippetBody(id, editBody); err != nil {
				fmt.Println("update body error:", err)
				return
			}
			fmt.Println("Updated snippet body", id)
			return
		}

		// Otherwise update metadata
		s, err := db.GetSnippet(id)
		if err != nil {
			fmt.Println("get error:", err)
			return
		}

		if editTitle != "" {
			s.Title = editTitle
		}
		if editTags != "" {
			s.Tags = filterEmpty(strings.Split(editTags, ","))
		}
		if editLang != "" {
			s.Language = editLang
		}

		if err := db.UpdateSnippet(s); err != nil {
			fmt.Println("update error:", err)
			return
		}

		fmt.Println("Updated snippet", id)
	},
}

func init() {
	editCmd.Flags().StringVar(&editTitle, "title", "", "New title")
	editCmd.Flags().StringVar(&editTags, "tags", "", "New comma-separated tags")
	editCmd.Flags().StringVar(&editLang, "lang", "", "New language")
	editCmd.Flags().StringVar(&editBody, "body", "", "New snippet body")
}
