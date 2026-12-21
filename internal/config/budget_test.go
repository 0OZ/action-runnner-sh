package config

import (
	"fmt"
	"strings"
	"testing"

	"github-runner-manager/internal/types"
)

func TestFleetBudget(t *testing.T) {
	for _, tc := range []struct {
		name      string
		sizes     []int
		wantError string
	}{
		{"one repository", []int{1}, ""},
		{"at capacity", []int{4, 4, 2, 2, 1, 1, 1, 1, 1, 1}, ""},
		{"too many across repositories", []int{4, 4, 4, 4, 3}, "18"},
		{"single pool exceeds share", []int{5}, "4"},
		{"empty pool", []int{0}, "at least one"},
		{"empty fleet", nil, "empty"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var cfg types.Config
			for i, size := range tc.sizes {
				cfg.Repositories = append(cfg.Repositories, types.Repository{Name: fmt.Sprintf("repo-%d", i), Runners: make([]types.Runner, size)})
			}
			err := ValidateBudget(cfg)
			if tc.wantError == "" && err != nil {
				t.Fatal(err)
			}
			if tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError)) {
				t.Fatalf("expected error containing %q, got %v", tc.wantError, err)
			}
		})
	}
}

func TestDefaultFleetKeepsRepositoryIdentities(t *testing.T) {
	expected := map[string][]int{
		"monorepo-frontend": {1}, "auftrag-select-backend": {4}, "Toolbox": {7},
		"auftrag-one": {8, 9, 10, 11}, "onsand": {23, 24, 25, 26},
		"notice-taxonomy": {48}, "auftrag-select-ext-tools": {51}, "fnlt": {54, 55},
		"notchable": {58}, "flatmo": {59, 60},
	}
	cfg := getDefaultConfig()
	if err := ValidateBudget(cfg); err != nil {
		t.Fatal(err)
	}
	for _, repo := range cfg.Repositories {
		ids := expected[repo.Name]
		if len(ids) != len(repo.Runners) {
			t.Fatalf("%s has %d slots, want %d", repo.Name, len(repo.Runners), len(ids))
		}
		for i, r := range repo.Runners {
			if r.ServiceName != fmt.Sprintf("service-%d", ids[i]) || r.RunnerName != fmt.Sprintf("runner-%d", ids[i]) {
				t.Errorf("%s slot %d changed identity", repo.Name, i)
			}
		}
		delete(expected, repo.Name)
	}
	if len(expected) != 0 {
		t.Errorf("missing repositories %v", expected)
	}
}
