package archlint_test

import (
	"os"
	"path/filepath"
	"testing"

	_ "github.com/TheFellow/arch-lint/plugin"
	"github.com/golangci/plugin-module-register/register"
)

func TestModulePluginRegistration(t *testing.T) {
	newPlugin, err := register.GetPlugin("archlint")
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "rules.yaml")
	writeRules := func(pattern string) {
		t.Helper()
		data := "specs: [{name: boundary, packages: {include: [app]}, rules: {forbid: [" + pattern + "]}}]"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	writeRules("foo")
	plugin, err := newPlugin(map[string]any{"config": path})
	if err != nil {
		t.Fatal(err)
	}
	if got := plugin.GetLoadMode(); got != register.LoadModeTypesInfo {
		t.Fatalf("load mode = %q, want %q", got, register.LoadModeTypesInfo)
	}
	analyzers, err := plugin.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(analyzers) != 2 || analyzers[0].Name != "archlint" {
		t.Fatalf("expected the archlint analyzer, got %v", analyzers)
	}
	writeRules("bar")
	updated, err := plugin.BuildAnalyzers()
	if err != nil {
		t.Fatal(err)
	}
	if len(updated) != 2 || updated[1].Name == analyzers[1].Name {
		t.Fatal("changing the rules should change the analyzer cache key")
	}
}
