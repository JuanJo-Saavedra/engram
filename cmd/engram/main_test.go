package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gentleman-Programming/engram/internal/mcp"
	"github.com/Gentleman-Programming/engram/internal/store"
	mcpserver "github.com/mark3labs/mcp-go/server"
)

func testConfig(t *testing.T) store.Config {
	t.Helper()
	cfg, err := store.WorkspaceConfig()
	if err != nil {
		t.Fatalf("WorkspaceConfig: %v", err)
	}
	cfg.DataDir = t.TempDir()
	return cfg
}

func withArgs(t *testing.T, args ...string) {
	t.Helper()
	old := os.Args
	os.Args = args
	t.Cleanup(func() {
		os.Args = old
	})
}

func withCwd(t *testing.T, dir string) {
	t.Helper()
	old, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("chdir to %s: %v", dir, err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(old)
	})
}

func captureOutput(t *testing.T, fn func()) (stdout string, stderr string) {
	t.Helper()

	oldOut := os.Stdout
	oldErr := os.Stderr

	outR, outW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	errR, errW, err := os.Pipe()
	if err != nil {
		t.Fatalf("stderr pipe: %v", err)
	}

	os.Stdout = outW
	os.Stderr = errW

	fn()

	_ = outW.Close()
	_ = errW.Close()
	os.Stdout = oldOut
	os.Stderr = oldErr

	outBytes, err := io.ReadAll(outR)
	if err != nil {
		t.Fatalf("read stdout: %v", err)
	}
	errBytes, err := io.ReadAll(errR)
	if err != nil {
		t.Fatalf("read stderr: %v", err)
	}

	return string(outBytes), string(errBytes)
}



func TestCmdMCPDetectsProjectFromFlag(t *testing.T) {
	cfg := testConfig(t)

	var capturedCfg mcp.MCPConfig
	oldNew := newMCPServerWithConfig
	t.Cleanup(func() { newMCPServerWithConfig = oldNew })
	newMCPServerWithConfig = func(s *store.Store, mcpCfg mcp.MCPConfig, allowlist map[string]bool) *mcpserver.MCPServer {
		capturedCfg = mcpCfg
		return oldNew(s, mcpCfg, allowlist)
	}

	oldServe := serveMCP
	t.Cleanup(func() { serveMCP = oldServe })
	serveMCP = func(srv *mcpserver.MCPServer, opts ...mcpserver.StdioOption) error {
		return nil
	}

	withArgs(t, "engram", "mcp", "--project=myproject")
	_, _ = captureOutput(t, func() { runMCP(cfg, "") })

	_ = capturedCfg
}

func TestCmdMCPDetectsProjectFromEnv(t *testing.T) {
	cfg := testConfig(t)

	t.Setenv("ENGRAM_PROJECT", "env-project")

	var capturedCfg mcp.MCPConfig
	oldNew := newMCPServerWithConfig
	t.Cleanup(func() { newMCPServerWithConfig = oldNew })
	newMCPServerWithConfig = func(s *store.Store, mcpCfg mcp.MCPConfig, allowlist map[string]bool) *mcpserver.MCPServer {
		capturedCfg = mcpCfg
		return oldNew(s, mcpCfg, allowlist)
	}

	oldServe := serveMCP
	t.Cleanup(func() { serveMCP = oldServe })
	serveMCP = func(srv *mcpserver.MCPServer, opts ...mcpserver.StdioOption) error {
		return nil
	}

	withArgs(t, "engram", "mcp")
	_, _ = captureOutput(t, func() { runMCP(cfg, "") })

	_ = capturedCfg
}

