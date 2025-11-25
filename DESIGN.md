This is the definitive **Design & Implementation Guide** for StylePrune.

It is structured specifically to guide you—someone new to parsing and CLIs—through the "Why," "What," and "How." You can use this document as your roadmap.

-----

# StylePrune: Design & Implementation Guide

**Version:** 2.0 (The Source of Truth)
**Strategy:** Acceptance-Test Driven Development (ATDD)

-----

## Part 1: Essential Complexity (The Why)

### The Core Problem

We want to remove unused CSS, but CSS in a modern web app is not just a list of strings; it is a **Dependency Graph**.

1.  **JS side is Dynamic:** We don't always know the exact class name (e.g., `` `user-${status}` ``).
2.  **SCSS side is Structural:** Removing a parent selector breaks its children. Removing a mixin breaks the files that include it.

### The Solution: The 3-Stage Pipeline

To solve this safely, we cannot just regex-replace files. We must build a compiler-like pipeline:

1.  **The Indexer (Map the Territory):**
      * *Why:* We need to know which JS file uses which SCSS file.
      * *Output:* A Graph of file relationships.
2.  **The Extractor (Gather Evidence):**
      * *Why:* We need to find every potential class name used in JS (Evidence) and convert SCSS text into a structured Tree (Definitions).
      * *Output:* Usage Lists (from JS) and ASTs (Abstract Syntax Trees from SCSS).
3.  **The Resolver (The Judge):**
      * *Why:* We compare Evidence against Definitions.
      * *Logic:* "If a child node is used, its parent must live." "If a node contains `#{...}`, it is volatile and must live."

-----

## Part 2: Implementation Strategy (The What)

Here is the strategy to handle the specific constraints we discussed.

### 1\. The Strategy for Files

  * **CSS Modules (`.module.scss`):** **Strict Mode.**
      * We map `import styles from './A'` directly to `A.module.scss`.
      * We only keep classes explicitly referenced (e.g., `styles.container`).
  * **Globals & Partials (`.scss`):** **Loose Mode.**
      * We collect *all* string literals found in *any* JS file into a **Global Safelist**.
      * If a class in a global file matches anything in the Safelist, we keep it.

### 2\. The Strategy for "Dynamic" CSS

  * **Interpolation (`.btn-#{theme}`):** **Volatile Safety.**
      * If our parser sees `#{...}` inside a selector, we mark that node as **VOLATILE**.
      * **Rule:** Volatile nodes are *never* deleted. (Better to keep unused CSS than break the build).
  * **Parent Reference (`&--active`):** **Context Resolution.**
      * We cannot check if `&--active` is used. We must resolve it to `.btn--active` first using the parent's context.

### 3\. The Strategy for "Dynamic" JS

  * **String Construction (`user-${id}`):** **Pattern Matching.**
      * We extract the static part: `user-`.
      * We convert it to a Regex: `^user-.*`.
      * Any SCSS class matching this regex is kept.

-----

## Part 3: Implementation Details (The How)

This section defines exactly how we code this in Go.

### 3.1 Folder Structure

We separate the "Brain" (Logic) from the "Face" (CLI).

```text
styleprune/
├── acceptance/          # High-level tests (The "Contract")
├── cmd/styleprune/      # The entry point (main.go)
├── pkg/
│   ├── parser/          # Turn Text -> Tree (SCSS & JS)
│   ├── analyzer/        # The Logic (Graph & Usage Finding)
│   └── compiler/        # The Surgeon (Pruning the Tree)
└── go.mod
```

### 3.2 Data Structures (The Mental Model)

**A. The SCSS Tree Node (`pkg/parser/node.go`)**
This is the most important struct. It represents one "block" of SCSS.

```go
type NodeType int
const (
    NodeRoot NodeType = iota
    NodeRule     // .class { ... }
    NodeProp     // color: red;
    NodeAtRule   // @media ...
)

type Node struct {
    Type     NodeType
    Selector string   // Raw: "&__item"
    Content  string   // Body: "color: red;"
    
    Children []*Node  // Nested rules
    Parent   *Node    // Pointer up (essential for "Structure Ancestors")
    
    // Analysis Flags (Populated later)
    IsVolatile  bool  // True if contains #{}
    ShouldKeep  bool  // The final decision
}
```

**B. The Scope Context (passed during traversal)**

```go
type Context struct {
    ResolvedParentName string // The calculated name (e.g., ".card")
}
```

### 3.3 The Algorithms

**Algorithm 1: The Accumulating Parser**
*Tools:* `tdewolff/parse/v2/css` (Lexer).
*Problem:* The lexer gives a stream of tokens. We need a Tree.
*Logic:*

1.  Create a buffer string.
2.  Loop through tokens.
3.  Append text to buffer.
4.  If Token == `{`:
      * Create `NodeRule`. Set `Selector = buffer`.
      * Push to Stack. Clear buffer.
5.  If Token == `;`:
      * Create `NodeProp`. Set `Content = buffer`.
      * Add to current Parent. Clear buffer.
6.  If Token == `}`:
      * Pop from Stack (Go up one level).

**Algorithm 2: The Mark-and-Sweep Pruner**
*Phase 1 (Mark):* Traverse the Tree recursively.

1.  Resolve Selector (e.g., `&` -\> `.parent`).
2.  Check if Selector exists in **UsageList**.
3.  If Match OR `IsVolatile`: Mark `ShouldKeep = true`.
4.  If Marked: Walk up to `Parent`, mark `Parent` as `ShouldKeep = true` (Structural preservation).

*Phase 2 (Sweep):*

1.  Walk the Tree.
2.  If `ShouldKeep == false`: Remove Node.
3.  If `ShouldKeep == true`: Write to output string.

-----

## Part 4: The Execution Plan (TDD)

We will build this layer by layer. **Do not jump ahead.**

### Stage 1: The Flat Pruner (Current Goal)

  * **Objective:** Parse a basic CSS file (no nesting) and remove unused classes.
  * **Acceptance Test:** `TestPrune_FlatFile` (Input: `.a {}, .b {}`. Used: `a`. Output: `.a {}`).
  * **Implementation Steps:**
    1.  Define `Node` struct.
    2.  Implement `ParseSCSS` (Text -\> Tree).
    3.  Implement `Prune` (Tree + List -\> Tree).
    4.  Implement `String` (Tree -\> Text).

### Stage 2: The Nested Pruner

  * **Objective:** Handle `.parent { .child {} }`.
  * **Logic:** If `.child` is used, `.parent` must stay.
  * **Acceptance Test:** `TestPrune_NestedFile`.

### Stage 3: The Context Resolver

  * **Objective:** Handle `&` parent references.
  * **Logic:** Implement the `Context` struct to pass resolved names down the tree.
  * **Acceptance Test:** `TestPrune_ParentRef`.

### Stage 4: The Safety Valve

  * **Objective:** Handle interpolation `#{}`.
  * **Logic:** Detect `#{` in parser, set `IsVolatile`, ensure Pruner never deletes `IsVolatile` nodes.

### Stage 5: Real JS Extraction

  * **Objective:** Connect to real `.tsx` files.
  * **Logic:** Use `esbuild` or Regex to scan `.tsx` and feed the **UsageList**.
