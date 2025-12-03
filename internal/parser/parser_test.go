package parser

import (
	"fmt"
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
	want := ".header {}\n"

	assert.Equal(t, want, got)
}

func TestParseSCSSProps(t *testing.T) {
	rawScss := `.header {
	color: red;
}`
	root, err := ParseSCSS(strings.NewReader(rawScss))
	assert.NoError(t, err)
	fmt.Println(root.String())

	if len(root.Children) != 1 {
		t.Fatalf("expected 1 top level rule, got: %d\n", len(root.Children))
	}

	want := ".header {\n\tcolor: red;\n}\n"
	got := root.String()
	assert.Equal(t, want, got, "want: %q, got: %q", want, got)

	header := root.Children[0]
	assert.Equal(t, RuleNode, header.Type)
	assert.Equal(t, ".header", header.Selector)
	assert.Equal(t, 1, len(header.Children), "expected header to have 1 child")

	prop := header.Children[0]
	assert.Equal(t, PropNode, prop.Type)
	assert.Contains(t, "\n\tcolor: red;", prop.Content)
}

func TestParseSCSSNested(t *testing.T) {
	rawScss := `.header {
	.used-class {
		color: red;
	}
	.unused-class {
		color: blue;
	}
}`

	root, err := ParseSCSS(strings.NewReader(rawScss))
	assert.NoError(t, err)

	if len(root.Children) != 1 {
		t.Fatalf("expected 1 top level rule, got: %d\n", len(root.Children))
	}

	got := root.String()
	want := ".header {\n.used-class {\n\t\tcolor: red;\n}\n.unused-class {\n\t\tcolor: blue;\n}\n}\n"
	assert.Equal(t, want, got, "want: %q, got: %q", want, got)

	header := root.Children[0]
	if len(header.Children) != 2 {
		t.Fatalf("expected 2 top level rule, got: %d\n", len(header.Children))
	}

	assert.Equal(t, RuleNode, header.Type)
}
