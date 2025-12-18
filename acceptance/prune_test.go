package prune_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/saranv740/internal/resolver"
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

			// read the input data for each directory
			input, err := os.ReadFile(filepath.Join(dir, "input.scss"))
			assert.NoError(t, err)

			expected, err := os.ReadFile(filepath.Join(dir, "expected.scss"))
			assert.NoError(t, err)

			usedRaw, err := os.ReadFile(filepath.Join(dir, "used.txt"))
			assert.NoError(t, err)

			// construct used classes map
			usedClasses := make(map[string]bool)
			for _, line := range strings.Split(string(usedRaw), "\n") {
				trimmed := strings.TrimSpace(line)
				if trimmed != "" {
					usedClasses[trimmed] = true
				}
			}

			// save output in temporary directory
			tmpPath := filepath.Join(t.TempDir(), "output.scss")
			os.WriteFile(tmpPath, input, 0644)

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
