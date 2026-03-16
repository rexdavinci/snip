package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"

	"github.com/rexdavinci/snip/internal/storage"
	"github.com/spf13/cobra"
)

// openEditor opens the user's default editor and returns the edited content.
func openEditor(initial string) (string, error) {
	// Create a temp file
	tmpDir := os.TempDir()
	tmpFile := filepath.Join(tmpDir, "snip_edit_tmp.txt")

	// Write initial content
	if err := os.WriteFile(tmpFile, []byte(initial), 0644); err != nil {
		return "", err
	}

	// Determine editor
	editor := os.Getenv("EDITOR")
	if editor == "" {
		// fallback editors
		editor = "nano"
	}

	// Launch editor
	cmd := exec.Command(editor, tmpFile)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return "", err
	}

	// Read edited content
	edited, err := os.ReadFile(tmpFile)
	if err != nil {
		return "", err
	}

	return string(edited), nil
}

var editEditorCmd = &cobra.Command{
	Use:   "edit-body <id>",
	Short: "Edit snippet body using your default editor ($EDITOR)",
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

		// Open editor with existing body
		edited, err := openEditor(s.Body)
		if err != nil {
			fmt.Println("editor error:", err)
			return
		}

		// Update DB
		if err := db.UpdateSnippetBody(id, edited); err != nil {
			fmt.Println("update error:", err)
			return
		}

		fmt.Println("Updated snippet body", id)
	},
}

func init() {
	// Register the new command
	rootCmd.AddCommand(editEditorCmd)
}
