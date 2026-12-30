//go:build integration

package archlint_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestRulesCache(t *testing.T) {
	work := t.TempDir()
	repo, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}

	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	cli := filepath.Join(work, "arch-lint"+suffix)
	plugin := filepath.Join(work, "custom-gcl"+suffix)
	checkCommand(t, repo, 0, "", "go", "build", "-o", cli, ".")
	writeFile(t, work, ".custom-gcl.yml", `version: v2.16.0
plugins:
  - module: github.com/TheFellow/arch-lint
    import: github.com/TheFellow/arch-lint/plugin
    path: `+strconv.Quote(filepath.ToSlash(repo))+"\n")
	checkCommand(t, work, 0, "", "golangci-lint", "custom")

	const linterConfig = `version: "2"
linters:
  default: none
  enable: [archlint]
  settings:
    custom:
      archlint:
        type: module
`
	for _, tc := range []struct {
		name, rules, settings string
	}{
		{"discovered", ".arch-lint.yml", ""},
		{"explicit", ".arch-lint.yaml", "        settings:\n          config: .arch-lint.yaml\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := t.TempDir()
			t.Setenv("GOLANGCI_LINT_CACHE", t.TempDir())
			writeFile(t, project, "go.mod", "module example.com/fixture\n\ngo 1.23\n")
			writeFile(t, project, "storage/storage.go", "package storage\n")
			writeFile(t, project, "domain/domain.go", "package domain\nimport _ \"example.com/fixture/storage\"\n")
			writeFile(t, project, ".golangci.yml", linterConfig+tc.settings)

			// Change only the rules between runs. Both binaries and the cache stay in place.
			for _, forbidden := range []string{"allowed", "storage", "allowed"} {
				writeFile(t, project, tc.rules, fmt.Sprintf(`specs:
  - name: domain boundary
    packages:
      include: [domain]
    rules:
      forbid: [%s]
`, forbidden))
				if forbidden == "storage" {
					checkCommand(t, project, 1, `[domain boundary] package "domain" imports "storage"`, cli, "-config="+tc.rules)
					checkCommand(t, project, 1, `[domain boundary] forbidden import of "storage" (archlint)`, plugin, "run", "./...")
				} else {
					checkCommand(t, project, 0, "", cli, "-config="+tc.rules)
					checkCommand(t, project, 0, "", plugin, "run", "./...")
				}
			}
		})
	}
}

func writeFile(t *testing.T, dir, name, contents string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		t.Fatal(err)
	}
}

func checkCommand(t *testing.T, dir string, wantCode int, wantOutput, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		t.Fatalf("%s: %v", cmd, err)
	}
	if got := cmd.ProcessState.ExitCode(); got != wantCode || !strings.Contains(string(out), wantOutput) {
		t.Fatalf("%s: expected exit %d and output containing %q, got exit %d\n%s", cmd, wantCode, wantOutput, got, out)
	}
}
