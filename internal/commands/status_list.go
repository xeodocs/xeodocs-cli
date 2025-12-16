package commands

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

type StatusCmd struct{}

func (c *StatusCmd) Run(ctx *Context) error {
	if ctx.Config.APIKey == "" {
		return fmt.Errorf("API key not found. Please login first")
	}
	if ctx.Config.ProjectID == "" || ctx.Config.LanguageID == "" {
		return fmt.Errorf("PROJECT_ID and LANGUAGE_ID must be set in .env")
	}

	status, err := ctx.API.GetStatus(ctx.Config.ProjectID, ctx.Config.LanguageID)
	if err != nil {
		return fmt.Errorf("failed to get status: %w", err)
	}

	// Styles
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#7D56F4")).
		Padding(0, 1)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#7D56F4")).
		Width(20)

	valueStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA"))

	fmt.Println(titleStyle.Render(" Project Status "))
	fmt.Println()
	fmt.Println(labelStyle.Render("Pending Files:") + valueStyle.Render(fmt.Sprintf("%d", status.Data.PendingCount)))
	fmt.Println(labelStyle.Render("Outdated Files:") + valueStyle.Render(fmt.Sprintf("%d", status.Data.OutdatedCount)))
	fmt.Println(labelStyle.Render("Total Files:") + valueStyle.Render(fmt.Sprintf("%d", status.Data.TotalFiles)))

	// Progress Bar
	width := 40
	progress := int(status.Data.ProgressPercentage * float64(width) / 100)
	bar := ""
	for i := 0; i < width; i++ {
		if i < progress {
			bar += "█"
		} else {
			bar += "░"
		}
	}

	fmt.Println()
	fmt.Printf("Progress: [%s] %.1f%%\n", bar, status.Data.ProgressPercentage)

	return nil
}

type ListCmd struct{}

func (c *ListCmd) Run(ctx *Context) error {
	if ctx.Config.APIKey == "" {
		return fmt.Errorf("API key not found. Please login first")
	}
	if ctx.Config.ProjectID == "" || ctx.Config.LanguageID == "" {
		return fmt.Errorf("PROJECT_ID and LANGUAGE_ID must be set in .env")
	}

	files, err := ctx.API.ListFiles(ctx.Config.ProjectID, ctx.Config.LanguageID)
	if err != nil {
		return fmt.Errorf("failed to list files: %w", err)
	}

	headerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("205")).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true)

	fmt.Println(headerStyle.Render("Files requiring attention"))

	// Simple table
	if len(files) == 0 {
		fmt.Println("No files found.")
		return nil
	}

	// Filter for pending/outdated if we want strict adherence to "Files requiring attention"
	// or show all with status. The description says "Lists all files requiring attention".
	// So we should filter locally if the API returns all.

	count := 0
	for _, f := range files {
		if f.Status == "pending" || f.Status == "outdated" {
			statusColor := "#FF0000" // Red for pending
			if f.Status == "outdated" {
				statusColor = "#FFFF00" // Yellow for outdated
			}

			statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(statusColor))
			fmt.Printf("[%s] %s\n", statusStyle.Render(f.Status), f.Path)
			count++
		}
	}

	if count == 0 {
		fmt.Println("No files require attention.")
	}

	return nil
}
