package commands

import (
	"fmt"
	"os/exec"
	"strings"
)

// GetRepoSlug attempts to determine the project slug from the git remote url.
// Repo names follow format:
// development: development-[slug]
// staging: staging-[slug]
// production: [slug]
func GetRepoSlug(env string) (string, error) {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get git remote url: %w. Are you in a git repository?", err)
	}

	url := strings.TrimSpace(string(out))
	// Extract repo name
	// URLs can be https://github.com/xeodocs-projects/repo.git or git@github.com:xeodocs-projects/repo.git

	// Remove .git suffix
	url = strings.TrimSuffix(url, ".git")

	parts := strings.Split(url, "/")
	repoName := parts[len(parts)-1]

	// Logic to extract slug based on env/repo name convention
	// But actually, the repo name IS what we have locally.
	// If we are in `development-myproject`, the slug is `myproject`.
	// We can try to strip known prefixes.

	if strings.HasPrefix(repoName, "development-") {
		return strings.TrimPrefix(repoName, "development-"), nil
	}
	if strings.HasPrefix(repoName, "staging-") {
		return strings.TrimPrefix(repoName, "staging-"), nil
	}

	// If no prefix, assume production or plain slug
	return repoName, nil
}

// GetLanguageCode attempts to determine language code from current branch.
// Convention: local-[code]
func GetLanguageCode() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}
	branch := strings.TrimSpace(string(out))

	if strings.HasPrefix(branch, "local-") {
		return strings.TrimPrefix(branch, "local-"), nil
	}

	// If branch doesn't match convention, maybe return error or try to use branch as code?
	// User said "obtained ... from the active branch name".
	// Let's assume strict convention or fallback?
	// If branch is 'main', we probably aren't in a translation branch.
	if branch == "main" {
		return "", fmt.Errorf("current branch is 'main', please checkout a language branch (e.g., local-es)")
	}

	return "", fmt.Errorf("current branch '%s' does not follow 'local-[code]' convention", branch)
}
