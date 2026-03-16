package cli

import (
    "fmt"
    "strconv"

    "github.com/spf13/cobra"
    "github.com/rexdavinci/snip/internal/storage"
    "github.com/atotto/clipboard"
)

var getClip bool

var getCmd = &cobra.Command{
    Use:   "get <id>",
    Short: "Get snippet body",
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

        s, err := db.GetSnippet(id)
        if err != nil {
            fmt.Println("get error:", err)
            return
        }

        if getClip {
            if err := clipboard.WriteAll(s.Body); err != nil {
                fmt.Println("clipboard error:", err)
                return
            }
            fmt.Println("Copied to clipboard")
            return
        }

        fmt.Println(s.Body)
    },
}

func init() {
    getCmd.Flags().BoolVar(&getClip, "clip", false, "Copy snippet body to clipboard")
}
