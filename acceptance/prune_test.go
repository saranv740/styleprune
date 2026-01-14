package prune_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/saranv740/internal/resolver"
	"github.com/saranv740/internal/scanner"
)

// normalizeWS collapses white spaces while preserving line breaks
func normalizeWS(input string) string {
	var result []string
	lines := strings.Split(input, "\n")
	regex := regexp.MustCompile(`[ \t]+`)

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		trimmed = regex.ReplaceAllString(trimmed, " ")

		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	return strings.Join(result, "\n")
}

func TestPrune(t *testing.T) {
	testCases, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatalf("testdata reading failed with error: %v\n", err)
	}

	for _, tc := range testCases {
		if !tc.IsDir() {
			continue
		}

		t.Run(tc.Name(), func(t *testing.T) {
			dir := filepath.Join("testdata", tc.Name())

			var target, expected []byte
			var usedClasses map[string]bool
			var err error

			if hasFileAtRoot(dir, "used.txt") {
				// read the target data for each directory
				target, err = os.ReadFile(filepath.Join(dir, "input.scss"))
				assert.NoError(t, err)

				expected, err = os.ReadFile(filepath.Join(dir, "expected.scss"))
				assert.NoError(t, err)

				usedRaw, err := os.ReadFile(filepath.Join(dir, "used.txt"))
				assert.NoError(t, err)

				// construct used classes map
				usedClasses = make(map[string]bool)
				for line := range strings.SplitSeq(string(usedRaw), "\n") {
					trimmed := strings.TrimPrefix(strings.TrimSpace(line), ".")
					usedClasses[trimmed] = true
				}
			}

			if hasFileAtRoot(dir, "config.json") {
				confRaw, err := os.ReadFile(filepath.Join(dir, "config.json"))
				assert.NoError(t, err)

				config := loadConfig(confRaw)

				targetPath := filepath.Join(dir, config["input"])
				target, err = os.ReadFile(targetPath)
				assert.NoError(t, err)

				expected, err = os.ReadFile(filepath.Join(dir, config["expected"]))
				assert.NoError(t, err)

				// construct used classes map
				sc := scanner.New(dir)
				sc.BuildGraph()
				usedClasses = sc.GetUsedClasses(targetPath, false)
				t.Log(usedClasses)
			}

			// save output in temporary directory
			tmpPath := filepath.Join(t.TempDir(), "output.scss")
			os.WriteFile(tmpPath, target, 0644)

			// prune the temporary file
			err = resolver.PruneFile(tmpPath, usedClasses)
			if err != nil {
				t.Fatalf("Prune failed with error: %v\n", err)
			}

			// read the pruned file
			prunedContent, err := os.ReadFile(tmpPath)
			if err != nil {
				t.Fatalf("Error in reading pruned file: %v\n", err)
			}

			got := normalizeWS(string(prunedContent))
			want := normalizeWS(string(expected))

			if got != want {
				assert.Equal(t, want, got, "Mismatch in test case: %s", tc.Name())
			}
		})
	}
}

func hasFileAtRoot(dirName, fileName string) bool {
	entries, err := os.ReadDir(dirName)
	if err != nil {
		return false
	}

	for _, entry := range entries {
		if entry.Name() == fileName {
			return true
		}
	}

	return false
}

func loadConfig(conf []byte) map[string]string {
	config := make(map[string]string)
	_ = json.Unmarshal(conf, &config)
	return config
}
