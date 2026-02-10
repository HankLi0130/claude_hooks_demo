package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// PreToolUse hook that blocks Claude from reading, editing, or writing sensitive files.
// Exit code 2 = block the tool call; exit code 0 = allow it.

// Patterns to protect: secrets, lock files, and git internals
var protectedPatterns = []string{".env", "package-lock.json", ".git/"}

type ToolInput struct {
	ToolInput struct {
		FilePath string `json:"file_path"`
	} `json:"tool_input"`
}

func main() {
	// Read the JSON tool input from stdin
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		os.Exit(0) // Allow on read error
	}

	// Extract the file_path from the tool input
	var input ToolInput
	if err := json.Unmarshal(data, &input); err != nil {
		os.Exit(0) // Allow on parse error
	}

	filePath := input.ToolInput.FilePath
	if filePath == "" {
		os.Exit(0)
	}

	// Check if the target file matches any protected pattern
	for _, pattern := range protectedPatterns {
		if strings.Contains(filePath, pattern) {
			fmt.Fprintf(os.Stderr, "Blocked: %s matches protected pattern '%s'\n", filePath, pattern)
			os.Exit(2) // Block the tool call
		}
	}

	os.Exit(0) // Allow the tool call
}
