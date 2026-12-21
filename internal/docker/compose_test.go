package docker

import (
	"strings"
	"testing"

	"github-runner-manager/internal/types"
)

func TestGenerateDockerComposeCapsEveryRunner(t *testing.T) {
	cfg := types.Config{Repositories: []types.Repository{{
		URL:        "https://github.com/acme/app",
		Token:      "tok",
		AnchorName: "app",
		Runners: []types.Runner{
			{ServiceName: "service-1", RunnerName: "runner-1", WorkDir: "/tmp/runner/a"},
			{ServiceName: "service-2", RunnerName: "runner-2", WorkDir: "/tmp/runner/b"},
		},
	}}}

	out, err := GenerateDockerCompose(cfg)
	if err != nil {
		t.Fatalf("GenerateDockerCompose: %v", err)
	}

	got := string(out)
	for _, want := range []string{"cpus: 4", `cpuset: "0-7,16-23"`, "mem_limit: 16g", "memswap_limit: 16g"} {
		if n := strings.Count(got, want); n != 2 {
			t.Errorf("%q appears %d times, want once per runner (2)", want, n)
		}
	}
}
