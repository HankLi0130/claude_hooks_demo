#!/bin/bash
# protect-files.sh

# PreToolUse hook that blocks Claude from reading, editing, or writing sensitive files.
# Exit code 2 = block the tool call; exit code 0 = allow it.

# Read the JSON tool input from stdin
INPUT=$(cat)

# Extract the file_path from the tool input
FILE_PATH=$(echo "$INPUT" | jq -r '.tool_input.file_path // empty')

# Patterns to protect: secrets, lock files, and git internals
PROTECTED_PATTERNS=(".env" "package-lock.json" ".git/")

# Check if the target file matches any protected pattern
for pattern in "${PROTECTED_PATTERNS[@]}"; do
  if [[ "$FILE_PATH" == *"$pattern"* ]]; then
    echo "Blocked: $FILE_PATH matches protected pattern '$pattern'" >&2
    exit 2  # Block the tool call
  fi
done

exit 0  # Allow the tool call