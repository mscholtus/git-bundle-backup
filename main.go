package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"

	"git-bundle-backup/sources"
)

func main() {
	configPath := flag.String("config", "config.yml", "Path to the configuration file")
	flag.Parse()

	cfg, err := LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	var allRepos []sources.Repository
	ctx := context.Background()

	log.Println("🔍 Starting repository discovery from all sources...")

	for _, sourceCfg := range cfg.Sources {
		var currentSource sources.Source
		var err error

		log.Printf("-> Checking source type: %s", sourceCfg.Type)

		switch sourceCfg.Type {
		case "github":
			currentSource, err = sources.NewGitHubSource(ctx, sourceCfg.Token, sourceCfg.IncludeForks)
		case "git":
			currentSource, err = sources.NewPlainGitSource(ctx, sourceCfg.Repositories)
		default:
			log.Printf("⚠️ Unknown source type '%s', skipping.", sourceCfg.Type)
			continue
		}

		if err != nil {
			log.Printf("🚨 ERROR initializing source %s: %v", sourceCfg.Type, err)
			continue
		}

		repos, err := currentSource.ListRepositories(ctx)
		if err != nil {
			log.Printf("🚨 ERROR fetching repositories from %s: %v", sourceCfg.Type, err)
			continue
		}
		log.Printf("✅ Found %d repositories from %s", len(repos), sourceCfg.Type)
		allRepos = append(allRepos, repos...)
	}

	fmt.Println()
	log.Printf("Total repositories to back up: %d", len(allRepos))

	absOutputDir, err := filepath.Abs(cfg.OutputDir)
	if err != nil {
		log.Fatalf("🚨 ERROR resolving absolute path for output directory: %v", err)
	}
	if err := os.MkdirAll(absOutputDir, 0755); err != nil {
		log.Fatalf("🚨 ERROR creating output directory %s: %v", absOutputDir, err)
	}
	log.Printf("🗄️ Backups will be saved to: %s", absOutputDir)
	fmt.Println()

	var wg sync.WaitGroup
	repoChan := make(chan sources.Repository, len(allRepos))

	for i := 1; i <= cfg.Workers; i++ {
		wg.Add(1)
		go backupWorker(i, absOutputDir, &wg, repoChan)
	}

	for _, repo := range allRepos {
		repoChan <- repo
	}
	close(repoChan)

	wg.Wait()
	log.Println("✅ Backup process complete!")
}
