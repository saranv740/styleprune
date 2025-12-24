package parser

import (
	"io"
	"strings"

	"github.com/tdewolff/parse/v2"
	"github.com/tdewolff/parse/v2/css"
)

// ParseSCSS reads the SCSS source code and constructs Node AST
// It used accumulating buffer to distinguish selectors from properties
func ParseSCSS(reader io.Reader) (*Node, error) {
	l := css.NewLexer(parse.NewInput(reader))
	root := &Node{Type: RootNode}
	current := root

	var textBuf strings.Builder
	// For tracking interpolation block's braces. Eg btn-#{$dark-theme} {}
	var leftBraceCount int = 0

loop:
	for {
		tt, text := l.Next()

	switchcase:
		switch tt {
		case css.ErrorToken:
			// If the lexer encountered an error break the loop and return
			break loop
		case css.CommentToken:
			// Ignore comments
		case css.LeftBraceToken:
			// If LeftBraceToken is encountered
			selector := strings.TrimSpace(textBuf.String())

			// if the LeftBraceToken is preceded by # it's an interpolation block
			if len(selector) > 1 && selector[len(selector)-1] == '#' {
				leftBraceCount++
				textBuf.Write(text)
				break switchcase
			}

			if leftBraceCount > 0 {
				// if bracket is encountered while leftBraceCount > 0, it's nested bracket inside interpolation block
				leftBraceCount++
				textBuf.Write(text)
				break switchcase
			}

			// Else it's a selector. So, construct the node and continue to it's children
			textBuf.Reset()
			nodeType := RuleNode
			// if the selector starts with @ change the type to AtRuleNode
			if strings.HasPrefix(selector, "@") {
				nodeType = AtRuleNode
			}

			isVolatile := strings.Contains(selector, "#{")

			ruleNode := &Node{
				Type:       nodeType,
				Parent:     current,
				Selector:   selector,
				IsVolatile: isVolatile,
			}
			current.Children = append(current.Children, ruleNode)
			current = ruleNode
		case css.SemicolonToken:
			// Write the semicolon to the buffer, it should be preserved to make css property valid
			textBuf.Write(text)
			prop := textBuf.String()
			textBuf.Reset()

			propNode := &Node{
				Type:    PropNode,
				Parent:  current,
				Content: prop,
			}
			current.Children = append(current.Children, propNode)
		case css.RightBraceToken:
			// If RightBraceToken is encountered, while leftBraceCount > 0, it means
			// an interpolation block is currently being parsed. So, close the interpolation block
			if leftBraceCount > 0 {
				leftBraceCount--
				textBuf.Write(text)
				break switchcase
			}

			// Else the selector is finished move up in the tree
			textBuf.Reset()

			if current.Parent != nil {
				current = current.Parent
			}
		default:
			textBuf.Write(text)
		}
	}

	return root, nil
}
