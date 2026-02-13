## **Design Document: `sprune` (Style Prune)**
**Version:** 1.0 (MVP)
**Language:** Go (Golang)
**Status:** Draft
### **1. Executive Summary**

`sprune` is a CLI tool designed to statically analyze React/JS/TS codebases and prune unused CSS/SCSS classes. Unlike `purge-css` which operates on the final build artifact, `sprune` operates on the source code, preserving the SCSS structure (nesting, mixins, variables) while removing dead code. It handles CSS Modules, standard SCSS, and Global styles with support for dynamic usage patterns.
### **2. System Architecture**
The system follows a **Mapper-Scanner-Reducer** pattern.
#### **2.1 Core Modules**
1. **Config Loader:** Parses flags and `sprune.config.json`. Handles Path Aliasing resolution.
2. **SCSS Parser (The Mapper):** Reads SCSS files and builds a **Selector Tree**. It resolves nested selectors (e.g., `&__element`) to flat strings for comparison but keeps the tree structure for file reconstruction.
3. **Usage Scanner (The Seeker):** Analyzes JS/TSX files to find class usage. It supports three strategies:
    - **Module Strategy:** Looks for `styleObject.className`.
    - **String Strategy:** Looks for `"className"` literals.
    - **Heuristic Strategy:** Detects dynamic patterns like `` `prefix-${value}` ``.
4. **Pruning Engine:** Intersects the _Defined Selectors_ with _Used Selectors_ and reconstructs the SCSS file.
### **3. Logic & Algorithms**
#### **3.1 Mode Determination Logic**
Before scanning, `sprune` determines how a file is used based on **Constraint 12**:

| **File Type**  | **Imported By**             | **Detected Mode** | **Scan Strategy**                              |
| -------------- | --------------------------- | ----------------- | ---------------------------------------------- |
| `.module.scss` | `Component.tsx`             | **Module**        | Scan `Component.tsx` for `import alias` usage. |
| `.scss`        | `Component.tsx`             | **Scoped Global** | Scan `Component.tsx` for String Literals.      |
| `.scss`        | `global.scss`               | **Global**        | Scan `src` directory for String Literals.      |
| `.scss`        | (User Flag `--mode=global`) | **Global**        | Scan `src` directory for String Literals.      |
#### **3.2 The SCSS Parser (Handling Nesting & Interpolation)**
We do not compile SASS. We parse the structure.
- **Struct:** `Block { Selector, Body, Children[], Type }`
- **Algorithm:**
    - Traverse the file. Maintain a `ContextSelector` stack.
    - If `&` is found, replace with parent selector.
    - If `#{&}` (interpolation) is found, treat as a **Wildcard** (preserve the block to be safe, or mark as "Dynamic").
    - **Mixins/Extends:**
        - `@mixin` definitions are always preserved in MVP.
        - `@include` lines are preserved.
        - `@extend .class`: If `.class` is pruned, the `@extend` line is removed (or kept if `.class` is external). _MVP decision: Keep all @extends to prevent breakage._
### **3.3 The Usage Scanner (Handling JS Patterns)**
The scanner tokenizes JS files to extract a **Usage Report**:
```go
type UsageReport struct {
    ExactMatches   map[string]bool // "profileInfo", "btn"
    PrefixMatches  []string        // "tier__", "user-tab-"
    UnsafeDetected bool            // true if styles[unknownVar] found
}
```
**Extraction Rules:**
1. **Module Access:** `styles.profileInfo` -> Add `profileInfo` to `ExactMatches`.
2. **Bracket Literal:** `styles['profileInfo']` -> Add `profileInfo` to `ExactMatches`.
3. **Template Literal (Simple):** `` `user-tab-${tab}` `` -> Add `user-tab-` to `PrefixMatches`.
4. **Binary Expression (Simple):** `"tier__" + tier` -> Add `tier__` to `PrefixMatches`.
5. **Global String:** `"profileInfo"` -> Add `profileInfo` (Only in Global/Scoped Global mode).
6. **Unsafe Dynamic:** `styles[props.class]` -> Set `UnsafeDetected = true`.
### **4. Data Structures (Go)**
```go
// Config holds the runtime configuration
type Config struct {
    TargetFile      string
    Mode            string            // "module", "global", "auto"
    SourceDir       string            // "src" (to scan for usages)
    Aliases         map[string]string // "@styles" -> "./src/styles"
    GlobalStylePath string            // Path to global.scss
    OutputDir       string
}

// ScssBlock represents a node in the SCSS file
type ScssBlock struct {
    RawSelector   string       // "&__gold"
    ResolvedID    string       // "tier__gold" (for lookup)
    Content       string       // "color: gold;"
    Children      []*ScssBlock
    IsAtRule      bool         // true for @media, @keyframes
    ShouldPreserve bool        // true for :global, @import
}
```
### **5. Detailed Workflows**
#### **5.1 Path Alias Resolution (Constraint 8)**
1. Read `tsconfig.json` or `sprune.config.json` for `paths`.
2. When scanning `Button.tsx`:
    - Found: `import s from '@styles/button.module.scss'`
    - Resolve `@styles` -> `src/styles`.
    - Absolute path: `/abs/path/to/src/styles/button.module.scss`.
    - Compare with the `TargetFile` being pruned. If match, proceed.
