package resolver

import (
	"fmt"
	"os"
	"strings"

	"github.com/saranv740/internal/parser"
)

// PruneFile is the entry point for the CLI.
// It reads the file, parses it, removes unused classes and overwrites the file
func PruneFile(path string, usedClasses map[string]bool) error {
	// read the file
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// parse the file
	root, err := parser.ParseSCSS(file)
	if err != nil {
		return err
	}

	// remove unused classes
	pruneNode(root, usedClasses)
	fmt.Println("root ", root)

	// write back to the file
	return os.WriteFile(path, []byte(root.String()), 0644)
}

// pruneNode modifies the node's children, also returns true is any of the node's children is used
func pruneNode(node *parser.Node, usedClasses map[string]bool) bool {
	// If node is property it is kept, e.g, padding: 20px
	if node.Type == parser.PropNode {
		return true
	}

	var keptChildren []*parser.Node
	anyChildUsed := false

	for _, ch := range node.Children {
		// If it's a rule check whether it is used.
		childIsKept := pruneNode(ch, usedClasses)

		if childIsKept {
			keptChildren = append(keptChildren, ch)

			// If child, is a rule node and used, the ancestor must be kept
			if ch.Type == parser.RuleNode || ch.Type == parser.AtRuleNode {
				anyChildUsed = true
			}
		}
	}

	// update the node's children
	node.Children = keptChildren

	// RootNode must always be kept
	if node.Type == parser.RootNode {
		return true
	}

	// build the selector if it contains '&'
	fullSelector := buildFullSelector(node)
	// the class itself is directly used
	explicitlyUsed := usedClasses[fullSelector]
	// the child is used so the class must be kept
	structurallyNeeded := anyChildUsed
	// the selector is dynamic
	hasSafeGuard := node.IsVolatile || checkIsSafelistedChild(node)

	/*
		The child/node is kept when:
		1. The class is explicitly used.
		2. The child of the class is used
		3. The class is interpolated dynamically (for safety)
	*/
	return explicitlyUsed || structurallyNeeded || hasSafeGuard
}

// buildFullSelector parses the selector that contains & by resolving the parent recursively.
// Eg .nav {&--item{}} resolves to .nav--item {}
func buildFullSelector(node *parser.Node) string {
	if node.Parent == nil || node.Parent.Type == parser.RootNode {
		return node.Selector
	}

	// if current node has '&' in it's selector replace it
	if strings.Contains(node.Selector, "&") {
		parentSelector := buildFullSelector(node.Parent)
		return strings.ReplaceAll(node.Selector, "&", parentSelector)
	}

	// else return a selector directly like .nav
	return node.Selector
}

// checkIsSafelistedChild checks whether the current node is child of safelisted rules
func checkIsSafelistedChild(node *parser.Node) bool {
	if node.Parent == nil || node.Parent.Type == parser.RootNode {
		return isSafelistedAtRule(node.Selector)
	}

	if isSafelistedAtRule(node.Selector) {
		return true
	}

	return checkIsSafelistedChild(node.Parent)
}

func isSafelistedAtRule(selector string) bool {
	return strings.HasPrefix(selector, "@keyframes") ||
		strings.HasPrefix(selector, "@mixin") ||
		strings.HasPrefix(selector, "@font-face") ||
		strings.HasPrefix(selector, "@function")
}
