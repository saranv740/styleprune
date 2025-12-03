package prune_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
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
		t.Errorf("output expected to have %q, got: %q\n", needle, haystack)
	}
}

func assertStringNotContains(t testing.TB, haystack, needle string) {
	t.Helper()
	if strings.Contains(haystack, needle) {
		t.Errorf("output expected not to have %q, got: %q\n", needle, haystack)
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
	color: red;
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

	assert.Contains(t, output, ".used-class")
	assert.Contains(t, output, "color: blue;")
	assert.Contains(t, output, "margin: 10px;")
	assert.Contains(t, output, ".another-used")

	assert.NotContains(t, output, "color: red;")
	assert.NotContains(t, output, ".unused-class")
}

func TestPruningWithAncestor(t *testing.T) {
	files := map[string]string{
		"nested.scss": `
.parent {
	padding: 20px;

	.used-child {
		color: red;
		margin: auto;
	}

	.unused-child {
		color: blue;
	}
}

.unused-parent {
	font-size: 28px;

	.unused-child-two {
		font-family: 'roboto';
	}
}
		`,
	}

	tempDir := setUpTempDir(t, files)
	targetPath := filepath.Join(tempDir, "nested.scss")

	mockUsedClasses := map[string]bool{
		".used-child": true,
	}

	err := resolver.PruneFile(targetPath, mockUsedClasses)
	if err != nil {
		t.Fatalf("Prune failed with error: %v", err)
	}

	prunedContent, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("Error in reading pruned file: %v", err)
	}

	output := string(prunedContent)
	assertStringContains(t, output, ".parent")
	assertStringContains(t, output, ".used-child")
	assertStringNotContains(t, output, ".unused-parent")
	assertStringNotContains(t, output, ".unused-child")
	assertStringNotContains(t, output, ".unused-child-two")
}
