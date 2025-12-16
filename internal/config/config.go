package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
	goyaml "gopkg.in/yaml.v3"
)

type Config struct {
	Environment string `koanf:"environment"`
	APIURL      string `koanf:"api_url"`
	APIKey      string `koanf:"api_key"`
	ProjectID   string `koanf:"project_id"`
	LanguageID  string `koanf:"language_id"`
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
	// Load from .env file
	if err := k.Load(file.Provider(".env"), dotenv.Parser()); err != nil {
		if !os.IsNotExist(err) {
			// log.Printf("Error loading .env file: %v", err)
		}
	}

	// Normalize keys from .env to lowercase immediately
	for _, key := range k.Keys() {
		k.Set(strings.ToLower(key), k.Get(key))
	}

	// Load from ~/.xeodocs-cli/config.yaml
	configPath, err := GetConfigPath()
	if err == nil {
		if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
			if !os.IsNotExist(err) {
				// log.Printf("Error loading config file: %v", err)
			}
		}
	}

	// Load from environment variables
	k.Load(env.Provider("", ".", func(s string) string {
		return strings.ToLower(s)
	}), nil)

	var cfg Config
	if err := k.Unmarshal("", &cfg); err != nil {
		log.Fatalf("Error unmarshalling config: %v", err)
	}

	if cfg.APIURL == "" {
		cfg.APIURL = "https://api.xeodocs.com" // Default to production
	}
	if cfg.Environment == "" {
		cfg.Environment = "production"
	}

	return &cfg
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
