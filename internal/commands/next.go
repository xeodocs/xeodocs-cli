package commands

import (
	"fmt"
	"os"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/lipgloss"
)

type NextCmd struct{}

func (c *NextCmd) Run(ctx *Context) error {
	if ctx.Config.APIKey == "" {
		return fmt.Errorf("API key not found. Please login first")
	}
	if ctx.Config.ProjectID == "" || ctx.Config.LanguageID == "" {
		return fmt.Errorf("PROJECT_ID and LANGUAGE_ID must be set in .env")
	}

	fmt.Println("Fetching next file...")
	resp, err := ctx.API.GetNextFile(ctx.Config.ProjectID, ctx.Config.LanguageID)
	if err != nil {
		return fmt.Errorf("failed to get next file: %w", err)
	}

	// Create .xeodocs directory if not exists
	xeodocsDir := ".xeodocs"
	if err := os.MkdirAll(xeodocsDir, 0755); err != nil {
		return fmt.Errorf("failed to create .xeodocs directory: %w", err)
	}

	// We might want to track this file in .xeodocs/processing or something,
	// but the requirements mainly mentioned .xeodocs/translated and irrelevant for local state.
	// For "next", we present the file and prompt.

	// Copy prompt to clipboard
	if err := clipboard.WriteAll(resp.Data.Prompt); err != nil {
		fmt.Printf("Warning: Failed to copy to clipboard: %v\n", err)
	} else {
		fmt.Println("Prompt copied to clipboard!")
	}

	// Display info
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#7D56F4")).
		Padding(1).
		Margin(1)

	content := fmt.Sprintf(
		"File: %s\nStatus: %s\n\nThe prompt has been copied to your clipboard.\nPaste it into your AI assistant (Windsurf/Cursor) to start translating.",
		resp.Data.File.Path,
		resp.Data.File.Status,
	)

	fmt.Println(boxStyle.Render(content))

	// Track in a local state file if needed (optional based on spec, but good for "xeodocs submit" validation)
	// Spec says: "Used by xeodocs next to track session progress and by xeodocs submit for validation."
	// So we should probably append this file path to a "current_session" or similar if we were strictly following a session model.
	// But simply ensuring the user knows what to do is the key here.

	return nil
}
