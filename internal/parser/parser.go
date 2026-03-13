package parser

// ScssBlock represents a node in the SCSS file
type ScssBlock struct {
	RawSelector    string // "&__gold"
	ResolvedID     string // "tier__gold" (for lookup)
	Content        string // "color: gold;"
	Children       []*ScssBlock
	IsAtRule       bool // true for @media, @keyframes
	ShouldPreserve bool // true for :global, @import
}

// Parser represents the SCSS parser
type Parser struct {
	// Add parser fields here
}

// Parse parses the SCSS file and returns a tree of ScssBlocks
func (p *Parser) Parse(content string) ([]*ScssBlock, error) {
	return nil, nil
}
