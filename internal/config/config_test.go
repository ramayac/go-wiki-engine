package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.WikiDir != "wiki" {
		t.Errorf("WikiDir = %q, want %q", cfg.WikiDir, "wiki")
	}
	if cfg.DefaultDiff != "main...HEAD" {
		t.Errorf("DefaultDiff = %q, want %q", cfg.DefaultDiff, "main...HEAD")
	}
	if cfg.LogLines != 10 {
		t.Errorf("LogLines = %d, want %d", cfg.LogLines, 10)
	}
	if len(cfg.Ignore) == 0 {
		t.Error("Ignore should have default entries")
	}
}

func TestLoadMissing(t *testing.T) {
	cfg, err := Load(t.TempDir())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.WikiDir != "wiki" {
		t.Errorf("WikiDir = %q, want %q", cfg.WikiDir, "wiki")
	}
}

func TestLoadCustom(t *testing.T) {
	dir := t.TempDir()
	content := `wiki_dir = "docs"
default_diff = "develop...HEAD"
log_lines = 5

ignore = [
  "vendor/",
  "dist/",
  "*.bak",
]
`
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.WikiDir != "docs" {
		t.Errorf("WikiDir = %q, want %q", cfg.WikiDir, "docs")
	}
	if cfg.DefaultDiff != "develop...HEAD" {
		t.Errorf("DefaultDiff = %q, want %q", cfg.DefaultDiff, "develop...HEAD")
	}
	if cfg.LogLines != 5 {
		t.Errorf("LogLines = %d, want %d", cfg.LogLines, 5)
	}
	wantIgnore := []string{"vendor/", "dist/", "*.bak"}
	if len(cfg.Ignore) != len(wantIgnore) {
		t.Fatalf("Ignore length = %d, want %d", len(cfg.Ignore), len(wantIgnore))
	}
	for i, v := range wantIgnore {
		if cfg.Ignore[i] != v {
			t.Errorf("Ignore[%d] = %q, want %q", i, cfg.Ignore[i], v)
		}
	}
}

func TestLoadComments(t *testing.T) {
	dir := t.TempDir()
	content := `# This is a comment
wiki_dir = "knowledge"
# Another comment

log_lines = 20
`
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.WikiDir != "knowledge" {
		t.Errorf("WikiDir = %q, want %q", cfg.WikiDir, "knowledge")
	}
	if cfg.LogLines != 20 {
		t.Errorf("LogLines = %d, want %d", cfg.LogLines, 20)
	}
}

func TestParseLogLines(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"10", 10},
		{"5", 5},
		{"0", 10}, // fallback
		{"abc", 10},
		{"25", 25},
	}
	for _, tt := range tests {
		got := parseLogLines(tt.input)
		if got != tt.want {
			t.Errorf("parseLogLines(%q) = %d, want %d", tt.input, got, tt.want)
		}
	}
}

func TestParsePositiveInt(t *testing.T) {
	tests := []struct {
		input    string
		fallback int
		want     int
	}{
		{"10", 5, 10},
		{"0", 5, 5},
		{"0", 0, 0},
		{"abc", 5, 5},
		{"25", 5, 25},
		{"-1", 5, 5},
		{"", 5, 5},
	}
	for _, tt := range tests {
		got := ParsePositiveInt(tt.input, tt.fallback)
		if got != tt.want {
			t.Errorf("ParsePositiveInt(%q, %d) = %d, want %d", tt.input, tt.fallback, got, tt.want)
		}
	}
}

func TestDuplicateThresholdZeroDisables(t *testing.T) {
	dir := t.TempDir()
	content := "duplicate_threshold = 0\n"
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DuplicateThreshold != 0 {
		t.Errorf("DuplicateThreshold = %f, want 0 (disabled)", cfg.DuplicateThreshold)
	}
}

