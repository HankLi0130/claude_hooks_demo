# Claude Hooks Demo: Protect Sensitive Files

A demo project showing how to use [Claude Code Hooks](https://code.claude.com/docs/en/hooks-guide#block-edits-to-protected-files) to block Claude from reading or searching sensitive files.

## How It Works

A `PreToolUse` hook intercepts `Read` and `Grep` tool calls before they execute. If the target file path matches a protected pattern, the hook exits with code `2` to block the action.

Protected patterns:
- `.env` — secrets and environment variables
- `package-lock.json` — lock files
- `.git/` — git internals

## Project Structure

```
.claude/
  settings.local.json   # Hook configuration
  hooks/
    protect-files.sh    # Bash implementation
    protect-files.go    # Go implementation (compiled to protect-files)
.env                    # Example sensitive file
```

## Configuration

The hook is registered in `.claude/settings.local.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Read|Grep",
        "hooks": [
          {
            "type": "command",
            "command": "\"$CLAUDE_PROJECT_DIR\"/.claude/hooks/protect-files"
          }
        ]
      }
    ]
  }
}
```

## Implementations

Both a **Bash** (`protect-files.sh`) and **Go** (`protect-files.go`) implementation are provided. The compiled Go binary is used by default. They share the same logic:

1. Read JSON tool input from stdin
2. Extract `file_path` from `tool_input`
3. Check against protected patterns
4. Exit `2` to block, exit `0` to allow
