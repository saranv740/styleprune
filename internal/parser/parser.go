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

	for {
		tt, text := l.Next()

		// If the lexer encountered an error break the loop and return
		if tt == css.ErrorToken {
			break
		}

		// Ignore comments
		if tt == css.CommentToken {
			continue
		}

		// If LeftBraceToken is encountered, it's a selector. So, construct the node and continue to it's children
		if tt == css.LeftBraceToken {
			selector := strings.TrimSpace(textBuf.String())
			textBuf.Reset()

			ruleNode := &Node{
				Type:     RuleNode,
				Parent:   current,
				Selector: selector,
			}
			current.Children = append(current.Children, ruleNode)
			current = ruleNode
			continue
		}

		if tt == css.SemicolonToken {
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
			continue
		}

		// If RightBraceToken is encountered, the selector is finished move up in the tree
		if tt == css.RightBraceToken {
			textBuf.Reset()

			if current.Parent != nil {
				current = current.Parent
			}

			continue
		}

		textBuf.Write(text)
	}

	return root, nil
}
