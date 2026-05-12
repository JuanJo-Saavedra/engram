# Engram Workspace Edition

> Persistent memory for VS Code Copilot agents — local-only, shared SQLite database, zero infrastructure.

## What Is It

Workspace Edition is a **stripped-down fork** of Engram designed for a single use case: giving VS Code Copilot agents (orchestrator + sub-agents) a shared, persistent memory system that lives entirely in the workspace.

No cloud. No TUI. No sync. No Obsidian. No LLM. Just SQLite + FTS5 + MCP.

```
VS Code Copilot
      │
      ▼  (MCP over stdio)
  engram mcp
      │
      ▼
  .engram/workspace.db
```

## Architecture

### Core Principle

**One database per workspace, shared by all agents.** The orchestrator and all sub-agents read and write to the same SQLite file. Memories are **shared**, not isolated — `agent_id` is not used. Any agent can see what any other agent remembered.

### Components

```
┌─────────────────────────────────────────────────────────┐
│                    VS Code Copilot                       │
│  (orchestrator + sub-agents: planner, reviewer, etc.)   │
└──────────────────────┬──────────────────────────────────┘
                       │ MCP protocol (stdio)
                       ▼
              ┌─────────────────┐
              │   engram mcp    │  ← single binary, 5 commands
              │   MCP server    │
              └────────┬────────┘
                       │
              ┌────────▼────────┐
              │  internal/mcp/  │  ← 19 tools exposed via MCP
              │  internal/store │  ← SQLite + FTS5 engine
              │  internal/proj  │  ← project detection
              │  internal/diag  │  ← diagnostics
              │  internal/setup │  ← .vscode/mcp.json generator
              └────────┬────────┘
                       │
              ┌────────▼────────┐
              │ .engram/        │
              │  workspace.db   │  ← workspace-local SQLite
              └─────────────────┘
```

### What Was Removed

| Component | Why |
|-----------|-----|
| `internal/cloud/` | Cloud sync infrastructure — not needed for local-only |
| `internal/tui/` | Bubbletea terminal UI — agents don't use terminals |
| `internal/sync/` | Local chunk-based sync — single DB, no sync needed |
| `internal/obsidian/` | Obsidian vault export — not relevant for VS Code |
| `internal/llm/` | LLM prompt runner — agents have their own LLMs |
| `internal/server/` | HTTP server — MCP over stdio replaces it |
| `internal/version/` | Cloud update checking — not needed |
| `plugin/` | Agent plugin scripts — VS Code uses mcp.json |
| `skills/` | OpenCode skills — not used by VS Code |
| `openspec/` | SDD spec tooling — not part of the binary |

### What Stayed

| Package | Role |
|---------|------|
| `internal/mcp/` | MCP server — the primary interface for agents |
| `internal/store/` | SQLite + FTS5 — the memory engine |
| `internal/project/` | Project name detection from git/cwd |
| `internal/diagnostic/` | Operational health checks |
| `internal/setup/` | VS Code MCP config generation |

### CLI Commands

Only 5 commands exist. The binary is an MCP server, nothing more.

| Command | Purpose |
|---------|---------|
| `mcp` | Start MCP server on stdio |
| `doctor` | Run diagnostics (includes `.vscode/mcp.json` check) |
| `setup` | Generate `.vscode/mcp.json` for VS Code |
| `version` | Print version |
| `help` | Show usage |

Any other command returns "unknown command" with exit code 1.

### Database Path

```
<workspace>/.engram/workspace.db
```

- **No fallback** to home directory (`~/.engram/`)
- **No override** via `ENGRAM_DATA_DIR`
- Created automatically on first use
- `.engram/` directory created if it doesn't exist

### MCP Tools

All 19 tools from Engram main are available, unchanged:

| Tool | Purpose |
|------|---------|
| `mem_save` | Save an observation to memory |
| `mem_search` | Search memory with FTS5 |
| `mem_context` | Get recent session context |
| `mem_session_start` | Start a new session |
| `mem_session_end` | End a session |
| `mem_session_summary` | Save end-of-session summary |
| `mem_get_observation` | Get a specific observation by ID |
| `mem_save_prompt` | Save a user prompt |
| `mem_timeline` | View session timeline |
| `mem_doctor` | Run diagnostics via MCP |
| `mem_suggest_topic_key` | Get stable topic key for upserts |
| `mem_update` | Update an observation |
| `mem_compare` | Compare two memories |
| `mem_judge` | Judge a memory conflict |
| `mem_capture_passive` | Auto-save learnings |
| `mem_current_project` | Detect current project |
| `mem_session_summary` | Comprehensive session summary |
| `mem_session_start` | Register session start |
| `mem_search` (extended) | Search with project filter |

### Schema

The database schema is **identical to Engram main**. No new columns, no `agent_id`. Sync tables exist in migrations but are dormant — no code reads or writes them.

Key tables:
- `observations` — the core memory entries
- `sessions` — agent sessions
- `user_prompts` — captured user prompts
- `memory_relations` — semantic relationships between observations
- `sync_mutations` — dormant, not used

## Setup

### 1. Build the Binary

```bash
git checkout workspace-edition
go build -o engram-workspace ./cmd/engram/
```

### 2. Generate VS Code Config

```bash
# From your workspace root
engram-workspace setup
```

This creates `.vscode/mcp.json`:

