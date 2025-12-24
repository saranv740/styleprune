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
}

func TestParseSCSSProps(t *testing.T) {
	rawScss := `.header {
	color: red;
}`
	root, err := ParseSCSS(strings.NewReader(rawScss))
	assert.NoError(t, err)

	if len(root.Children) != 1 {
		t.Fatalf("expected 1 top level rule, got: %d\n", len(root.Children))
	}

	header := root.Children[0]
	assert.Equal(t, RuleNode, header.Type)
	assert.Equal(t, ".header", header.Selector)
	assert.Equal(t, 1, len(header.Children), "expected header to have 1 child")

	prop := header.Children[0]
	assert.Equal(t, PropNode, prop.Type)
	assert.Contains(t, prop.Content, "color: red;")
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

	header := root.Children[0]
	if len(header.Children) != 2 {
		t.Fatalf("expected 2 top level rule, got: %d\n", len(header.Children))
	}

	assert.Equal(t, RuleNode, header.Type)
}

func TestParseSCSSInterpolated(t *testing.T) {
	rawScss := `.used-class {
	color: red;
	}
	.btn-#{$theme} {
		background: transparent;
	}
	`

	root, err := ParseSCSS(strings.NewReader(rawScss))
	assert.NoError(t, err)

	if len(root.Children) != 2 {
		t.Fatalf("expected 2 top level rules got %d\n", len(root.Children))
	}

	dynamicNode := root.Children[1]

	assert.Equal(t, RuleNode, dynamicNode.Type)
	assert.Equal(t, true, dynamicNode.IsVolatile)
	assert.Contains(t, dynamicNode.Selector, ".btn-#{$theme}")

	assert.Equal(t, 1, len(dynamicNode.Children))

	dynamicNodeProp := dynamicNode.Children[0]

	assert.Equal(t, PropNode, dynamicNodeProp.Type)
	assert.Contains(t, dynamicNodeProp.Content, "background")
}

func TestParseSCSSAtRule(t *testing.T) {
	rawScss := `@media screen and (max-width: 600px) {
	.btn {
		color: red;
	}
}`
	root, err := ParseSCSS(strings.NewReader(rawScss))
	assert.NoError(t, err)

	if len(root.Children) != 1 {
		t.Fatalf("expected 1 top level rule, got %d\n", len(root.Children))
	}

	child := root.Children[0]
	assert.Equal(t, AtRuleNode, child.Type)
	assert.Equal(t, false, child.IsVolatile)
}
