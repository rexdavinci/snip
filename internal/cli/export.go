package cli

import (
    "fmt"
    "github.com/spf13/cobra"
    "github.com/rexdavinci/snip/internal/storage"
)

var exportFile string

var exportCmd = &cobra.Command{
    Use:   "export",
    Short: "Export all snippets to JSON file",
    Run: func(cmd *cobra.Command, args []string) {
        if exportFile == "" {
            fmt.Println("Please provide --file path")
            return
        }
        db, err := storage.OpenDefault()
        if err != nil {
            fmt.Println("storage error:", err)
            return
        }
        if err := db.ExportSnippets(exportFile); err != nil {
            fmt.Println("export error:", err)
            return
        }
        fmt.Println("Exported to", exportFile)
    },
}

func init() {
    exportCmd.Flags().StringVar(&exportFile, "file", "", "Path to export JSON file")
    rootCmd.AddCommand(exportCmd)
}
