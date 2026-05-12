# Engram Workspace Edition — Setup Guide

Connect Engram's lightweight local-only memory server to VS Code Copilot (or any MCP-compatible agent).

## Prerequisites

- Go 1.22+ installed
- VS Code with Copilot Chat enabled
- A project directory where you want persistent memory

## Step 1: Build the Workspace Binary into Your Agent's Workspace

From the `workspace-edition` branch, build directly into the agent project's `tools/` directory:

```bash
cd /path/to/engram
git checkout workspace-edition

# Build directly into the agent workspace
go build -o /path/to/your-agent/tools/engram-workspace ./cmd/engram
```

Example for `se-mentor-agent`:

```bash
mkdir -p /home/juanjo/work/se-mentor-agent/tools
go build -o /home/juanjo/work/se-mentor-agent/tools/engram-workspace ./cmd/engram
```

Verify the binary:

```bash
./tools/engram-workspace version
# Test workspace binary version
# engram 1.15.11-0.20260512095436-73687e45accc
./tools/engram-workspace help
# Test workspace binary help
# engram v1.15.11-0.20260512095436-73687e45accc — Persistent memory for AI coding agents
```

Expected output shows `engram mcp`, `engram doctor`, `engram setup`, and `engram version` commands only — no cloud, TUI, or server commands.

> **Note:** Add `tools/engram-workspace` to your `.gitignore`. The binary is ~14MB and should not be committed.

## Step 2: Configure VS Code MCP

Create `.vscode/mcp.json` in your agent project:

```bash
mkdir -p .vscode
cat > .vscode/mcp.json << 'EOF'
{
  "servers": {
    "engram": {
      "command": "${workspaceFolder}/tools/engram-workspace",
      "args": ["mcp"]
    }
  }
}
EOF
```

Using `${workspaceFolder}` means the config works for anyone who clones the repo and builds the binary — no hardcoded paths.

## Step 3: Verify with Doctor

```bash
./tools/engram-workspace doctor
```

Expected output:

```
Engram Doctor: ok
Checks: 4 ok=4 warnings=0 blocked=0 errors=0

[ok] manual_session_name_project_mismatch — No issues detected.
[ok] session_project_directory_mismatch — No issues detected.
[ok] sqlite_lock_contention — No issues detected.
[ok] vscode-mcp-json — .vscode/mcp.json exists
```

## Step 4: Test in VS Code

1. **Open the project** in VS Code:
   ```bash
   code /path/to/your-project
   ```

2. **Open Copilot Chat** (`Ctrl+Shift+I` or the chat icon in the sidebar)

3. **Verify the connection** — Copilot should show Engram as a connected MCP tool. You may see a small indicator or the tools listed in the chat panel.

4. **Test it** — ask Copilot:
   > *"What do you remember about this project?"*

   Copilot should call `mem_search` through the Engram MCP server and return results (or confirm there's no prior memory yet).

## What You Get

The workspace-edition exposes **15 MCP tools** via the `agent` profile:

| Category | Tools |
|----------|-------|
| Search | `mem_search`, `mem_get_observation`, `mem_context` |
| Save | `mem_save`, `mem_save_prompt`, `mem_session_summary` |
| Manage | `mem_update`, `mem_compare`, `mem_judge` |
| Session | `mem_session_start`, `mem_session_end` |
| Utility | `mem_suggest_topic_key`, `mem_doctor`, `mem_current_project` |
| Admin | `mem_list`, `mem_get` |

All data lives in a **local SQLite database** at `.engram/engram.db` in your project root. No cloud, no sync, no external services.

## Resulting Structure

```
your-agent-project/
├── .engram/
│   └── engram.db           # SQLite database (auto-created on first use)
├── .vscode/
│   └── mcp.json            # MCP server config → ${workspaceFolder}/tools/engram-workspace
├── tools/
│   └── engram-workspace    # Workspace-edition binary (add to .gitignore; 14MB)
└── ...
```

Ventajas:
- No depende de /tmp ni de /usr/local/bin
- Cada proyecto tiene su propia copia (útil si tenés versiones distintas)
- Podés commitear el binario o ignorarlo con .gitignore

Un detalle: 
- El binario compilado no debería ir al repo. 
- Agregar tools/engram-workspace al .gitignore del agente. 
- Así solo commiteás el mcp.json (que usa ${workspaceFolder} y funciona para cualquiera que haga el build local) que clone el repo.

## Troubleshooting

| Symptom | Fix |
|---------|-----|
| Copilot doesn't see Engram tools | Restart VS Code; verify `tools/engram-workspace` exists and is executable (`chmod +x`) |
| `engram doctor` fails on `sqlite_lock_contention` | Close any other process using `.engram/engram.db` |
| Binary not found at startup | Check `${workspaceFolder}` resolves correctly; try absolute path as fallback |
| Tools work but agent doesn't save memory | Add the Memory Protocol to VS Code custom instructions (see [AGENT-SETUP.md](./AGENT-SETUP.md#adding-the-memory-protocol)) |
