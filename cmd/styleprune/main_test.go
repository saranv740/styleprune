package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestCLI(t *testing.T) {
	cmd := exec.Command("go", "run", "main.go", "test.scss")
	cmd.Dir = "."
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		t.Fatalf("Failed to run CLI: %v", err)
	}

	expected := "test.scss pruned"
	if !strings.Contains(out.String(), expected) {
		t.Errorf("Expected output to contain %q, but got %q", expected, out.String())
	}
}
