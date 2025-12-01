package resolver

import (
	"os"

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

	// write back to the file
	return os.WriteFile(path, []byte(root.String()), 0644)
}

// pruneNode modifies the node's children
func pruneNode(root *parser.Node, usedClasses map[string]bool) {
	var keptChildren []*parser.Node

	for _, c := range root.Children {
		// If it's a rule check whether it is used.
		if c.Type == parser.RuleNode {
			if usedClasses[c.Selector] {
				keptChildren = append(keptChildren, c)
			}
		} else {
			keptChildren = append(keptChildren, c)
		}
	}

	root.Children = keptChildren
}
