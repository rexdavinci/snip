package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rexdavinci/snip/internal/model"
	"github.com/rexdavinci/snip/internal/storage"
	"github.com/spf13/cobra"
)

var addTitle string
var addTags string
var addLang string

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a snippet",
	Run: func(cmd *cobra.Command, args []string) {
		// read body from stdin
		info, _ := os.Stdin.Stat()
		var body string
		if (info.Mode() & os.ModeCharDevice) == 0 {
			scanner := bufio.NewScanner(os.Stdin)
			var sb strings.Builder
			for scanner.Scan() {
				sb.WriteString(scanner.Text() + "\n")
			}
			body = sb.String()
		} else {
			fmt.Println("No body provided on stdin. Use --body or pipe content.")
			return
		}

		s := model.Snippet{
			Title:     addTitle,
			Tags:      filterEmpty(strings.Split(addTags, ",")),
			Language:  addLang,
			Body:      body,
			Encrypted: false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		db, err := storage.OpenDefault()
		if err != nil {
			fmt.Println("storage error:", err)
			return
		}
		id, err := db.InsertSnippet(&s)
		if err != nil {
			fmt.Println("insert error:", err)
			return
		}
		fmt.Printf("Added snippet %d\n", id)
	},
}

func init() {
	addCmd.Flags().StringVar(&addTitle, "title", "untitled", "Snippet title")
	addCmd.Flags().StringVar(&addTags, "tags", "", "Comma-separated tags")
	addCmd.Flags().StringVar(&addLang, "lang", "", "Language")
}

// helper to remove empty tags
func filterEmpty(in []string) []string {
	out := make([]string, 0, len(in))
	for _, t := range in {
		t = strings.TrimSpace(t)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}
