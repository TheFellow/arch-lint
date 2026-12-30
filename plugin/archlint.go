package archlint

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	archlint "github.com/TheFellow/arch-lint/pkg/analysis"
)

func init() {
	register.Plugin(archlint.Analyzer.Name, func(settings any) (register.LinterPlugin, error) {
		return New(settings), nil
	})
}

// New creates a new arch-lint plugin for golangci-lint module plugin system.
func New(settings any) *Plugin {
	return &Plugin{settings: settings}
}

type Plugin struct {
	settings any
}

func (p *Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{archlint.Analyzer}, nil
}

func (p *Plugin) GetLoadMode() string {
	// The analyzer needs pass.Pkg to resolve the importing package path.
	return register.LoadModeTypesInfo
}
