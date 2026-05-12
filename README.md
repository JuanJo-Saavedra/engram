# Engram Workspace Edition

> Persistent memory for VS Code Copilot agents — local-only, zero infrastructure.

A lightweight fork of [Engram](https://github.com/Gentleman-Programming/engram) stripped of cloud, TUI, sync, and HTTP server. One binary, one SQLite file, one project.

```
VS Code Copilot
    ↓ MCP stdio
engram-workspace (single Go binary)
    ↓
SQLite + FTS5 (.engram/engram.db)
```

## Quick Start

### 1. Download the Binary

Go to [Releases](../../releases) and download the binary for your platform:

| Platform | File |
|----------|------|
| Linux (x64) | `engram-workspace_*_linux_amd64.tar.gz` |
| Linux (ARM) | `engram-workspace_*_linux_arm64.tar.gz` |
| macOS (Intel) | `engram-workspace_*_darwin_amd64.tar.gz` |
| macOS (Apple Silicon) | `engram-workspace_*_darwin_arm64.tar.gz` |
| Windows (x64) | `engram-workspace_*_windows_amd64.zip` |

Extract and place it in your agent project's `tools/` directory:

```bash
mkdir -p tools
# After extracting:
mv engram-workspace tools/
chmod +x tools/engram-workspace
```

### 2. Configure VS Code

Create `.vscode/mcp.json` in your project:

```json
{
  "servers": {
    "engram": {
      "command": "${workspaceFolder}/tools/engram-workspace",
      "args": ["mcp"]
    }
  }
}
```

### 3. Open VS Code

```bash
code .
```

Copilot Chat will automatically connect to Engram. Test it by asking:

> *"What do you remember about this project?"*

## What You Get

**15 MCP tools** for persistent agent memory:

| Category | Tools |
|----------|-------|
| Search | `mem_search`, `mem_get_observation`, `mem_context` |
| Save | `mem_save`, `mem_save_prompt`, `mem_session_summary` |
| Manage | `mem_update`, `mem_compare`, `mem_judge` |
| Session | `mem_session_start`, `mem_session_end` |
| Utility | `mem_suggest_topic_key`, `mem_doctor`, `mem_current_project` |
| Admin | `mem_list`, `mem_get` |

All data lives in `.engram/engram.db` in your project root. No cloud, no sync, no external services.

## Commands

| Command | Description |
|---------|-------------|
| `engram-workspace mcp [--tools=PROFILE]` | Start MCP server (stdio) |
| `engram-workspace doctor` | Run diagnostics |
| `engram-workspace setup` | Generate `.vscode/mcp.json` |
| `engram-workspace version` | Show version |

## Full Setup Guide

Detailed instructions, troubleshooting, and Memory Protocol → [docs/WORKSPACE-SETUP.md](docs/WORKSPACE-SETUP.md)

## Build from Source

```bash
git clone https://github.com/YOUR-USERNAME/engram.git
cd engram
git checkout workspace-edition
go build -o tools/engram-workspace ./cmd/engram
```

## What Was Removed

Compared to the main Engram repo, this edition strips:

- ❌ Cloud sync and replication
- ❌ Terminal UI (TUI)
- ❌ HTTP server
- ❌ Obsidian export
- ❌ LLM integration
- ❌ Plugin system
- ❌ Docker compose files

What remains: the core MCP server, SQLite store with FTS5, project detection, and diagnostics.

## License

MIT
