package config

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/TheFellow/arch-lint/internal/rulepattern"
	"github.com/bmatcuk/doublestar/v4"
	"github.com/goccy/go-yaml"
	"github.com/xeipuuv/gojsonschema"
)

//go:embed schema.yml
var schemaData []byte

type Config struct {
	IncludeTests bool   `yaml:"include_tests"`
	Specs        []Spec `yaml:"specs"`
}

type Spec struct {
	Name     string   `yaml:"name"`
	Packages Packages `yaml:"packages"`
	Rules    Rules    `yaml:"rules"`
}

type Rules struct {
	Forbid []string `yaml:"forbid"`
	Except []string `yaml:"except"`
	Exempt []string `yaml:"exempt"`
}

type Packages struct {
	Include []string `yaml:"include"`
	Exclude []string `yaml:"exclude"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}
	return Parse(data)
}

// Parse parses and validates YAML architecture rules.
func Parse(data []byte) (*Config, error) {
	if err := validateSchema(data); err != nil {
		return nil, fmt.Errorf("config schema validation failed: %w", err)
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	if len(cfg.Specs) == 0 {
		return nil, fmt.Errorf("config must contain at least one spec")
	}
	for _, r := range cfg.Specs {
		if len(r.Packages.Include) == 0 {
			return nil, fmt.Errorf("rule '%s' must specify 'packages'", r.Name)
		}
		if len(r.Rules.Forbid) == 0 {
			return nil, fmt.Errorf("rule '%s' must specify 'forbid' rules", r.Name)
		}
		for _, field := range []struct {
			name     string
			patterns []string
		}{
			{"packages.include", r.Packages.Include}, {"packages.exclude", r.Packages.Exclude},
		} {
			for _, pattern := range field.patterns {
				if !doublestar.ValidatePattern(pattern) {
					return nil, fmt.Errorf("spec %q %s pattern %q: invalid glob", r.Name, field.name, pattern)
				}
			}
		}
		for _, field := range []struct {
			name     string
			patterns []string
		}{
			{"forbid", r.Rules.Forbid}, {"except", r.Rules.Except}, {"exempt", r.Rules.Exempt},
		} {
			for _, pattern := range field.patterns {
				if _, err := rulepattern.Regex(pattern, field.name != "forbid"); err != nil {
					return nil, fmt.Errorf("spec %q rules.%s pattern %q: %w", r.Name, field.name, pattern, err)
				}
			}
		}
	}
	return &cfg, nil
}

func validateSchema(data []byte) error {
	schemaJSON, err := yaml.YAMLToJSON(schemaData)
	if err != nil {
		return err
	}
	docJSON, err := yaml.YAMLToJSON(data)
	if err != nil {
		return err
	}
	schemaLoader := gojsonschema.NewBytesLoader(schemaJSON)
	docLoader := gojsonschema.NewBytesLoader(docJSON)
	result, err := gojsonschema.Validate(schemaLoader, docLoader)
	if err != nil {
		return err
	}
	if !result.Valid() {
		var sb strings.Builder
		for i, e := range result.Errors() {
			if i > 0 {
				sb.WriteString("; ")
			}
			sb.WriteString(e.String())
		}
		return errors.New(sb.String())
	}
	return nil
}
