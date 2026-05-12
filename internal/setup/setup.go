// Package setup handles workspace setup for engram.
//
// This package provides idempotent .vscode/mcp.json generation for VS Code
// integration with the engram MCP server.
package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// VSCodeMCPConfig represents the .vscode/mcp.json schema.
type VSCodeMCPConfig struct {
	Servers map[string]MCPServerEntry `json:"servers"`
}

// MCPServerEntry describes an MCP server in VS Code's config format.
type MCPServerEntry struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Env     map[string]string `json:"env,omitempty"`
}

// GenerateMCPJSON writes an idempotent .vscode/mcp.json to the given workspace root.
// If servers.engram already exists with the correct configuration, the file is left unchanged.
func GenerateMCPJSON(workspaceRoot string) error {
	configPath := filepath.Join(workspaceRoot, ".vscode", "mcp.json")

	// Ensure .vscode directory exists
	vscodeDir := filepath.Dir(configPath)
	if err := os.MkdirAll(vscodeDir, 0755); err != nil {
		return err
	}

	// Read existing config if present
	var config VSCodeMCPConfig
	if data, err := os.ReadFile(configPath); err == nil {
		if err := json.Unmarshal(data, &config); err == nil {
			// Check if engram server already exists with correct config
			if existing, ok := config.Servers["engram"]; ok {
				if existing.Command == "engram" && len(existing.Args) == 1 && existing.Args[0] == "mcp" {
					return nil // already correct, nothing to do
				}
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	// Initialize or update config
	if config.Servers == nil {
		config.Servers = make(map[string]MCPServerEntry)
	}
	config.Servers["engram"] = MCPServerEntry{
		Command: "engram",
		Args:    []string{"mcp"},
		Env:     map[string]string{},
	}

	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

// WriteMCPJSON is the package-level function called by cmdSetup.
// It writes to the current working directory.
func WriteMCPJSON() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	return GenerateMCPJSON(cwd)
}