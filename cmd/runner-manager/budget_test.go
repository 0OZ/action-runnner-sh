package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github-runner-manager/internal/types"
)

func TestOverBudgetAdditionDoesNotPersist(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg := types.Config{Repositories: []types.Repository{{Name: "existing", Runners: make([]types.Runner, 4)}}}
	if err := handleAddRepositories(&cfg, "org/large", 5, path); err == nil {
		t.Fatal("over-budget pool accepted")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("invalid configuration saved")
	}
}

func TestIdleCheck(t *testing.T) {
	for _, tc := range []struct {
		name      string
		status    int
		idle      bool
		wantError bool
	}{
		{"idle", 1, true, false},
		{"busy", 0, false, false},
		{"process lookup failed", 2, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "pgrep"), []byte(fmt.Sprintf("#!/bin/sh\nexit %d\n", tc.status)), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			idle, err := fleetIdle()
			if idle != tc.idle || (err != nil) != tc.wantError {
				t.Fatalf("idle=%v error=%v", idle, err)
			}
		})
	}
}
