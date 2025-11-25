## 1\. Core Architecture

The system operates in three distinct phases (Pipeline):

1.  **The Indexer (Graph Builder):** Maps file relationships (Imports, Partials).
2.  **The Extractor (Static Analysis):**
    - **JS/TS:** Extracts `className` strings, `styles.usage`, and dynamic patterns.
    - **SCSS:** Parses files into a Dependency Tree (AST) rather than flat text.
3.  **The Resolver (Tree Shaking):** Compares usage against definitions and prunes the SCSS AST.

### High-Level Data Flow

```mermaid
[File System] -> [Indexer] -> [Dependency Graph]
      |
      v
[Extractor] -> [JS Usage Evidence] + [SCSS Definition Tree]
      |
      v
[Resolver] -> [Mark & Sweep Logic] -> [Pruned SCSS AST] -> [Write File]
```

## 2\. Key Concepts & Definitions

To handle the complexity of SCSS, we define the following specific concepts:

- **Volatile Node:** Any SCSS rule containing interpolation that cannot be safely resolved (e.g., `.#{$variable}`). **Strategy:** Always Keep.
- **Scope Context:** A state object passed recursively during AST traversal to resolve `&` (Parent Selector) and `$var` (Local Variables).
- **Symbol Dependency:** An internal link where one CSS rule relies on another (e.g., `@extend .btn`, `@include mixin`). Usage of the child implies usage of the dependency.
- **Structural Ancestor:** A parent node (e.g., `.nav { ... }`) that is unused itself, but contains a used child (`.item`). **Strategy:** Keep the shell (selector and braces), prune the direct properties.
- **Loose Mode (Global):** For global SCSS files, if a class matches _any_ string found in the entire JS codebase, it is kept.
- **Strict Mode (Modules):** For `.module.scss`, a class is kept _only_ if explicitly imported and referenced by the specific JS file.

## 3\. Data Structures (Go)

These structures define the "Mental Model" for the implementation.

### 3.1 The Dependency Graph

```go
type FileID string // Absolute Path

type FileType int
const (
    TypeJS FileType = iota
    TypeModuleSCSS
    TypeGlobalSCSS
    TypePartialSCSS
)

type FileNode struct {
    ID      FileID
    Type    FileType
    Imports []FileID // Files this file depends on
}
```

### 3.2 The SCSS AST Node (The "Tree")

```go
type NodeType int
const (
    NodeRoot NodeType = iota
    NodeRule // .class, #id, element
    NodeProp // color: red;
    NodeAtRule // @media, @keyframes
)

type ScssNode struct {
    Type         NodeType
    RawSelector  string      // The text as it appears: "&__element"
    ResolvedSelector string  // The computed text: ".block__element"

    // State Flags
    IsVolatile   bool        // True if selector has #{...}
    IsUsed       bool        // True if matched in JS
    IsAncestor   bool        // True if a child is used (keep shell)

    // Graph Connections
    Dependencies []string    // Names of classes extended/included here

    // Tree
    Parent       *ScssNode
    Children     []*ScssNode
    Properties   []string    // Raw property lines
}
```

### 3.3 The Scope Context (For Traversal)

```go
type ScopeContext struct {
    ParentSelector string            // To resolve '&'
    LocalVars      map[string]string // To resolve '#{$var}'
    FileID         FileID            // Current File Context
}
```

## 4\. Algorithmic Logic

### 4.1 SCSS Resolution Logic

**Problem:** How to match `&__text` or `#{$type}-btn` against JS `className="alert-btn"`.

1.  **Parent Resolution (`&`):**
    - On entering a node, `CurrentSelector = Replace('&', Context.ParentSelector, Node.RawSelector)`.
    - Pass `CurrentSelector` down to children.
2.  **Variable Resolution (`$var`):**
    - Attempt to find `$var` in `Context.LocalVars`.
    - _Found:_ Substitute string.
    - _Not Found:_ Convert to Regex Wildcard (e.g., `#{$type}-btn` -\> `.*-btn`).
    - _Action:_ If it becomes a Regex, search **Global Usage List** for matches. If matches found, mark `IsUsed = true`.

### 4.2 The "Mark & Sweep" Pruning Strategy

**Phase 1: Mark (Bottom-Up)**

1.  Identify **Roots of Liveness**:
    - Classes found in JS (Exact Match).
    - Classes matching Regex patterns (Dynamic Match).
    - Volatile Nodes (Safety Fallback).
2.  **Propagate Dependencies:**
    - If Node A is `USED`, and A `@extends` B, mark B as `USED`.
3.  **Propagate Ancestry:**
    - If Node A is `USED`, mark `A.Parent` as `REQUIRED_ANCESTOR`.

**Phase 2: Sweep (Top-Down)**

1.  Traverse the AST.
2.  **Condition:**
    - `IsUsed == true`: Keep Node, Keep Properties, Visit Children.
    - `IsAncestor == true`: Keep Node (Shell), **Delete Properties**, Visit Children.
    - `IsUsed == false` && `IsAncestor == false`: **Delete Node**.

## 5\. Implementation Roadmap (TDD)

We will build this progressively.

### [ ] Stage 1: The Skeleton & Parser

- **Goal:** Parse a nested SCSS file into the `ScssNode` tree and reconstruct it back to string.
- **Test:** Input nested SCSS -\> Parse -\> `String()` -\> Output equals Input.
- **Focus:** Correctly handling `{`, `}`, and `;` accumulation.

### [ ] Stage 2: Basic Pruning (Exact Match)

- **Goal:** Remove unused classes in a flat file.
- **Test:**
  - SCSS: `.a { color: red } .b { color: blue }`
  - Mock JS Usage: `["a"]`
  - Output: `.a { color: red }`

### [ ] Stage 3: Nested Pruning (Ancestry)

- **Goal:** Handle `REQUIRED_ANCESTOR`.
- **Test:**
  - SCSS: `.nav { padding: 10px; .item { color: red; } }`
  - Mock JS Usage: `["item"]`
  - Output: `.nav { .item { color: red; } }` (Note: `padding` might be removed if we get granular, or kept if we decide `REQUIRED_ANCESTOR` keeps props for safety. _Decision: Keep props for MVP safety_).

### [ ] Stage 4: Context Resolution (& and Vars)

- **Goal:** Resolve `&` and interpolation.
- **Test:**
  - SCSS: `.card { &--active { ... } }`
  - Mock JS Usage: `["card--active"]`
  - Output: Block kept.

### [ ] Stage 5: The JS Extractor & Graph

- **Goal:** Parse actual `.tsx` files to generate usage lists.
- **Test:**
  - Input: `Component.tsx` with `styles.header` and `className="global-btn"`.
  - Output: `ModuleUsage: ["header"]`, `GlobalUsage: ["global-btn"]`.

## 6\. Constraints & Edge Case Handling

| Constraint                 | Strategy                                                                                                                      |
| :------------------------- | :---------------------------------------------------------------------------------------------------------------------------- |
| **Interpolation** `#{...}` | Treat as **Volatile** (Keep) OR Resolve to Regex if variable is known.                                                        |
| **Mixins / Extends**       | Tracked via **Symbol Dependency**. If caller is used, mixin is used.                                                          |
| **Dynamic JS Class**       | E.g., `` `tab-${current}` ``. Extracted as Regex `^tab-.*`. Matches safelist SCSS.                                            |
| **Indirect Props**         | `containerClass="..."`. Scanner extracts **all** string literals in JSX, not just `className`.                                |
| **15k LOC Global File**    | Parsed once into Tree. Pruning logic is O(N) where N is number of nodes. Go's parallel file processing handles the I/O speed. |
