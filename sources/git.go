package sources

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"strings"
	"time"
)

type PlainGitRepoConfig struct {
	URL   string `yaml:"url"`
	Token string `yaml:"token"`
}

// PlainGitSource represents a source that is just a list of individual Git repository URLs.
type PlainGitSource struct {
	repos []PlainGitRepoConfig
}

// NewPlainGitSource creates a new source from a list of repository configurations.
// It returns an error if the list of repositories is empty.
func NewPlainGitSource(ctx context.Context, repos []PlainGitRepoConfig) (*PlainGitSource, error) {
	if len(repos) == 0 {
		return nil, fmt.Errorf("plain git source configured but no repositories listed")
	}
	return &PlainGitSource{repos: repos}, nil
}

// ListRepositories converts the configured list of git repositories into the generic Repository struct.
func (s *PlainGitSource) ListRepositories(ctx context.Context) ([]Repository, error) {
	var genericRepos []Repository
	for _, repoCfg := range s.repos {
		cloneURL, err := url.Parse(repoCfg.URL)
		if err != nil {
			log.Printf("⚠️ Skipping invalid repository URL from config: %s (%v)", repoCfg.URL, err)
			continue
		}

		if repoCfg.Token != "" {
			// For services like GitHub, "oauth2" is a common username for token-based auth.
			cloneURL.User = url.UserPassword("oauth2", repoCfg.Token) // Common practice
		}

		// Attempt to parse owner/name from the URL path (e.g., /owner/repo.git).
		// This is a best-effort approach and may not work for all URL formats.
		pathParts := strings.Split(strings.TrimSuffix(cloneURL.Path, ".git"), "/")
		var owner, name string
		if len(pathParts) >= 2 {
			name = pathParts[len(pathParts)-1]
			owner = pathParts[len(pathParts)-2]
		} else {
			// Fallback if the path doesn't have at least two parts.
			name = "unknown"
			owner = "unknown"
		}

		genericRepos = append(genericRepos, Repository{
			Owner:    owner,
			Name:     name,
			CloneURL: cloneURL.String(),
			PushedAt: time.Time{}, // Plain git URLs don't have API metadata for this
			Provider: "git",
		})
	}
	return genericRepos, nil
}
