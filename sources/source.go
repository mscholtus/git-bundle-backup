package sources

import (
	"context"
	"time"
)

// Repository holds standardized information about a repository from any source.
// This struct is used to pass repository data between the source-specific logic
// and the generic backup worker.
type Repository struct {
	Owner    string    // The owner of the repository (e.g., a user or organization).
	Name     string    // The name of the repository.
	CloneURL string    // The URL to clone the repository from. This URL should include any necessary authentication.
	PushedAt time.Time // The timestamp of the last push event, used for versioning backups.
	Provider string    // The source provider (e.g., "github", "git"), used for organizing backup files.
}

// Source is the interface that every repository provider (e.g., GitHub, GitLab) must implement.
type Source interface {
	// ListRepositories fetches all repository details from the source.
	ListRepositories(ctx context.Context) ([]Repository, error)
}
