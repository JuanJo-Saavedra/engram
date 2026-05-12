package setup

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateMCPJSON_Idempotent(t *testing.T) {
	dir := t.TempDir()

	// First call - should create file
	err := GenerateMCPJSON(dir)
	if err != nil {
		t.Fatalf("first GenerateMCPJSON failed: %v", err)
	}

	configPath := filepath.Join(dir, ".vscode", "mcp.json")
	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("mcp.json should exist after first call: %v", err)
	}

	// Second call - should be no-op (idempotent)
	err = GenerateMCPJSON(dir)
	if err != nil {
		t.Fatalf("second GenerateMCPJSON failed: %v", err)
	}

	// Verify content
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read mcp.json: %v", err)
	}

	var cfg VSCodeMCPConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse mcp.json: %v", err)
	}

	if cfg.Servers == nil {
		t.Fatalf("expected servers map")
	}

	engram, ok := cfg.Servers["engram"]
	if !ok {
		t.Fatalf("expected engram server")
	}

	if engram.Command != "engram" {
		t.Fatalf("expected command 'engram', got %q", engram.Command)
	}

	if len(engram.Args) != 1 || engram.Args[0] != "mcp" {
		t.Fatalf("expected args ['mcp'], got %v", engram.Args)
	}
}

func TestGenerateMCPJSON_CreatesVSCodeDir(t *testing.T) {
	dir := t.TempDir()

	err := GenerateMCPJSON(dir)
	if err != nil {
		t.Fatalf("GenerateMCPJSON failed: %v", err)
	}

	vscodeDir := filepath.Join(dir, ".vscode")
	info, err := os.Stat(vscodeDir)
	if err != nil {
		t.Fatalf(".vscode dir should exist: %v", err)
	}
	if !info.IsDir() {
		t.Fatalf(".vscode should be a directory")
	}
}

func TestGenerateMCPJSON_PreservesExistingServers(t *testing.T) {
	dir := t.TempDir()
	vscodeDir := filepath.Join(dir, ".vscode")
	if err := os.MkdirAll(vscodeDir, 0755); err != nil {
		t.Fatalf("mkdir .vscode: %v", err)
	}

	// Write existing config with other servers
	existing := `{"servers":{"other":{"command":"foo","args":["bar"]}}}`
	configPath := filepath.Join(vscodeDir, "mcp.json")
	if err := os.WriteFile(configPath, []byte(existing), 0644); err != nil {
		t.Fatalf("write existing config: %v", err)
	}

	err := GenerateMCPJSON(dir)
	if err != nil {
		t.Fatalf("GenerateMCPJSON failed: %v", err)
	}

	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read mcp.json: %v", err)
	}

	var cfg VSCodeMCPConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse mcp.json: %v", err)
	}

	// Both servers should exist
	if _, ok := cfg.Servers["other"]; !ok {
		t.Fatalf("expected 'other' server to be preserved")
	}
	if _, ok := cfg.Servers["engram"]; !ok {
		t.Fatalf("expected 'engram' server to be added")
	}
}

func TestGenerateMCPJSON_SkipIfCorrectConfigExists(t *testing.T) {
	dir := t.TempDir()
	vscodeDir := filepath.Join(dir, ".vscode")
	if err := os.MkdirAll(vscodeDir, 0755); err != nil {
		t.Fatalf("mkdir .vscode: %v", err)
	}

	configPath := filepath.Join(vscodeDir, "mcp.json")
	correctConfig := `{"servers":{"engram":{"command":"engram","args":["mcp"]}}}`
	if err := os.WriteFile(configPath, []byte(correctConfig), 0644); err != nil {
		t.Fatalf("write correct config: %v", err)
	}

	err := GenerateMCPJSON(dir)
	if err != nil {
		t.Fatalf("GenerateMCPJSON failed: %v", err)
	}

	// Verify content unchanged (no overwrite with different structure)
	raw, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read mcp.json: %v", err)
	}

	var cfg VSCodeMCPConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("parse mcp.json: %v", err)
	}

	engram := cfg.Servers["engram"]
	if engram.Command != "engram" || len(engram.Args) != 1 || engram.Args[0] != "mcp" {
		t.Fatalf("config should remain unchanged")
	}
}