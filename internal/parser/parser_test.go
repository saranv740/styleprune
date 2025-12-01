package parser

import (
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
)

func TestParseSCSS(t *testing.T) {
	rawScss := `.header {}`
	root, err := ParseSCSS(strings.NewReader(rawScss))

	assert.NoError(t, err)
	if len(root.Children) != 1 {
		t.Fatalf("expected 1 top level rule, got: %d\n", len(root.Children))
	}

	header := root.Children[0]

	assert.Equal(t, RuleNode, header.Type)
	assert.Equal(t, ".header", strings.TrimSpace(header.Selector))
	assert.Equal(t, 0, len(header.Children))

	got := root.String()
	want := ".header {\n}\n"

	assert.Equal(t, want, got)
}
