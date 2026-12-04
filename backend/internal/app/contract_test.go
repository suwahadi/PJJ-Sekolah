package app

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

func TestRoutesMatchOpenAPIContract(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		t.Fatal(err)
	}
	var documented []string
	for path, operations := range spec.Paths {
		for method := range operations {
			if method == "parameters" {
				continue
			}
			documented = append(documented, strings.ToUpper(method)+" "+path)
		}
	}
	implemented := (&Container{}).Router().Patterns()
	slices.Sort(documented)
	slices.Sort(implemented)
	for _, route := range implemented {
		if !slices.Contains(documented, route) {
			t.Errorf("route %s is implemented but missing from docs/openapi.yaml", route)
		}
	}
	for _, route := range documented {
		if !slices.Contains(implemented, route) {
			t.Errorf("route %s is documented but not implemented", route)
		}
	}
}
