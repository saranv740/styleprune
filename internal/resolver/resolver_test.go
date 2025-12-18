package resolver

import (
	"testing"

	"github.com/alecthomas/assert/v2"
	"github.com/saranv740/internal/parser"
)

func TestBuildFullSelector(t *testing.T) {
	nav := &parser.Node{
		Type:     parser.RuleNode,
		Selector: ".nav",
	}

	li := &parser.Node{
		Type:     parser.RuleNode,
		Selector: "&--li",
		Parent:   nav,
	}

	item := &parser.Node{
		Type:     parser.RuleNode,
		Selector: "&--active",
		Parent:   li,
	}

	got := buildFullSelector(item)
	want := ".nav--li--active"

	assert.Equal(t, want, got)
}
