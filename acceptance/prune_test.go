package prune_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/saranv740/internal/resolver"
)

func setUpTempDir(t *testing.T, files map[string]string) string {
	tempDir := t.TempDir()

	for name, content := range files {
		path := filepath.Join(tempDir, name)

		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("Failed to write to temp file %s: %v\n", name, err)
		}
	}

	return tempDir
}

func assertStringContains(t testing.TB, haystack, needle string) {
	t.Helper()
	if !strings.Contains(haystack, needle) {
		t.Errorf("output expected to have %s, but it not contains %s\n", needle, haystack)
	}
}

func assertStringNotContains(t testing.TB, haystack, needle string) {
	t.Helper()
	if strings.Contains(haystack, needle) {
		t.Errorf("output expected not to have %s, but it contains %s\n", needle, haystack)
	}
}

// Tests basic flat file pruning
func TestPruneBasic(t *testing.T) {
	files := map[string]string{
		"styles.scss": `
.used-class {
	color: blue;
}
.unused-class {
	color: blue;
}
.another-used {
	margin: 10px;
}
`,
	}

	mockUsedClasses := map[string]bool{
		".used-class":   true,
		".another-used": true,
	}

	tempDir := setUpTempDir(t, files)
	targetPath := filepath.Join(tempDir, "styles.scss")

	err := resolver.PruneFile(targetPath, mockUsedClasses)
	if err != nil {
		t.Fatalf("Prune failed with error: %v", err)
	}

	prunedContent, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("Failed to read pruned file: %v", err)
	}

	output := string(prunedContent)

	assertStringContains(t, output, ".used-class")
	assertStringContains(t, output, ".another-used")
	assertStringNotContains(t, output, ".unused-class")
}
