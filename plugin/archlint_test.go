package archlint_test

import (
	"testing"

	_ "github.com/TheFellow/arch-lint/plugin"
	"github.com/golangci/plugin-module-register/register"
)

func TestModulePluginRegistration(t *testing.T) {
	newPlugin, err := register.GetPlugin("archlint")
	if err != nil {
		t.Fatal(err)
	}
	plugin, err := newPlugin(nil)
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
	if len(analyzers) != 1 || analyzers[0].Name != "archlint" {
		t.Fatalf("expected the archlint analyzer, got %v", analyzers)
	}
}
