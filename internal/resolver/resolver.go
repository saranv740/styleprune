package resolver

// Config holds the runtime configuration
type Config struct {
	TargetFile      string
	Mode            string            // "module", "global", "auto"
	SourceDir       string            // "src" (to scan for usages)
	Aliases         map[string]string // "@styles" -> "./src/styles"
	GlobalStylePath string            // Path to global.scss
	OutputDir       string
}
