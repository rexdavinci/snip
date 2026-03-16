package cli

import (
    "fmt"

    "github.com/spf13/cobra"
    "github.com/rexdavinci/snip/internal/storage"
)

var importFile string

var importCmd = &cobra.Command{
    Use:   "import",
    Short: "Import snippets from JSON file",
    Run: func(cmd *cobra.Command, args []string) {
        if importFile == "" {
            fmt.Println("Please provide --file path")
            return
        }
        db, err := storage.OpenDefault()
        if err != nil {
            fmt.Println("storage error:", err)
            return
        }
        n, err := db.ImportSnippets(importFile)
        if err != nil {
            fmt.Println("import error:", err)
            return
        }
        fmt.Printf("Imported %d snippets\n", n)
    },
}

func init() {
    importCmd.Flags().StringVar(&importFile, "file", "", "Path to import JSON file")
    rootCmd.AddCommand(importCmd)
}
