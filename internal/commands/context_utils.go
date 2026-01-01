package commands

import (
	"fmt"

	"github.com/xeodocs/xeodocs-cli/internal/config"
)

// ResolveContext determines the ProjectID and LanguageID for the current execution context.
// It follows this precedence:
// 1. Identify Project Slug from git remote.
// 2. Look for Project in Config.
// 3. If not in Config, fetch from API.
// 4. Identify Language Code from git branch.
// 5. Look for Language in Config (under the Project).
// 6. If not in Config, fetch from API.
func ResolveContext(ctx *Context) (string, string, error) {
	// 1. Get Project Slug
	slug, err := GetRepoSlug(ctx.Config.Environment)
	if err != nil {
		return "", "", fmt.Errorf("could not determine project context: %w", err)
	}

	var projectID string
	var projectConfig *config.ProjectConfig

	// 2. Look in Config
	projectConfig = ctx.Config.GetProjectConfig(slug)
	if projectConfig != nil {
		projectID = projectConfig.ID
	}

	// 3. If not found, fetch from API
	if projectID == "" {
		fmt.Printf("Project '%s' not found in local config, fetching from API...\n", slug)
		// We need to find project by slug. Since API only has GetProjects (list), we use that.
		projects, err := ctx.API.GetProjects()
		if err != nil {
			return "", "", fmt.Errorf("failed to fetch projects from API: %w", err)
		}

		for _, p := range projects {
			if p.Slug == slug {
				if !p.IsActive {
					return "", "", fmt.Errorf("project '%s' is inactive", slug)
				}
				projectID = p.ID
				break
			}
		}

		if projectID == "" {
			return "", "", fmt.Errorf("project '%s' not found in API", slug)
		}
	}

	// 4. Get Language Code
	code, err := GetLanguageCode()
	if err != nil {
		return "", "", fmt.Errorf("could not determine language context: %w", err)
	}

	var languageID string

	// 5. Look in Config
	if projectConfig != nil {
		for _, l := range projectConfig.Languages {
			if l.Code == code {
				languageID = l.ID
				break
			}
		}
	}

	// 6. If not found, fetch from API
	if languageID == "" {
		fmt.Printf("Language '%s' not found in local config, fetching from API...\n", code)
		langs, err := ctx.API.GetProjectLanguages(projectID)
		if err != nil {
			return "", "", fmt.Errorf("failed to fetch languages from API: %w", err)
		}

		for _, l := range langs {
			if l.Code == code {
				languageID = l.ID
				break
			}
		}

		if languageID == "" {
			return "", "", fmt.Errorf("language '%s' not found for project '%s'", code, slug)
		}
	}

	// Optional: We could update the config here to cache the findings, but Config struct methods might not be safe for concurrent use (though CLI is single threaded).
	// For now, we just return the IDs.
	// Actually, saving it would be good for performance next time.
	// But let's stick to reading only for this function to avoid side effects unless requested.
	// The requirement says "guardarlo en el archivo .../config.yaml".
	// "El valor para PROJECT_ID ... obtener el project ID y guardarlo"
	// So we SHOULD save it.

	if projectConfig == nil || languageID == "" {
		// We found new info, save it.
		// Note: AddProject saves both project and language.
		if err := ctx.Config.AddProject(projectID, slug, languageID, code); err != nil {
			// Log warning but don't fail operation
			fmt.Printf("Warning: failed to update config cache: %v\n", err)
		}
	}

	return projectID, languageID, nil
}
