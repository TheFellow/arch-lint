package archlint

import (
	"crypto/sha256"
	"fmt"
	"os"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	archlint "github.com/TheFellow/arch-lint/pkg/analysis"
	"github.com/TheFellow/arch-lint/pkg/config"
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
	settings, err := register.DecodeSettings[struct {
		Config string `json:"config"`
	}](p.settings)
	if err != nil {
		return nil, err
	}
	path := settings.Config
	if path == "" {
		path, err = archlint.FindConfig(".")
		if err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg, err := config.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}

	// golangci-lint includes top-level analyzer names in its issue-cache key.
	// A separate analyzer carries the rules digest so diagnostics keep the name archlint.
	rulesVersion := &analysis.Analyzer{
		Name: fmt.Sprintf("archlint_rules_%x", sha256.Sum256(data)),
		Doc:  "identifies the architecture rules used for cached results",
		Run:  func(*analysis.Pass) (any, error) { return nil, nil },
	}
	return []*analysis.Analyzer{archlint.WithConfig(cfg), rulesVersion}, nil
}

func (p *Plugin) GetLoadMode() string {
	// The analyzer needs pass.Pkg to resolve the importing package path.
	return register.LoadModeTypesInfo
}
