package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	mode := flag.String("mode", "module", "pruning mode: module or global")
	out := flag.String("out", "", "output directory or file path")

	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		fmt.Println("Usage: sprune [options] <file or directory>...")
		flag.PrintDefaults()
		os.Exit(1)
	}

	for _, arg := range args {
		// For now, just print {fileName} pruned
		fmt.Printf("%s pruned\n", arg)
	}

	// Just to use the flags so they don't seem unused if I were to add more logic
	_ = mode
	_ = out
}
