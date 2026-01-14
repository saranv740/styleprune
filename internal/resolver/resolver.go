package resolver

import (
	"os"
	"regexp"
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
	pruneNode(root, usedClasses, false)

	// write back to the file
	return os.WriteFile(path, []byte(root.String()), 0644)
}

// pruneNode modifies the node's children, also returns true is any of the node's children is used
func pruneNode(node *parser.Node, usedClasses map[string]bool, keepNode bool) bool {
	if keepNode {
		return true
	}

	// If node is property it is kept, e.g, padding: 20px
	if node.Type == parser.PropNode {
		return true
	}

	var keptChildren []*parser.Node
	anyChildUsed := false

	for _, ch := range node.Children {
		// If it's a rule check whether it is used, keep the children if the current node is an at-rule
		childIsKept := pruneNode(ch, usedClasses, isSafelistedAtRule(node.Selector))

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
	explicitlyUsed := isSelectorMatched(fullSelector, usedClasses)
	// the child is used so the class must be kept
	structurallyNeeded := anyChildUsed
	// the selector is dynamic or an at-rule
	hasSafeGuard := node.IsVolatile || isSafelistedAtRule(node.Selector)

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

func isSafelistedAtRule(selector string) bool {
	return strings.HasPrefix(selector, "@keyframes") ||
		strings.HasPrefix(selector, "@mixin") ||
		strings.HasPrefix(selector, "@font-face") ||
		strings.HasPrefix(selector, "@function")
}

func isSelectorMatched(selector string, usedClasses map[string]bool) bool {
	// Handle multiple selectors separated by comma (e.g., .btn, .link)
	parts := strings.SplitSeq(selector, ",")
	for part := range parts {
		if isSingleSelectorMatched(strings.TrimSpace(part), usedClasses) {
			return true
		}
	}
	return false
}

var classRegex = regexp.MustCompile(`\.([a-zA-Z0-9_-]+)`)

func isSingleSelectorMatched(selector string, usedClasses map[string]bool) bool {
	matches := classRegex.FindAllStringSubmatch(selector, -1)

	// SAFETY RULE: If there are no classes in the selector (e.g., "div", "h1", ">")
	// we keep it because our current scanner only tracks classes.
	if len(matches) == 0 {
		return true
	}

	// LOGICAL AND: All classes found in this specific selector MUST be in the map.
	// For ".container.active", both "container" and "active" must be used.
	for _, m := range matches {
		className := m[1]
		if !usedClasses[className] {
			return false
		}
	}

	return true
}