func TestLoadNewKeys(t *testing.T) {
	dir := t.TempDir()
	content := `wiki_dir = "docs"
duplicate_threshold = 0.5
stale_days = 14
context_summarize = true
watch_interval = 120
fail_severity = "error"
`
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DuplicateThreshold != 0.5 {
		t.Errorf("DuplicateThreshold = %f, want 0.5", cfg.DuplicateThreshold)
	}
	if cfg.StaleDays != 14 {
		t.Errorf("StaleDays = %d, want 14", cfg.StaleDays)
	}
	if !cfg.ContextSummarize {
		t.Error("ContextSummarize should be true")
	}
	if cfg.WatchInterval != 120 {
		t.Errorf("WatchInterval = %d, want 120", cfg.WatchInterval)
	}
	if cfg.FailSeverity != "error" {
		t.Errorf("FailSeverity = %q, want %q", cfg.FailSeverity, "error")
	}
}

func TestParseBool(t *testing.T) {
	tests := []struct {
		input    string
		fallback bool
		want     bool
	}{
		{"true", false, true},
		{"yes", false, true},
		{"1", false, true},
		{"false", true, false},
		{"no", true, false},
		{"0", true, false},
		{"garbage", true, true},   // fallback
		{"garbage", false, false}, // fallback
	}
	for _, tt := range tests {
		got := parseBool(tt.input, tt.fallback)
		if got != tt.want {
			t.Errorf("parseBool(%q, %v) = %v, want %v", tt.input, tt.fallback, got, tt.want)
		}
	}
}

func TestParseFloat(t *testing.T) {
	tests := []struct {
		input    string
		fallback float64
		want     float64
	}{
		{"0.7", 0.5, 0.7},
		{"1.0", 0.5, 1.0},
		{"0.0", 0.5, 0.0}, // 0 disables the checker
		{"2.0", 0.5, 0.5}, // >1 falls back
		{"abc", 0.3, 0.3}, // non-numeric falls back
		{"0.555", 0.5, 0.555},
	}
	for _, tt := range tests {
		got := parseFloat(tt.input, tt.fallback)
		if got != tt.want {
			t.Errorf("parseFloat(%q, %f) = %f, want %f", tt.input, tt.fallback, got, tt.want)
		}
	}
}

