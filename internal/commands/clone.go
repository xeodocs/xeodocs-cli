package commands

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/xeodocs/xeodocs-cli/internal/api"
)

type CloneCmd struct {
	Slug string `arg:"" optional:"" help:"Project slug to clone"`
}

func (c *CloneCmd) Run(ctx *Context) error {
	if ctx.Config.APIKey == "" {
		return fmt.Errorf("API key not found. Please login first")
	}

	var project api.Project
	var err error

	if c.Slug != "" {
		// If slug is provided, we need to find the project by slug
		projects, err := ctx.API.GetProjects()
		if err != nil {
			return fmt.Errorf("failed to fetch projects: %w", err)
		}
		found := false
		for _, p := range projects {
			if p.Slug == c.Slug {
				// Check if active
				if !p.IsActive {
					return fmt.Errorf("project '%s' is not active", p.Name)
				}
				project = p
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("project with slug '%s' not found", c.Slug)
		}
	} else {
		// Interactive selection
		fmt.Println("Fetching available projects..." + "ENVIRONMENT: " + ctx.Config.Environment)
		projects, err := ctx.API.GetProjects()
		if err != nil {
			return fmt.Errorf("failed to fetch projects: %w", err)
		}

		// Filter active projects
		var activeProjects []api.Project
		for _, p := range projects {
			if p.IsActive {
				activeProjects = append(activeProjects, p)
			}
		}
		projects = activeProjects

		if len(projects) == 0 {
			fmt.Println("No active projects found.")
			return nil
		}

		fmt.Println("Available projects:")
		for i, p := range projects {
			fmt.Printf("[%d] %s (%s)\n", i+1, p.Name, p.Slug)
		}

		fmt.Print("Select a project (number): ")
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}

		index, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || index < 1 || index > len(projects) {
			return fmt.Errorf("invalid selection")
		}

		project = projects[index-1]
	}

	fmt.Printf("Selected project: %s\n", project.Name)

	// Now select language
	fmt.Println("Fetching languages...")
	languages, err := ctx.API.GetProjectLanguages(project.ID)
	if err != nil {
		return fmt.Errorf("failed to fetch languages: %w", err)
	}

	if len(languages) == 0 {
		return fmt.Errorf("no languages found for this project")
	}

	var language api.Language
	if len(languages) == 1 {
		language = languages[0]
		fmt.Printf("Auto-selecting only available language: %s (%s)\n", language.Name, language.Code)
	} else {
		fmt.Println("Available languages:")
		for i, l := range languages {
			fmt.Printf("[%d] %s (%s)\n", i+1, l.Name, l.Code)
		}

		fmt.Print("Select a language to work on (number): ")
		reader := bufio.NewReader(os.Stdin)
		input, err := reader.ReadString('\n')
		if err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}

		index, err := strconv.Atoi(strings.TrimSpace(input))
		if err != nil || index < 1 || index > len(languages) {
			return fmt.Errorf("invalid selection")
		}

		language = languages[index-1]
	}

	// Save to config
	if err := ctx.Config.AddProject(project.ID, project.Slug, language.ID, language.Code); err != nil {
		fmt.Printf("Warning: failed to save project config: %v\n", err)
	} else {
		fmt.Println("Project configuration saved.")
	}

	// Construct Fork URL and Repo Name
	env := ctx.Config.Environment
	var repoName string
	switch env {
	case "development":
		repoName = fmt.Sprintf("development-%s", project.Slug)
	case "staging":
		repoName = fmt.Sprintf("staging-%s", project.Slug)
	default:
		// production or other
		repoName = project.Slug
	}

	forkURL := fmt.Sprintf("https://github.com/xeodocs-projects/%s.git", repoName)

	// Clone repository
	fmt.Printf("Cloning repository from %s...\n", forkURL)
	if err := runGit("clone", forkURL); err != nil {
		return fmt.Errorf("git clone failed: %w", err)
	}

	fmt.Printf("\nProject cloned into ./%s\n", repoName)
	fmt.Printf("To start working:\n")
	fmt.Printf("  cd %s\n", repoName)
	fmt.Printf("  git checkout -b local-%s\n", language.Code)
	fmt.Printf("  xeodocs sync\n")

	return nil
}
