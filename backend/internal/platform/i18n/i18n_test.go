package i18n

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var codePatterns = []*regexp.Regexp{
	regexp.MustCompile(`fault\.(?:New|Wrap)\(fault\.\w+,\s*"([a-z_]+\.[a-z_.]+)"`),
	regexp.MustCompile(`WithField\([^,]+,\s*"([a-z_]+\.[a-z_.]+)"\)`),
	regexp.MustCompile(`i18n\.T\("([a-z_]+\.[a-z_.]+)"`),
	regexp.MustCompile(`(?:C|c)ode\w*\s*=\s*"([a-z_]+\.[a-z_.]+)"`),
}

func TestEveryReferencedCodeHasMessage(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, pattern := range codePatterns {
			for _, match := range pattern.FindAllStringSubmatch(string(source), -1) {
				if !Has(match[1]) {
					t.Errorf("%s: message code %q missing from messages.id.json", path, match[1])
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTemplateParameters(t *testing.T) {
	got := T("validation.out_of_range", map[string]any{"min": 1, "max": 5})
	if !strings.Contains(got, "1") || !strings.Contains(got, "5") || strings.Contains(got, "{") {
		t.Fatalf("unexpected message %q", got)
	}
	if T("does.not_exist", nil) != T("common.internal", nil) {
		t.Fatal("unknown code should fall back to the generic message")
	}
}