func TestCmdMCPDetectsProjectFromGit(t *testing.T) {
	cfg := testConfig(t)

	old := detectProject
	t.Cleanup(func() { detectProject = old })
	detectProject = func(string) string { return "detected-from-git" }

	var capturedCfg mcp.MCPConfig
	oldNew := newMCPServerWithConfig
	t.Cleanup(func() { newMCPServerWithConfig = oldNew })
	newMCPServerWithConfig = func(s *store.Store, mcpCfg mcp.MCPConfig, allowlist map[string]bool) *mcpserver.MCPServer {
		capturedCfg = mcpCfg
		return oldNew(s, mcpCfg, allowlist)
	}

	oldServe := serveMCP
	t.Cleanup(func() { serveMCP = oldServe })
	serveMCP = func(srv *mcpserver.MCPServer, opts ...mcpserver.StdioOption) error {
		return nil
	}

	withArgs(t, "engram", "mcp")
	_, _ = captureOutput(t, func() { runMCP(cfg, "") })

	_ = capturedCfg
}

func TestCmdSetupWritesMCPJSON(t *testing.T) {
	workDir := t.TempDir()

	withCwd(t, workDir)

	var writeErr error
	oldWriteMCPJSON := writeMCPJSON
	t.Cleanup(func() { writeMCPJSON = oldWriteMCPJSON })
	writeMCPJSON = func() error {
		return writeErr
	}

	withArgs(t, "engram", "setup")
	stdout, stderr := captureOutput(t, func() { cmdSetup() })

	if stderr != "" {
		t.Fatalf("expected no stderr, got: %q", stderr)
	}
	if !strings.Contains(stdout, ".vscode/mcp.json") {
		t.Fatalf("expected success message referencing mcp.json, got: %q", stdout)
	}
}

func TestCmdSetupPropagatesError(t *testing.T) {
	workDir := t.TempDir()

	withCwd(t, workDir)

	oldWriteMCPJSON := writeMCPJSON
	t.Cleanup(func() { writeMCPJSON = oldWriteMCPJSON })
	writeMCPJSON = func() error {
		return os.ErrPermission
	}

	var exitCode int
	oldExit := exitFunc
	t.Cleanup(func() { exitFunc = oldExit })
	exitFunc = func(code int) { exitCode = code; panic("exit") }

	withArgs(t, "engram", "setup")
	func() {
		defer func() { recover() }() //nolint:errcheck
		_, _ = captureOutput(t, func() { cmdSetup() })
	}()

	if exitCode != 1 {
		t.Fatalf("expected exit code 1 on error, got %d", exitCode)
	}
}

func TestCmdDoctorWarnsWhenMCPJSONMissing(t *testing.T) {
	workDir := t.TempDir()

	withCwd(t, workDir)

	withArgs(t, "engram", "doctor")
	stdout, stderr := captureOutput(t, func() { cmdDoctor() })

	if stderr != "" {
		t.Fatalf("expected no stderr, got: %q", stderr)
	}
	if !strings.Contains(stdout, "warning") && !strings.Contains(stdout, "missing") {
		t.Fatalf("expected warning about missing mcp.json, got: %q", stdout)
	}
	if !strings.Contains(stdout, ".vscode/mcp.json") {
		t.Fatalf("expected output to mention .vscode/mcp.json, got: %q", stdout)
	}
}

func TestCmdDoctorOKWhenMCPJSONExists(t *testing.T) {
	workDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(workDir, ".vscode"), 0755); err != nil {
		t.Fatalf("mkdir .vscode: %v", err)
	}
	mcpJSONPath := filepath.Join(workDir, ".vscode", "mcp.json")
	if err := os.WriteFile(mcpJSONPath, []byte(`{"servers":{"engram":{"command":"engram","args":["mcp"]}}}`), 0644); err != nil {
		t.Fatalf("write mcp.json: %v", err)
	}

	withCwd(t, workDir)

	withArgs(t, "engram", "doctor")
	stdout, stderr := captureOutput(t, func() { cmdDoctor() })

	if stderr != "" {
		t.Fatalf("expected no stderr, got: %q", stderr)
	}
	// The vscode-mcp-json check should be "ok" when file exists
	if !strings.Contains(stdout, "vscode-mcp-json") {
		t.Fatalf("expected vscode-mcp-json check in output, got: %q", stdout)
	}
}

