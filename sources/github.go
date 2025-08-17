package sources

import (
	"context"
	"fmt"
	"log"
	"net/url"

	"github.com/google/go-github/v74/github"
	"golang.org/x/oauth2"
)

type GitHubSource struct {
	client       *github.Client // The GitHub API client.
	token        string         // The PAT used for authentication.
	includeForks bool           // A flag to determine whether to back up forked repositories.
}

// NewGitHubSource creates and initializes a new GitHub source client.
// It requires a personal access token (PAT) for authentication.
func NewGitHubSource(ctx context.Context, token string, includeForks bool) (*GitHubSource, error) {
	// A token is required to access the GitHub API.
	if token == "" {
		return nil, fmt.Errorf("github token cannot be empty")
	}
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token})
	tc := oauth2.NewClient(ctx, ts)
	return &GitHubSource{
		client:       github.NewClient(tc),
		token:        token,
		includeForks: includeForks,
	}, nil
}

// ListRepositories fetches all repositories accessible by the configured token.
// It handles API pagination and converts the GitHub-specific repository objects
// into the generic Repository struct.
func (s *GitHubSource) ListRepositories(ctx context.Context) ([]Repository, error) {
	opt := &github.RepositoryListOptions{
		ListOptions: github.ListOptions{PerPage: 100}, // Use max per page to reduce API calls.
	}

	var allRepos []*github.Repository
	for {
		repos, resp, err := s.client.Repositories.List(ctx, "", opt)
		if err != nil {
			return nil, err
		}
		allRepos = append(allRepos, repos...)
		if resp.NextPage == 0 {
			break
		}
		opt.Page = resp.NextPage
	}

	var genericRepos []Repository
	for _, repo := range allRepos {
		if repo.GetFork() && !s.includeForks {
			continue
		}

		cloneURL, err := url.Parse(repo.GetCloneURL())
		if err != nil {
			// This is unlikely to happen with API data, but log it if it does.
			log.Printf("⚠️ Could not parse clone URL for GitHub repo %s: %v", repo.GetFullName(), err)
			continue
		}
		// Embed the token in the clone URL for authentication.
		cloneURL.User = url.User(s.token)

		genericRepos = append(genericRepos, Repository{
			Owner:    repo.Owner.GetLogin(),
			Name:     repo.GetName(),
			CloneURL: cloneURL.String(),
			PushedAt: repo.GetPushedAt().Time,
			Provider: "github",
		})
	}
	return genericRepos, nil
}
