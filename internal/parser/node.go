package parser

import "strings"

// NodeType defines the type of CSS structure the node represents
type NodeType int

const (
	RootNode   NodeType = iota
	RuleNode            // .class {...}
	PropNode            // color: red;
	AtRuleNode          // @media, @include
)

// Node defines a single block of SCSS in an AST format
type Node struct {
	Type       NodeType
	Selector   string  // the raw css selector (eg: ".header", "&__card")
	Content    string  // the css property (eg: "color: red;")
	IsVolatile bool    // indicates whether the Selector contains string interpolation (eg: #{$variable}__xl)
	ShouldKeep bool    // indicates whether the node should be kept on final output
	Parent     *Node   // reference to parent node
	Children   []*Node // nested rules, at-rules
}

// String returns Node in form of scss block
func (n *Node) String() string {
	var sb strings.Builder

	// If the node is root node render it's children
	if n.Type == RootNode {
		for _, c := range n.Children {
			sb.WriteString(c.String())
		}
		return sb.String()
	}

	// If node is prop node render it directly
	if n.Type == PropNode {
		sb.WriteString(n.Content + "\n")
	}

	// If node is rule node render it inside braces like Selector { Children }
	if n.Type == RuleNode || n.Type == AtRuleNode {
		// If node again contains a child rule, add line break manually.
		if len(n.Children) > 0 && n.Children[0].Type == RuleNode {
			sb.WriteString(n.Selector + " {\n")
		} else {
			sb.WriteString(n.Selector + " {")
		}

		for _, c := range n.Children {
			sb.WriteString(c.String())
		}

		sb.WriteString("}\n")
	}

	return sb.String()
}
