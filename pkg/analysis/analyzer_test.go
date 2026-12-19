package analysis

import (
	"path/filepath"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()

	configCache = sync.Map{}
	configFlag = ""
	t.Cleanup(func() {
		configCache = sync.Map{}
		configFlag = ""
	})

	if err := Analyzer.Flags.Set("config",
		filepath.Join(testdata, "src", "example", ".arch-lint.yml")); err != nil {
		t.Fatalf("set config flag: %v", err)
	}

	analysistest.Run(t, testdata, Analyzer, "example/...")
}

func TestConfiguredAnalyzer(t *testing.T) {
	dir, cleanup, err := analysistest.WriteFiles(map[string]string{
		"example/go.mod": "module example\n\ngo 1.26.0\n",
		"example/domain/domain.go": `package domain
import _ "fmt" // want "forbidden import of"
`,
		"example/domain/domain_test.go": `package domain
import _ "errors"
`,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)

	rules := []byte(`specs:
  - name: domain dependencies
    packages:
      include: ["domain"]
    rules:
      forbid: ["fmt", "errors"]
`)
	analyzer, err := New(rules)
	if err != nil {
		t.Fatal(err)
	}

	analysistest.Run(t, filepath.Join(dir, "src", "example"), analyzer, "./domain")
}
