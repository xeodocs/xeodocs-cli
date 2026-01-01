package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	goyaml "gopkg.in/yaml.v3"
)

type Config struct {
	Environment string
	APIURL      string
	APIKey      string
	Projects    []ProjectConfig
}

// LocalConfig represents the structure of ~/.xeodocs-cli/config.yaml
type LocalConfig struct {
	APIKey   string          `yaml:"api_key"`
	Projects []ProjectConfig `yaml:"projects"`
}

type ProjectConfig struct {
	ID        string           `yaml:"id"`
	Slug      string           `yaml:"slug"`
	Languages []LanguageConfig `yaml:"languages"`
}

type LanguageConfig struct {
	ID   string `yaml:"id"`
	Code string `yaml:"code"`
}

var k = koanf.New(".")

func GetConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".xeodocs-cli"), nil
}

func GetConfigPath() (string, error) {
	dir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

func Load() *Config {
	// 1. Load from .env file (optional, mainly for ENVIRONMENT)
	if err := k.Load(file.Provider(".env"), dotenv.Parser()); err != nil {
		// Ignore error if .env doesn't exist
	}

	// 2. Load from environment variables
	k.Load(env.Provider("", ".", func(s string) string {
		return strings.ToLower(s)
	}), nil)

	// 3. Load from ~/.xeodocs-cli/config.yaml for APIKey and Projects
	var localCfg LocalConfig
	configPath, err := GetConfigPath()
	if err == nil {
		if data, err := os.ReadFile(configPath); err == nil {
			goyaml.Unmarshal(data, &localCfg)
		}
	}

	environment := k.String("environment")
	if environment == "" {
		environment = k.String("ENVIRONMENT")
	}
	if environment == "" {
		environment = "production"
	}

	// Hardcoded API URL based on environment
	var apiURL string
	switch environment {
	case "development":
		apiURL = "http://dev-api.xeodocs.localhost:12110"
	case "staging":
		apiURL = "https://staging-api.xeodocs.com"
	case "production":
		apiURL = "https://api.xeodocs.com"
	default:
		apiURL = "https://api.xeodocs.com"
	}

	// Override API Key if present in local config
	apiKey := k.String("api_key")
	if apiKey == "" {
		apiKey = k.String("API_KEY")
	}
	if apiKey == "" {
		apiKey = localCfg.APIKey
	}

	return &Config{
		Environment: environment,
		APIURL:      apiURL,
		APIKey:      apiKey,
		Projects:    localCfg.Projects,
	}
}

func (c *Config) GetProjectConfig(slug string) *ProjectConfig {
	for i := range c.Projects {
		if c.Projects[i].Slug == slug {
			return &c.Projects[i]
		}
	}
	return nil
}

func (c *Config) SaveAPIKey(key string) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Read existing config to preserve other fields
	var localCfg LocalConfig

	if data, err := os.ReadFile(configPath); err == nil {
		if err := goyaml.Unmarshal(data, &localCfg); err != nil {
			// If we can't parse it, we'll just overwrite it with new key
			// preserving nothing, but this is a tradeoff.
			// Ideally we'd log a warning.
		}
	}

	localCfg.APIKey = key

	// Marshal back to YAML
	data, err := goyaml.Marshal(&localCfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	// Update current config instance as well
	c.APIKey = key

	return nil
}

func (c *Config) AddProject(projectID, projectSlug, languageID, languageCode string) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}

	// Read existing config
	var localCfg LocalConfig
	if data, err := os.ReadFile(configPath); err == nil {
		goyaml.Unmarshal(data, &localCfg)
	}

	// Find or create project
	var project *ProjectConfig
	for i := range localCfg.Projects {
		if localCfg.Projects[i].ID == projectID {
			project = &localCfg.Projects[i]
			break
		}
	}

	if project == nil {
		localCfg.Projects = append(localCfg.Projects, ProjectConfig{
			ID:   projectID,
			Slug: projectSlug,
		})
		project = &localCfg.Projects[len(localCfg.Projects)-1]
	}

	// Check if language exists
	langExists := false
	for _, l := range project.Languages {
		if l.ID == languageID {
			langExists = true
			break
		}
	}

	if !langExists {
		project.Languages = append(project.Languages, LanguageConfig{
			ID:   languageID,
			Code: languageCode,
		})
	}

	// Save back
	data, err := goyaml.Marshal(&localCfg)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(configPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	// Update runtime config
	c.Projects = localCfg.Projects

	return nil
}
