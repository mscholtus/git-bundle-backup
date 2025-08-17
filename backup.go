package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"git-bundle-backup/sources"
)

// backupWorker is a concurrent worker that processes repositories from a channel.
// It clones a repository, creates a git bundle, and cleans up temporary files.
func backupWorker(id int, outputDir string, wg *sync.WaitGroup, repos <-chan sources.Repository) {
	defer wg.Done()
	for repo := range repos {
		log.Printf("[Worker %d] Starting backup for: %s (%s/%s)", id, repo.Provider, repo.Owner, repo.Name)

		// 1. Determine the timestamp for the bundle file.
		// Use the repository's last push time if available, otherwise use the current time.
		timestamp := repo.PushedAt.UTC().Format("2006-01-02T15-04-05Z")
		if repo.PushedAt.IsZero() {
			timestamp = time.Now().UTC().Format("2006-01-02T15-04-05Z")
		}

		// 2. Define file paths and create the necessary output directory.
		bundleFileName := fmt.Sprintf("%s_%s.bundle", repo.Name, timestamp)
		ownerOutputDir := filepath.Join(outputDir, repo.Provider, repo.Owner)
		if err := os.MkdirAll(ownerOutputDir, 0755); err != nil {
			log.Printf("[Worker %d] 🚨 ERROR: Could not create subdirectory for %s: %v", id, repo.Name, err)
			continue
		}
		bundleFilePath := filepath.Join(ownerOutputDir, bundleFileName)

		// 3. Check if a bundle with the exact same timestamp already exists to avoid re-downloading.
		// This indicates the repository has not been updated since the last backup.
		if _, err := os.Stat(bundleFilePath); err == nil {
			log.Printf("[Worker %d] ✅ Skipping, backup is already up-to-date: %s", id, bundleFileName)
			continue
		}

		// 4. Create a temporary directory for the bare clone.
		// Using os.MkdirTemp is safer as it avoids potential path collisions.
		tempCloneDir, err := os.MkdirTemp(outputDir, fmt.Sprintf("%s-%s-%s-*.git", repo.Provider, repo.Owner, repo.Name))
		if err != nil {
			log.Printf("[Worker %d] 🚨 ERROR: Could not create temporary directory for %s: %v", id, repo.Name, err)
			continue
		}

		// 5. Clone the repository as a mirror to the temporary directory.
		cloneCmd := exec.Command("git", "clone", "--mirror", repo.CloneURL, tempCloneDir)
		if output, err := cloneCmd.CombinedOutput(); err != nil {
			log.Printf("[Worker %d] 🚨 ERROR cloning %s: %v\n%s", id, repo.Name, err, string(output))
			os.RemoveAll(tempCloneDir) // Clean up temp directory on clone failure.
			continue
		}

		// 6. Create the bundle file from the mirrored clone.
		bundleCmd := exec.Command("git", "bundle", "create", bundleFilePath, "--all")
		bundleCmd.Dir = tempCloneDir
		if output, err := bundleCmd.CombinedOutput(); err != nil {
			log.Printf("[Worker %d] 🚨 ERROR creating bundle for %s: %v\n%s", id, repo.Name, err, string(output))
			os.Remove(bundleFilePath) // Clean up partially created bundle file on error.
		} else {
			relativePath := filepath.Join(repo.Provider, repo.Owner, bundleFileName)
			log.Printf("[Worker %d] 🎉 Successfully created bundle: %s", id, relativePath)
		}

		// 7. Clean up the temporary clone directory.
		os.RemoveAll(tempCloneDir)
	}
}
