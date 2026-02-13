package scanner

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Scanner defines the structure that holds the dependency graph between components and scss files
type Scanner struct {
	RootDir        string
	Aliases        map[string]string
	Graph          map[string][]string
	AllSourceFiles []string
}

// New creates a new scanner, loads the aliases and returns a pointer to the created Scanner
func New(rootDir string) *Scanner {
	sc := &Scanner{
		RootDir:        rootDir,
		Aliases:        make(map[string]string),
		Graph:          make(map[string][]string),
		AllSourceFiles: make([]string, 0),
	}

	sc.loadAliases()

	return sc
}

// loadAliases looks for jsconfig or tsconfig at project root for any configured aliases. eg: @styles
func (s *Scanner) loadAliases() {
	configPath := filepath.Join(s.RootDir, "jsconfig.json")
	if _, err := os.Stat(configPath); err != nil {
		configPath = filepath.Join(s.RootDir, "tsconfig.json")
	}

	data, err := os.ReadFile(configPath)
	// no config file, proceed with relative path
	if err != nil {
		return
	}

	var config struct {
		CompilerOptions struct {
			Paths map[string][]string `json:"paths"`
		} `json:"compilerOptions"`
	}

	// if file doesn't contain path then no alias has been configured
	if err := json.Unmarshal(data, &config); err != nil {
		return
	}

	for alias, targets := range config.CompilerOptions.Paths {
		if len(targets) > 0 {
			target := targets[0]
			// remove last * from @styles/*
			cleanedAlias := filepath.Clean(alias[:len(alias)-1])
			// remove last * from ./src/styles/*
			cleanedTarget := filepath.Clean(target[:len(target)-1])

			s.Aliases[cleanedAlias] = cleanedTarget
		}
	}
}

// resolvePath resolves the paths based on alias or relative imports. eg: @styles/main.scss vs ./main.scss
func (s *Scanner) ResolvePath(importerDir, importPath string) string {
	// handles @styles/button.scss
	for alias, target := range s.Aliases {
		// check the first n characters of importPath equals to any entry in alias map
		if len(importPath) > len(alias) && importPath[:len(alias)] == alias {
			remainingPath := importPath[len(alias):]

			// convert the @styles/button.scss to RootDir+target+button.scss
			importPath = filepath.Join(s.RootDir, target, remainingPath)
			return filepath.Clean(importPath)
		}
	}
	return filepath.Clean(filepath.Join(importerDir, importPath))
}

var importRegex = regexp.MustCompile(`['"]([^'"]+\.(?:scss|css|module\.scss))['"]`)

// BuildGraph traverses the project starting from the root and builds dependency graph
func (s *Scanner) BuildGraph() error {
	return filepath.WalkDir(s.RootDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "dist" || name == "build" || name == ".next" {
				return filepath.SkipDir
			}
		}

		ext := filepath.Ext(path)
		if ext != ".jsx" && ext != ".js" && ext != ".tsx" && ext != ".ts" {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		// Adding the file to all files list
		s.AllSourceFiles = append(s.AllSourceFiles, path)

		matches := importRegex.FindAllStringSubmatch(string(content), -1)
		if len(matches) == 0 {
			return nil
		}

		importerDir := filepath.Dir(path)

		for _, match := range matches {
			rawImportPath := match[1]
			resovedSCSSPath := s.ResolvePath(importerDir, rawImportPath)
			s.Graph[resovedSCSSPath] = append(s.Graph[resovedSCSSPath], path)
		}

		return nil
	})
}

func (s *Scanner) GetUsedClasses(target string, isGlobal bool) map[string]bool {
	usedClasses := make(map[string]bool)
	var filesToScan []string

	if isGlobal {
		filesToScan = s.AllSourceFiles
	} else {
		filesToScan = s.Graph[target]
	}

	for _, path := range filesToScan {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		s.extractGreedyClasses(string(content), usedClasses)
	}

	return usedClasses
}

func (s *Scanner) extractGreedyClasses(content string, usedClasses map[string]bool) {
	re := regexp.MustCompile(`['"]([^'"]*?)['"]`)
	matches := re.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		val := match[1]
		if val == "" {
			continue
		}
		// FILTER: Ignore strings that look like file imports
		// If it has a slash or ends in .scss/.css, it's an import, not a class
		if strings.Contains(val, "/") || strings.HasSuffix(val, ".scss") || strings.HasSuffix(val, ".css") {
			continue
		}

		for part := range strings.FieldsSeq(val) {
			usedClasses[part] = true
		}
	}
}
