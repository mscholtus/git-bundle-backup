package main

import (
	"fmt"
	"os"

	"git-bundle-backup/sources"

	"gopkg.in/yaml.v3"
)

// Config defines the structure of the main configuration file (e.g., config.yml).
type Config struct {
	OutputDir string         `yaml:"output_dir"` // Directory where backups will be stored.
	Workers   int            `yaml:"workers"`    // Number of concurrent backup jobs.
	Sources   []SourceConfig `yaml:"sources"`    // List of repository sources to back up from.
}

// SourceConfig defines the configuration for a single source of repositories,
// such as GitHub, GitLab, or a plain list of Git URLs.
type SourceConfig struct {
	Type string `yaml:"type"` // The type of the source (e.g., "github", "git").
	// GitHub-specific fields
	Token        string `yaml:"token"`         // GitHub Personal Access Token.
	IncludeForks bool   `yaml:"include_forks"` // Whether to include forked repositories.
	// Plain Git-specific fields
	Repositories []sources.PlainGitRepoConfig `yaml:"repositories"` // List of individual git repositories.
	// Fields for other future sources (e.g., GitLab) can be added here.
	URL          string `yaml:"url,omitempty"`
	Username     string `yaml:"username,omitempty"`
	AppPassword  string `yaml:"app_password,omitempty"`
	Organization string `yaml:"organization,omitempty"`
}

// LoadConfig reads a YAML configuration file from the given path,
// expands environment variables in the format ${VAR_NAME}, and unmarshals it into a Config struct.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}

	// Expand environment variables of the form ${VAR} or $VAR before parsing YAML.
	expandedData := []byte(os.ExpandEnv(string(data)))
	var cfg Config
	if err := yaml.Unmarshal(expandedData, &cfg); err != nil {
		return nil, fmt.Errorf("error parsing config YAML: %w", err)
	}

	return &cfg, nil
}