```json
{
  "servers": {
    "engram": {
      "command": "engram-workspace",
      "args": ["mcp"],
      "env": {}
    }
  }
}
```

### 3. Restart VS Code

Copilot will detect the MCP server automatically. No further configuration needed.

## Usage from an Agent

Agents interact with Engram exclusively through MCP tools. Here's how a typical agent session looks:

### Session Start

```
Agent calls: mem_session_start
  id: "session-abc123"
  directory: "/path/to/workspace"
  project: "my-project"
```

### Saving a Decision

```
Agent calls: mem_save
  title: "Fixed auth middleware redirect loop"
  type: "bugfix"
  content: "**What**: Changed redirect logic...\n**Why**: Users were getting...\n**Where**: src/auth/middleware.ts"
```

### Searching Memory

```
Agent calls: mem_search
  query: "auth middleware redirect"
  project: "my-project"
```

### Before Ending Session

```
Agent calls: mem_session_summary
  content: "## Goal\nFixed auth redirect loop\n\n## Accomplished\n- ✅ Fixed middleware\n\n## Next Steps\n- Add tests"
```

```
Agent calls: mem_session_end
  id: "session-abc123"
  summary: "Fixed auth redirect loop"
```

## Agent Integration Guide

### For the Orchestrator

The orchestrator (e.g., your main Copilot agent) should:

1. **Start a session** at the beginning of each conversation via `mem_session_start`
2. **Save significant decisions** via `mem_save` — architectural choices, bug fixes, patterns established
3. **Capture user prompts** via `mem_save_prompt` — so future sessions know what was asked
4. **Search before acting** via `mem_search` — check if something was already done
5. **Summarize at the end** via `mem_session_summary` — comprehensive session record
6. **End the session** via `mem_session_end`

### For Sub-Agents

Sub-agents (planner, reviewer, etc.) use the same tools. Key rules:

- **Read first**: Call `mem_search` or `mem_context` before starting work
- **Save discoveries**: Call `mem_save` for any non-obvious finding
- **Don't duplicate**: Check if a topic already exists before creating a new observation
- **Use topic keys**: For evolving topics, use `mem_suggest_topic_key` + `mem_save` with the same `topic_key` to update instead of create

### Memory Protocol

The Engram memory protocol follows a simple pattern:

```
1. Search → check if topic exists
2. Read → get full context if found
3. Decide → is this new or an update?
4. Save → mem_save (new) or mem_save with topic_key (update)
```

### What to Save

| Trigger | What to Save |
|---------|-------------|
| Architecture decision | `type: "decision"` — what was chosen and why |
| Bug fix | `type: "bugfix"` — root cause, fix, files affected |
| New pattern | `type: "pattern"` — convention established |
| Discovery | `type: "discovery"` — non-obvious codebase behavior |
| Config change | `type: "config"` — environment, tooling, workflow |
| Session end | `mem_session_summary` — full session record |

### What NOT to Save

- Every file read (too noisy)
- Trivial changes (renaming a variable)
- Things the agent already knows (common patterns)
- Code that's self-explanatory (the repo is the source of truth)

## Diagnostics

Run `engram-workspace doctor` to check:

- Database health and schema version
- Observation/session counts
- SQLite WAL mode and busy timeout
- `.vscode/mcp.json` existence (warning if missing)

## Development

### Structure

```
cmd/engram/
  main.go          ← 5 commands, ~270 lines
  main_test.go     ← tests for CLI
internal/
  mcp/             ← MCP server (19 tools)
  store/           ← SQLite engine + migrations
  project/         ← project name detection
  diagnostic/      ← health checks
  setup/           ← .vscode/mcp.json generator (~77 lines)
```

### Build

```bash
go build ./...
go vet ./...
go test ./...
```

### Key Design Decisions

| Decision | Rationale |
|----------|-----------|
| Hard fork (not build tags) | ~90K lines removed; build tags would be unmaintainable |
| Sync tables dormant | Deleting them from migrations risks breaking tests; they're harmless if unused |
| No agent_id | Shared memory model — all agents see everything; attribution not needed |
| Workspace-local DB | Each workspace is independent; no global state |
| MCP-only interface | Agents communicate via MCP; CLI is only for setup/diagnostics |

## Migration from Main Engram

If you have an existing `~/.engram/engram.db`:

```bash
# Export from main engram
engram export --project my-project > backup.json

# Import into workspace edition
engram-workspace import < backup.json
```

Or simply start fresh — the workspace DB is per-workspace, so existing data doesn't carry over automatically.

## Comparison: Main vs Workspace Edition

| Feature | Main Engram | Workspace Edition |
|---------|-------------|-------------------|
| Cloud sync | ✅ | ❌ |
| TUI | ✅ | ❌ |
| HTTP server | ✅ | ❌ |
| Obsidian export | ✅ | ❌ |
| LLM runner | ✅ | ❌ |
| MCP server | ✅ | ✅ |
| CLI commands | 18+ | 5 |
| DB location | `~/.engram/engram.db` | `.engram/workspace.db` |
| Multi-workspace | ✅ (projects) | ✅ (per workspace) |
| Agent isolation | ✅ (agent_id) | ❌ (shared) |
| Binary size | ~50MB | ~25MB |
| Dependencies | bubbletea, pgx, templ, net | sqlite, mcp-go |
