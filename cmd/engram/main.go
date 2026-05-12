// Engram — Persistent memory for AI coding agents.
//
// Usage:
//
//	engram mcp            Start MCP server only (stdio transport)
//	engram doctor         Run operational diagnostics
//	engram version        Print version
//	engram help           Show this help
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/Gentleman-Programming/engram/internal/diagnostic"
	"github.com/Gentleman-Programming/engram/internal/mcp"
	"github.com/Gentleman-Programming/engram/internal/setup"
	"github.com/Gentleman-Programming/engram/internal/store"

	mcpserver "github.com/mark3labs/mcp-go/server"
)

// version is set via ldflags at build time by goreleaser.
// Falls back to "dev" for local builds; init() tries Go module info first.
var version = "dev"

func init() {
	if version != "dev" {
		return
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		version = strings.TrimPrefix(info.Main.Version, "v")
	}
}

var (
	storeNew      = store.New
	newMCPServerWithConfig = mcp.NewServerWithConfig
	resolveMCPTools        = mcp.ResolveTools
	serveMCP               = mcpserver.ServeStdio

	exitFunc = os.Exit

	jsonMarshalIndent = json.MarshalIndent
	runDiagnostics    = func(ctx context.Context, s *store.Store, project, check string) (diagnostic.Report, error) {
		runner := diagnostic.NewRunner()
		scope := diagnostic.Scope{Store: s, Project: project, Now: time.Now()}
		if strings.TrimSpace(check) != "" {
			return runner.RunOne(ctx, scope, check)
		}
		return runner.RunAll(ctx, scope)
	}

	writeMCPJSON = setup.WriteMCPJSON

	detectProject = func(path string) string {
		name, _ := store.NormalizeProject("")
		return name
	}
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		exitFunc(1)
	}

	switch os.Args[1] {
	case "mcp":
		cmdMCP()
	case "doctor":
		cmdDoctor()
	case "setup":
		cmdSetup()
	case "version", "--version", "-v":
		fmt.Printf("engram %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		exitFunc(1)
	}
}

// ─── Commands ────────────────────────────────────────────────────────────────

func cmdMCP() {
	// Parse --tools flag.
	toolsFilter := ""
	for i := 2; i < len(os.Args); i++ {
		if strings.HasPrefix(os.Args[i], "--tools=") {
			toolsFilter = strings.TrimPrefix(os.Args[i], "--tools=")
		} else if os.Args[i] == "--tools" && i+1 < len(os.Args) {
			toolsFilter = os.Args[i+1]
			i++
		}
	}

	cfg, err := store.WorkspaceConfig()
	if err != nil {
		fatal(err)
	}

	runMCP(cfg, toolsFilter)
}

func runMCP(cfg store.Config, toolsFilter string) {
	s, err := storeNew(cfg)
	if err != nil {
		fatal(err)
	}
	defer s.Close()

	mcpCfg := mcp.MCPConfig{}
	allowlist := resolveMCPTools(toolsFilter)
	mcpSrv := newMCPServerWithConfig(s, mcpCfg, allowlist)

	if err := serveMCP(mcpSrv); err != nil {
		fatal(err)
	}
}

func cmdDoctor() {
	cfg, err := store.WorkspaceConfig()
	if err != nil {
		fatal(err)
	}

	s, err := storeNew(cfg)
	if err != nil {
		fatal(err)
	}
	defer s.Close()

	ctx := context.Background()
	project := ""
	check := ""
	for i := 2; i < len(os.Args); i++ {
		switch os.Args[i] {
		case "--project":
			if i+1 >= len(os.Args) {
				fmt.Fprintln(os.Stderr, "error: --project requires a value")
				exitFunc(1)
				return
			}
			project = os.Args[i+1]
			i++
		case "--check":
			if i+1 >= len(os.Args) {
				fmt.Fprintln(os.Stderr, "error: --check requires a value")
				exitFunc(1)
				return
			}
			check = os.Args[i+1]
			i++
		case "--help", "-h", "help":
			printDoctorUsage()
			return
		default:
			fmt.Fprintf(os.Stderr, "error: unknown doctor argument %q\n", os.Args[i])
			printDoctorUsage()
			exitFunc(1)
			return
		}
	}

	project, _ = store.NormalizeProject(project)
	report, err := runDiagnostics(ctx, s, strings.TrimSpace(project), strings.TrimSpace(check))
	if err != nil {
		report = diagnostic.ErrorReport(project, err)
		fmt.Fprintf(os.Stderr, "engram doctor failed: %s\n", err)
		if strings.Contains(err.Error(), "unknown check") {
			exitFunc(1)
		}
		return
	}

	// Add .vscode/mcp.json existence check
	checkMCPJSON(&report)

	renderDoctorText(report)
}

func checkMCPJSON(report *diagnostic.Report) {
	mcpJSONPath := filepath.Join(mustGetCWD(), ".vscode", "mcp.json")
	exists := fileExists(mcpJSONPath)

	check := diagnostic.CheckResult{
		CheckID:  "vscode-mcp-json",
		Result:   "ok",
		Message:  ".vscode/mcp.json exists",
		SafeNextStep: "No action needed.",
	}
	if !exists {
		check.Result = "warning"
		check.Message = ".vscode/mcp.json is missing"
		check.SafeNextStep = "Run 'engram setup' to generate .vscode/mcp.json for VS Code integration"
		check.Findings = []diagnostic.Finding{
			{
				ReasonCode: "missing_mcp_json",
				Message:    ".vscode/mcp.json not found in workspace root",
			},
		}
	}
	report.Checks = append(report.Checks, check)

	// Update summary counts
	if check.Result == "ok" {
		report.Summary.OK++
	} else if check.Result == "warning" {
		report.Summary.Warnings++
	}
	report.Summary.Total++
}

func mustGetCWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return cwd
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func printDoctorUsage() {
	fmt.Fprintln(os.Stdout, "usage: engram doctor [--project PROJECT] [--check CODE]")
	fmt.Fprintln(os.Stdout, "checks: "+strings.Join(diagnostic.RegisteredCodes(), ", "))
}

func renderDoctorText(report diagnostic.Report) {
	fmt.Printf("Engram Doctor: %s\n", report.Status)
	if report.Project != "" {
		fmt.Printf("Project: %s\n", report.Project)
	}
	fmt.Printf("Checks: %d ok=%d warnings=%d blocked=%d errors=%d\n\n",
		report.Summary.Total, report.Summary.OK, report.Summary.Warnings, report.Summary.Blocked, report.Summary.Errors)
	for _, check := range report.Checks {
		fmt.Printf("[%s] %s — %s\n", check.Result, check.CheckID, check.Message)
		if check.SafeNextStep != "" {
			fmt.Printf("  next: %s\n", check.SafeNextStep)
		}
		for _, finding := range check.Findings {
			fmt.Printf("  - %s: %s\n", finding.ReasonCode, finding.Message)
		}
	}
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

func printUsage() {
	fmt.Printf(`engram v%s — Persistent memory for AI coding agents

Usage:
  engram mcp [--tools=PROFILE]
                      Start MCP server (stdio transport, for any AI agent)
                        Profiles: agent (15 tools), admin (4 tools), all (default, 19)
  engram doctor         Run read-only operational diagnostics
  engram setup          Generate .vscode/mcp.json for VS Code Copilot
  engram version        Print version
  engram help           Show this help
`, version)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "engram: %s\n", err)
	exitFunc(1)
}

func cmdSetup() {
	if err := writeMCPJSON(); err != nil {
		fatal(err)
	}
	fmt.Println("VS Code MCP config written to .vscode/mcp.json")
}