#### **5.2 Handling Dynamic Usage (Constraint 2, 11)**
- **Prefix Matching:**
    - Scanner finds usage: `styles["tier__" + tier]`. Registers prefix `tier__`.
    - Pruner checks SCSS block `.tier__gold`.
    - Logic: Does `tier__gold` start with `tier__`? **Yes**. Keep block.
- **Unsafe Safety Net:**
    - Scanner finds `styles[props.custom]`.
    - Action: The Scanner returns `UnsafeDetected: true`.
    - Pruner Action: **Abort pruning** for this file. Output warning: _"Unsafe dynamic usage detected in Button.tsx. Use `// sprune-ignore` or refactor."_
### **6. Configuration File (`sprune.config.json`)**
```json
{
  "in": "src",
  "aliases": {
    "@components": "./src/components",
    "@styles": "./src/styles"
  },
  "globalStylePath": "./src/styles/global.scss",
  "ignorePatterns": ["node_modules", "**/*.test.tsx"],
  "safety": {
    "onUnsafeDynamic": "warn" // "warn", "skip", "error"
  }
}
```
### **7. Handling The Edge Cases (Constraint Check)**

| **Constraint**       | **Solution**                                                                                                                                            |
| -------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **1. Mix of files**  | File extension detection handles parsing strategy.                                                                                                      |
| **2. JS Styles**     | Hybrid Regex/Token scanning detects `.prop`, `['prop']`, and template literals.                                                                         |
| **3. Import Names**  | Scanner identifies the local variable name used for import (e.g., `accountStyles`) and tracks _that_ variable.                                          |
| **4. Large Global**  | Performance via Go. Global mode scans for string literals across `src` recursively.                                                                     |
| **5. @imports**      | `@import`, `@use`, `@forward` at the root level are **always preserved** in MVP to ensure dependencies don't break.                                     |
| **6. Shared Module** | If `TargetFile` is imported by A.tsx and B.tsx, usages from both are aggregated before pruning.                                                         |
| **9. Global File**   | Special flag `--mode=global`. Scans entire codebase for string literals.                                                                                |
| **11. :global**      | Any block wrapped in `:global { ... }` inside a module is **preserved** automatically.                                                                  |
| **13. SCSS Rules**   | Parser builds a tree. If a child (`&__gold`) is used, the parent (`.tier`) is implicitly kept. `span {}` inside `.button` is kept if `.button` is used. |
### **8. CLI Usage**
```bash
# Standard Module Pruning
sprune src/components/Button/Button.module.scss

# Explicit Output
sprune src/components/Button/Button.module.scss --out src/pruned/

# Global File Pruning (Scans whole src)
sprune src/styles/global.scss --mode=global

# Auto-detect mode based on imports (Constraint 12)
sprune src/styles/form.scss
# (Tool sees form.scss is imported by Login.tsx and Register.tsx, scans those files for strings)
```
### **9. Implementation Plan (MVP)**
1. **Setup:** Go project structure, CLI flags parsing (Cobra library).
2. **Parser:** Implement recursive descent parser for SCSS structure (braces balancing and selector extraction).
3. **Scanner:** Implement Regex-based scanner for JS/TSX files to extract exact strings and basic prefixes.
4. **Core Logic:** Implement the intersection logic (Used vs Defined).
5. **Output:** Reconstruct file from the filtered AST.
### **Future Enhancements**
- **AST Parsing for TSX:** Replace Regex with `esbuild` AST analysis for 100% accuracy on complex dynamic logic.
- **Deep SCSS Analysis:** Resolve `@import` to prune across files.
- **Sourcemaps:** Generate sourcemaps for the pruned file.