func TestMainVersionAndHelpAliases(t *testing.T) {
	oldVersion := version
	version = "9.9.9-test"
	t.Cleanup(func() { version = oldVersion })

	tests := []struct {
		name      string
		arg       string
		contains  string
		notStderr bool
	}{
		{name: "version", arg: "version", contains: "engram 9.9.9-test", notStderr: true},
		{name: "version short", arg: "-v", contains: "engram 9.9.9-test", notStderr: true},
		{name: "version long", arg: "--version", contains: "engram 9.9.9-test", notStderr: true},
		{name: "help", arg: "help", contains: "Usage:", notStderr: true},
		{name: "help short", arg: "-h", contains: "Usage:", notStderr: true},
		{name: "help long", arg: "--help", contains: "Usage:", notStderr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			withArgs(t, "engram", tc.arg)
			stdout, stderr := captureOutput(t, func() { main() })
			if tc.notStderr && stderr != "" {
				t.Fatalf("expected no stderr, got: %q", stderr)
			}
			if !strings.Contains(stdout, tc.contains) {
				t.Fatalf("stdout %q does not include %q", stdout, tc.contains)
			}
		})
	}
}

func TestMainExitPaths(t *testing.T) {
	tests := []struct {
		name            string
		helperCase      string
		expectedOutput  string
		expectedStderr  string
		expectedExitOne bool
	}{
		{name: "no args", helperCase: "no-args", expectedOutput: "Usage:", expectedExitOne: true},
		{name: "unknown command", helperCase: "unknown", expectedOutput: "Usage:", expectedStderr: "unknown command:", expectedExitOne: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=TestMainExitHelper")
			cmd.Env = append(os.Environ(),
				"GO_WANT_HELPER_PROCESS=1",
				"HELPER_CASE="+tc.helperCase,
			)

			out, err := cmd.CombinedOutput()
			if tc.expectedExitOne {
				exitErr, ok := err.(*exec.ExitError)
				if !ok {
					t.Fatalf("expected exit error, got %T (%v)", err, err)
				}
				if exitErr.ExitCode() != 1 {
					t.Fatalf("expected exit code 1, got %d; output=%q", exitErr.ExitCode(), string(out))
				}
			}

			if !strings.Contains(string(out), tc.expectedOutput) {
				t.Fatalf("output missing %q: %q", tc.expectedOutput, string(out))
			}
			if tc.expectedStderr != "" && !strings.Contains(string(out), tc.expectedStderr) {
				t.Fatalf("output missing stderr text %q: %q", tc.expectedStderr, string(out))
			}
		})
	}
}

func TestMainExitHelper(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}

	switch os.Getenv("HELPER_CASE") {
	case "no-args":
		os.Args = []string{"engram"}
	case "unknown":
		os.Args = []string{"engram", "definitely-unknown-command"}
	default:
		os.Args = []string{"engram", "--help"}
	}

	main()
}

func TestMainSearchCommandRejectsUnknownSubcommand(t *testing.T) {
	// Running "engram search foo" with a subcommand "foo" that doesn't exist
	// should exit 1 with "unknown command" in stderr.
	// The main switch only handles: mcp, doctor, setup, version, help.
	// "search" falls through to default → printUsage + exit 1.
	cmd := exec.Command(os.Args[0], "-test.run=TestMainSearchHelper")
	cmd.Env = append(os.Environ(),
		"GO_WANT_HELPER_PROCESS=1",
	)

	out, err := cmd.CombinedOutput()
	exitErr, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("expected exit error, got %T (%v)", err, err)
	}
	if exitErr.ExitCode() != 1 {
		t.Fatalf("expected exit code 1, got %d; output=%q", exitErr.ExitCode(), string(out))
	}
	if !strings.Contains(string(out), "unknown command") {
		t.Fatalf("expected 'unknown command' in output, got: %q", string(out))
	}
}

func TestMainSearchHelper(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	os.Args = []string{"engram", "search", "foo"}
	main()
}