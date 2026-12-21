package config

import (
	"encoding/json"
	"fmt"
	"os"

	"github-runner-manager/internal/types"
)

// Load loads configuration from file or returns default
func Load(filename string) (types.Config, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		return getDefaultConfig(), nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return types.Config{}, fmt.Errorf("reading config: %w", err)
	}

	var config types.Config
	if err := json.Unmarshal(data, &config); err != nil {
		return types.Config{}, fmt.Errorf("parsing config: %w", err)
	}

	return config, nil
}

// Save saves configuration to file
func Save(filename string, config types.Config) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	return os.WriteFile(filename, data, 0644)
}

const (
	maxFleetSize = 18
	maxPoolSize  = 4
)

// ValidateBudget rejects pools that could exceed the shared host capacity.
func ValidateBudget(cfg types.Config) error {
	if len(cfg.Repositories) == 0 {
		return fmt.Errorf("empty runner fleet")
	}
	total := 0
	for _, repo := range cfg.Repositories {
		count := len(repo.Runners)
		if count == 0 {
			return fmt.Errorf("%s needs at least one runner", repo.Name)
		}
		if count > maxPoolSize {
			return fmt.Errorf("%s requests %d runners, pool limit is %d", repo.Name, count, maxPoolSize)
		}
		total += count
	}
	if total > maxFleetSize {
		return fmt.Errorf("requested %d runners, host limit is %d", total, maxFleetSize)
	}
	return nil
}
