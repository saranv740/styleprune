package scanner

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func newMockScanner(dir string) (*Scanner, error) {
	tmpPath := filepath.Join(dir, "jsconfig.json")
	content := `{
"compilerOptions":{
	"paths": {
		"@styles/*": ["./src/styles/*"]
	}
}
}`
	err := os.WriteFile(tmpPath, []byte(content), 0644)
	if err != nil {
		return nil, err
	}

	sc := New(dir)
	return sc, nil
}

func TestLoadAlias(t *testing.T) {
	dir := t.TempDir()

	sc, err := newMockScanner(dir)
	assert.NoError(t, err)

	aliases := sc.Aliases
	assert.True(t, len(aliases) > 0, "expected atleast one alias")

	styleAlias, isPresent := aliases["@styles"]
	assert.True(t, isPresent)

	expected := filepath.Join("src", "styles")
	assert.Equal(t, expected, styleAlias)
}

func TestResolvePath(t *testing.T) {
	dir := t.TempDir()
	sc, err := newMockScanner(dir)
	assert.NoError(t, err)

	output := sc.ResolvePath("", "@styles/main.scss")
	expected := filepath.Join(dir, "src/styles", "main.scss")
	assert.Equal(t, expected, output)

	relativeRoot := filepath.Join(sc.RootDir, "src/components/button")
	output = sc.ResolvePath(relativeRoot, "./button.scss")
	expected = filepath.Join(dir, "src/components/button", "button.scss")
	assert.Equal(t, expected, output)

	relativeRoot = filepath.Join(sc.RootDir, "src/components/button")
	output = sc.ResolvePath(relativeRoot, "../../styles/components/main.scss")
	expected = filepath.Join(dir, "src/styles/components", "main.scss")
	assert.Equal(t, expected, output)
}

func TestBuildGraph(t *testing.T) {
	tmp := t.TempDir()

	dirs := []string{
		filepath.Join(tmp, "components"),
		filepath.Join(tmp, "node_modules", "lib"),
		filepath.Join(tmp, "styles"),
	}

	for _, d := range dirs {
		os.MkdirAll(d, 0755)
	}

	// Create a TSX file with a relative import
	tsxPath := filepath.Join(tmp, "components", "Button.tsx")
	os.WriteFile(tsxPath, []byte(`
		import styles from "../styles/btn.scss";
		import "./local.module.css";
		const x = "node_modules/some/path.scss"; // Should NOT be picked up as an import
	`), 0644)

	// Create a file inside node_modules that looks like it should be scanned (it shouldn't)
	os.WriteFile(filepath.Join(tmp, "node_modules", "lib", "index.tsx"), []byte(`import "./style.scss"`), 0644)

	s := New(tmp)
	err := s.BuildGraph()
	if err != nil {
		t.Fatalf("BuildGraph failed: %v", err)
	}

	t.Run("Resolves relative paths correctly", func(t *testing.T) {
		expectedSCSS := filepath.Join(tmp, "styles", "btn.scss")
		parents := s.Graph[expectedSCSS]
		if len(parents) == 0 {
			t.Errorf("Expected %s to have parents in graph", expectedSCSS)
		}
		if parents[0] != tsxPath {
			t.Errorf("Expected parent to be %s, got %s", tsxPath, parents[0])
		}
	})

	t.Run("Ignores node_modules", func(t *testing.T) {
		// Check if any file inside node_modules ended up as a parent in the graph
		for _, parents := range s.Graph {
			for _, p := range parents {
				if strings.Contains(p, "node_modules") {
					t.Errorf("Found file from node_modules in graph: %s", p)
				}
			}
		}
	})

	t.Run("Handles multiple imports in one file", func(t *testing.T) {
		localCSS := filepath.Join(tmp, "components", "local.module.css")
		if _, ok := s.Graph[localCSS]; !ok {
			t.Errorf("Expected local.css to be tracked in graph")
		}
	})
}
