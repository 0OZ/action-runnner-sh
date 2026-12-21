package config

import (
	"fmt"
	"github-runner-manager/internal/types"
	"log"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

// RepoConfig defines the configuration for generating a repository
type RepoConfig struct {
	Owner       string
	Name        string
	AnchorName  string
	FirstRunner int
	RunnerCount int
}

// getDefaultConfig returns a dynamically generated configuration
func getDefaultConfig() types.Config {
	// Keep runner names tied to their repositories when another pool shrinks.
	repoConfigs := []RepoConfig{
		{
			Owner:       "0OZ",
			Name:        "monorepo-frontend",
			AnchorName:  "f-api-env",
			FirstRunner: 1,
			RunnerCount: 1,
		},
		{
			Owner:       "0OZ",
			Name:        "auftrag-select-backend",
			AnchorName:  "b-api-env",
			FirstRunner: 4,
			RunnerCount: 1,
		},
		{
			Owner:       "0OZ",
			Name:        "Toolbox",
			AnchorName:  "toolbox-api-env",
			FirstRunner: 7,
			RunnerCount: 1,
		},
		{
			Owner:       "0OZ",
			Name:        "auftrag-one",
			AnchorName:  "aai",
			FirstRunner: 8,
			RunnerCount: 4,
		},
		{
			Owner:       "0OZ",
			Name:        "onsand",
			AnchorName:  "onsand",
			FirstRunner: 23,
			RunnerCount: 4,
		},
		{
			Owner:       "evest-io",
			Name:        "notice-taxonomy",
			AnchorName:  "notice-taxonomy",
			FirstRunner: 48,
			RunnerCount: 1,
		},
		{
			Owner:       "0OZ",
			Name:        "auftrag-select-ext-tools",
			AnchorName:  "ext-tools-api-env",
			FirstRunner: 51,
			RunnerCount: 1,
		},
		{
			Owner:       "0OZ",
			Name:        "fnlt",
			AnchorName:  "fnlt",
			FirstRunner: 54,
			RunnerCount: 2,
		},
		{
			Owner:       "0OZ",
			Name:        "notchable",
			AnchorName:  "notchable",
			FirstRunner: 58,
			RunnerCount: 1,
		},
		{
			Owner:       "0OZ",
			Name:        "flatmo",
			AnchorName:  "flatmo",
			FirstRunner: 59,
			RunnerCount: 2,
		},
	}

	return generateConfig(repoConfigs)
}

// generateConfig creates a dynamic configuration based on repo configs
func generateConfig(repoConfigs []RepoConfig) types.Config {
	config := types.Config{
		Repositories: make([]types.Repository, len(repoConfigs)),
	}

	usedDirs := make(map[string]bool)

	for i, rc := range repoConfigs {
		repo := types.Repository{
			Owner:      rc.Owner,
			Name:       rc.Name,
			AnchorName: rc.AnchorName,
			Runners:    make([]types.Runner, rc.RunnerCount),
		}

		for j := 0; j < rc.RunnerCount; j++ {
			runnerID := rc.FirstRunner + j
			runner := types.Runner{
				ServiceName: fmt.Sprintf("service-%d", runnerID),
				RunnerName:  fmt.Sprintf("runner-%d", runnerID),
				WorkDir:     generateUniqueWorkDir(usedDirs),
			}
			repo.Runners[j] = runner
		}

		config.Repositories[i] = repo
	}

	return config
}

// generateUniqueWorkDir creates a unique work directory under /tmp
func generateUniqueWorkDir(usedDirs map[string]bool) string {
	for {
		var id, err = gonanoid.New()
		if err != nil {
			log.Fatalf("Failed to generate ID: %v", err)
		}
		dirName := fmt.Sprintf("/tmp/runner/%s", id)

		// Check if it's already used
		if !usedDirs[dirName] {
			usedDirs[dirName] = true
			return dirName
		}
	}
}
