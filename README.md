# StylePrune: SCSS/CSS Dead Code Elimination Tool

**Version:** 1.0.0

**Language:** Go (Golang)

**Primary Goal:** Statically analyze a mixed codebase (TSX, SCSS Modules, Global SCSS, Partials) to remove unused CSS rules without breaking the build.

---

## Status Tracker

- [x] **Design:** Validated Architecture.
- [x] **Step 1:** `parser/node.go` (Structs) created.
- [x] **Step 2:** `parser/parser_test.go` (Failing test) created.
- [x] **Step 3:** `parser/parser.go` (Implementation) passed Stage 1.
- [ ] **Step 4:** Granular Tree Walking Implemented.
- [ ] **Step 5:** Regex/Interpolation Logic.
- [ ] **Step 6:** JS Extraction using esbuild.
- [ ] **Step 7:** CLI Entrypoint & File I/O.