func TestLoadInvalidFailSeverity(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte("fail_severity = \"banana\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.FailSeverity != "warn" {
		t.Errorf("invalid fail_severity should fall back to %q, got %q", "warn", cfg.FailSeverity)
	}

	// Valid values pass through (case-insensitive).
	for _, v := range []string{"error", "WARN", "Info"} {
		if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte("fail_severity = "+v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(dir)
		if err != nil {
			t.Fatalf("Load(%s) failed: %v", v, err)
		}
		if cfg.FailSeverity != strings.ToLower(v) {
			t.Errorf("fail_severity %q should load as %q, got %q", v, strings.ToLower(v), cfg.FailSeverity)
		}
	}
}

func TestLoadSingleLineIgnoreArray(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"),
		[]byte("wiki_dir = \"wiki\"\nignore = [\"wiki/\", \"bin/\", \"*.log\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	want := []string{"wiki/", "bin/", "*.log"}
	if len(cfg.Ignore) != len(want) {
		t.Fatalf("single-line ignore array parsed as %v, want %v", cfg.Ignore, want)
	}
	for i := range want {
		if cfg.Ignore[i] != want[i] {
			t.Errorf("ignore[%d] = %q, want %q", i, cfg.Ignore[i], want[i])
		}
	}
}

func TestLoadIgnoreBracketOnEntryLine(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"),
		[]byte("ignore = [\n  \"wiki/\",\n  \"bin/\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	want := []string{"wiki/", "bin/"}
	if len(cfg.Ignore) != len(want) {
		t.Fatalf("ignore array with ] on entry line parsed as %v, want %v", cfg.Ignore, want)
	}
	for i := range want {
		if cfg.Ignore[i] != want[i] {
			t.Errorf("ignore[%d] = %q, want %q", i, cfg.Ignore[i], want[i])
		}
	}
}

func TestLoadEmptyWikiDir(t *testing.T) {
	dir := t.TempDir()
	for _, val := range []string{`""`, `"."`, `".."`, `"../wiki"`, `"/tmp/wiki"`, `"wiki/child"`, `"wiki\\child"`, `".git"`} {
		if err := os.WriteFile(filepath.Join(dir, ".wikirc"),
			[]byte("wiki_dir = "+val+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(dir); err == nil {
			t.Errorf("wiki_dir %s should be rejected by Load, got nil error", val)
		}
	}
}

func TestLoadExtendedKeys(t *testing.T) {
	dir := t.TempDir()
	content := `wiki_dir = "docs"
base_ref = "origin/main"
issue_pattern = "^GH-[0-9]+$"
schema_version = "2"
context_max_pages = 25
context_max_bytes = 8192
`
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.BaseRef != "origin/main" || cfg.IssuePattern != "^GH-[0-9]+$" || cfg.SchemaVersion != "2" {
		t.Errorf("extended keys mismatch: %+v", cfg)
	}
	if cfg.ContextMaxPages != 25 || cfg.ContextMaxBytes != 8192 {
		t.Errorf("context bounds mismatch: pages=%d bytes=%d", cfg.ContextMaxPages, cfg.ContextMaxBytes)
	}

	// Invalid issue_pattern regex must be rejected.
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte("issue_pattern = \"[invalid\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(dir); err == nil {
		t.Error("invalid issue_pattern regex should fail Load")
	}
}

func TestLoadToolsArray(t *testing.T) {
	t.Run("single-line with alias and dedup", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".wikirc"),
			[]byte("wiki_dir = \"wiki\"\ntools = [\"gemini\", \"claude\", \"antigravity\"]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(dir)
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		want := []string{"antigravity", "claude"}
		if len(cfg.Tools) != len(want) || cfg.Tools[0] != want[0] || cfg.Tools[1] != want[1] {
			t.Errorf("cfg.Tools = %v, want %v", cfg.Tools, want)
		}
	})

	t.Run("multi-line", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".wikirc"),
			[]byte("tools = [\n  \"copilot\",\n  \"pi\",\n]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cfg, err := Load(dir)
		if err != nil {
			t.Fatalf("Load failed: %v", err)
		}
		want := []string{"copilot", "pi"}
		if len(cfg.Tools) != len(want) || cfg.Tools[0] != want[0] || cfg.Tools[1] != want[1] {
			t.Errorf("cfg.Tools = %v, want %v", cfg.Tools, want)
		}
	})

	t.Run("rejects unknown tool", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".wikirc"),
			[]byte("tools = [\"antigravity\", \"bogus\"]\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(dir); err == nil {
			t.Error("expected error for unknown tool in .wikirc")
		}
	})
}

func TestStrictNumericParsing(t *testing.T) {
	// Garbage must fall back — not become a digit-salad value.
	for _, in := range []string{"1.5", "12x", "abc"} {
		if got := parseInt(in, 10); got != 10 {
			t.Errorf("parseInt(%q) = %d, want fallback 10", in, got)
		}
	}
	if got := parseInt(" 7 ", 10); got != 7 {
		t.Errorf("parseInt(\" 7 \") = %d, want 7", got)
	}
	// Negativity enforcement lives in ParsePositiveInt, not parseInt.
	if got := ParsePositiveInt("-3", 10); got != 10 {
		t.Errorf("ParsePositiveInt(\"-3\", 10) = %d, want fallback 10", got)
	}
	for _, in := range []string{"0.7x", "1.5", "abc"} {
		if got := parseFloat(in, 0.5); got != 0.5 {
			t.Errorf("parseFloat(%q) = %v, want fallback 0.5", in, got)
		}
	}
}

func TestLoadRejectsOptionLikeDefaultDiff(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".wikirc"), []byte("default_diff = \"--output=../victim.txt\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Load(dir)
	if err == nil || !strings.Contains(err.Error(), "invalid default_diff") {
		t.Errorf("Load error = %v, want invalid default_diff", err)
	}
}
