package scaffold

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ramayac/go-wiki-engine/internal/config"
)

func TestParseToolsSpec(t *testing.T) {
	cases := []struct {
		spec     string
		want     []string
		wantAuto bool
		wantErr  bool
	}{
		{"auto", nil, true, false},
		{"AUTO", nil, true, false},
		{"all", []string{"antigravity", "claude", "copilot", "pi"}, false, false},
		{"antigravity", []string{"antigravity"}, false, false},
		{"gemini", []string{"antigravity"}, false, false},
		{"claude,antigravity", []string{"antigravity", "claude"}, false, false},
		{"pi, gemini, claude", []string{"antigravity", "claude", "pi"}, false, false},
		{"", nil, false, true},
		{"unknown", nil, false, true},
		{"auto,claude", nil, false, true},
		{"claude,", nil, false, true},
	}
	for _, tc := range cases {
		got, isAuto, err := ParseToolsSpec(tc.spec)
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseToolsSpec(%q) err=%v, wantErr=%v", tc.spec, err, tc.wantErr)
			continue
		}
		if tc.wantErr {
			continue
		}
		if isAuto != tc.wantAuto || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("ParseToolsSpec(%q) = (%v, %v), want (%v, %v)", tc.spec, got, isAuto, tc.want, tc.wantAuto)
		}
	}
}

func clearAgentEnvs(t *testing.T) {
	t.Helper()
	for _, k := range []string{"ANTIGRAVITY_AGENT", "CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT", "PI_CODING_AGENT_DIR"} {
		t.Setenv(k, "")
	}
}

func TestDetectTools(t *testing.T) {
	t.Run("fallback to all on empty repo and clean env", func(t *testing.T) {
		clearAgentEnvs(t)
		dir := t.TempDir()
		got, reasons := DetectTools(dir)
		if !reflect.DeepEqual(got, AllTools()) {
			t.Errorf("DetectTools = %v, want %v", got, AllTools())
		}
		if len(reasons) != 1 || !strings.Contains(reasons[0], "fallback: all") {
			t.Errorf("unexpected reasons: %v", reasons)
		}
	})

	t.Run("detects from active agent env", func(t *testing.T) {
		clearAgentEnvs(t)
		t.Setenv("ANTIGRAVITY_AGENT", "1")
		dir := t.TempDir()
		got, reasons := DetectTools(dir)
		if !reflect.DeepEqual(got, []string{"antigravity"}) {
			t.Errorf("DetectTools = %v, want [antigravity]", got)
		}
		if len(reasons) != 1 || !strings.Contains(reasons[0], "ANTIGRAVITY_AGENT") {
			t.Errorf("unexpected reasons: %v", reasons)
		}
	})

	t.Run("detects from repo markers and merges with env", func(t *testing.T) {
		clearAgentEnvs(t)
		t.Setenv("CLAUDECODE", "1")
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, ".agents"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(dir, ".github"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".github", "copilot-instructions.md"), []byte("hi"), 0o644); err != nil {
			t.Fatal(err)
		}
		got, reasons := DetectTools(dir)
		want := []string{"antigravity", "claude", "copilot"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("DetectTools = %v, want %v (reasons=%v)", got, want, reasons)
		}
	})
}

func TestReconcileWithSingleToolPersistsAndScopesFiles(t *testing.T) {
	clearAgentEnvs(t)
	dir := t.TempDir()

	res, err := Reconcile(dir, ReconcileOptions{ToolsSpec: "antigravity"})
	if err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}
	if !reflect.DeepEqual(res.Tools, []string{"antigravity"}) {
		t.Fatalf("res.Tools = %v, want [antigravity]", res.Tools)
	}

	// Core + antigravity exist.
	for _, want := range []string{
		"wiki/index.md",
		".wikirc",
		".wiki-instructions/ingest.md",
		".agents/skills/wiki-ingest/SKILL.md",
		"AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(dir, want)); err != nil {
			t.Errorf("missing expected file %s: %v", want, err)
		}
	}

	// Other tool layers must NOT be created.
	for _, absent := range []string{
		".claude",
		".github",
		".pi",
		"CLAUDE.md",
	} {
		if _, err := os.Lstat(filepath.Join(dir, absent)); !os.IsNotExist(err) {
			t.Errorf("unselected tool artifact %s should not exist", absent)
		}
	}

	// .wikirc persisted tools = ["antigravity"].
	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load failed: %v", err)
	}
	if !reflect.DeepEqual(cfg.Tools, []string{"antigravity"}) {
		t.Errorf(".wikirc tools = %v, want [antigravity]", cfg.Tools)
	}

	// Subsequent SyncPrompts with no flags honors .wikirc tools.
	if _, _, err := SyncPrompts(dir); err != nil {
		t.Fatalf("SyncPrompts failed: %v", err)
	}
	for _, absent := range []string{".claude", ".github", ".pi", "CLAUDE.md"} {
		if _, err := os.Lstat(filepath.Join(dir, absent)); !os.IsNotExist(err) {
			t.Errorf("SyncPrompts should not create unselected %s", absent)
		}
	}

	// AGENTS.md shim mentions only Antigravity.
	agentsData, err := os.ReadFile(filepath.Join(dir, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(agentsData), ".agents/skills/") || strings.Contains(string(agentsData), ".claude/commands/") {
		t.Errorf("AGENTS.md shim should mention only Antigravity:\n%s", agentsData)
	}
}

func TestReconcileAutoDetectsAndNeverDeletesUnselected(t *testing.T) {
	clearAgentEnvs(t)
	t.Setenv("ANTIGRAVITY_AGENT", "1")
	dir := t.TempDir()

	// Pre-existing user file under .pi/ must never be deleted.
	piUser := filepath.Join(dir, ".pi", "notes.txt")
	if err := os.MkdirAll(filepath.Dir(piUser), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(piUser, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Reconcile(dir, ReconcileOptions{ToolsSpec: "auto"})
	if err != nil {
		t.Fatalf("Reconcile --tools=auto failed: %v", err)
	}
	// Detects both antigravity (env) and pi (repo: .pi).
	want := []string{"antigravity", "pi"}
	if !reflect.DeepEqual(res.Tools, want) {
		t.Errorf("res.Tools = %v, want %v", res.Tools, want)
	}
	if len(res.Detected) == 0 {
		t.Error("expected non-empty res.Detected")
	}
	if _, err := os.Stat(piUser); err != nil {
		t.Errorf("pre-existing user file %s was removed", piUser)
	}
}
