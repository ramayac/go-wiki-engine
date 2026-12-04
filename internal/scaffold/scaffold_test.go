package scaffold

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInit(t *testing.T) {
	dest := t.TempDir()
	err := Init(dest, "wiki")
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	required := []string{
		"wiki/README.md",
		"wiki/index.md",
		"wiki/prologue/log.md",
		"wiki/prologue/schema.md",
		"wiki/prologue/phases.md",
		"wiki/prologue/repo-map.md",
		"wiki/operations/ingest.md",
		"wiki/operations/query.md",
		"wiki/operations/lint.md",
	}
	for _, f := range required {
		p := filepath.Join(dest, f)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Errorf("missing scaffold file: %s", f)
		}
	}

	prompts := []string{
		".github/prompts/wiki-ingest.prompt.md",
		".github/prompts/wiki-query.prompt.md",
		".github/prompts/wiki-upgrade.prompt.md",
		".github/prompts/wiki-seed.prompt.md",
		".github/prompts/wiki-plan.prompt.md",
		".github/prompts/wiki-save.prompt.md",
		".github/instructions/wiki-maintainer.instructions.md",
	}
	for _, f := range prompts {
		p := filepath.Join(dest, f)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Errorf("missing scaffold file: %s", f)
		}
	}

	for _, w := range promptWorkflows {
		p := filepath.Join(dest, ".agents", "skills", "wiki-"+w, "SKILL.md")
		data, err := os.ReadFile(p)
		if err != nil {
			t.Errorf("missing Antigravity skill %s: %v", p, err)
			continue
		}
		text := string(data)
		for _, want := range []string{
			"name: wiki-" + w,
			"../../../.wiki-instructions/wiki-maintainer.md",
			"../../../.wiki-instructions/" + w + ".md",
		} {
			if !strings.Contains(text, want) {
				t.Errorf(".agents/skills/wiki-%s/SKILL.md missing %q", w, want)
			}
		}
	}

	if _, err := os.Stat(filepath.Join(dest, ".wikirc")); os.IsNotExist(err) {
		t.Error("missing .wikirc")
	}

	assertPromptSymlinks(t, dest)
}

// newWorkflows are the prompts that the governance-parity work added.
var newWorkflows = []string{"seed", "plan", "save"}

func TestInitCreatesNewWorkflowsInAllToolLayers(t *testing.T) {
	dest := t.TempDir()
	if err := Init(dest, "wiki"); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	for _, w := range newWorkflows {
		canonical := filepath.Join(dest, ".wiki-instructions", w+".md")
		data, err := os.ReadFile(canonical)
		if err != nil {
			t.Fatalf("missing canonical prompt %s: %v", w, err)
		}
		if !strings.Contains(string(data), `name: "Wiki `) || !strings.Contains(string(data), `agent: "agent"`) {
			t.Errorf("%s.md lacks the shared front matter", w)
		}
		for _, link := range []string{
			".claude/commands/wiki-" + w + ".md",
			".github/prompts/wiki-" + w + ".prompt.md",
		} {
			p := filepath.Join(dest, link)
			got, err := os.ReadFile(p)
			if err != nil {
				t.Errorf("missing %s: %v", link, err)
				continue
			}
			if string(got) != string(data) {
				t.Errorf("%s does not match .wiki-instructions/%s.md", link, w)
			}
			if runtime.GOOS != "windows" {
				if fi, err := os.Lstat(p); err != nil || fi.Mode()&os.ModeSymlink == 0 {
					t.Errorf("%s should be a symlink", link)
				}
			}
		}
	}
	skill, err := os.ReadFile(filepath.Join(dest, ".pi", "skills", "wiki", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/wiki-seed", "/wiki-save", "/wiki-plan", "health", "vocabulary.yaml"} {
		if !strings.Contains(string(skill), want) {
			t.Errorf("pi skill does not mention %q", want)
		}
	}
}

func TestSyncPromptsNewWorkflowsIdempotent(t *testing.T) {
	dest := t.TempDir()
	if _, _, err := SyncPrompts(dest); err != nil {
		t.Fatal(err)
	}
	snapshot := func() map[string]string {
		out := map[string]string{}
		_ = filepath.Walk(dest, func(p string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return err
			}
			data, rerr := os.ReadFile(p)
			if rerr != nil {
				return rerr
			}
			rel, _ := filepath.Rel(dest, p)
			out[rel] = string(data)
			return nil
		})
		return out
	}
	first := snapshot()
	for _, w := range newWorkflows {
		if _, ok := first[filepath.Join(".claude", "commands", "wiki-"+w+".md")]; !ok {
			t.Fatalf("sync-prompts did not create the %s command", w)
		}
	}
	if _, removed, err := SyncPrompts(dest); err != nil || len(removed) != 0 {
		t.Fatalf("second SyncPrompts: err=%v removed=%v", err, removed)
	}
	second := snapshot()
	if len(first) != len(second) {
		t.Fatalf("file count changed on second sync: %d vs %d", len(first), len(second))
	}
	for k, v := range first {
		if second[k] != v {
			t.Errorf("%s changed on second sync", k)
		}
	}
	if len(second) > 0 {
		if _, err := os.Lstat(filepath.Join(dest, ".gitignore")); !os.IsNotExist(err) {
			t.Error("sync-prompts must not create .gitignore")
		}
	}
}

func TestInitAddsHandoffDirToWikircIgnore(t *testing.T) {
	dest := t.TempDir()
	if err := Init(dest, "wiki"); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dest, ".wikirc"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `".wiki-engine/"`) {
		t.Errorf("scaffold .wikirc ignore list lacks .wiki-engine/:\n%s", data)
	}
}

func TestInitGitignoreHandoffEntry(t *testing.T) {
	gitignore := func(dest string) string {
		data, err := os.ReadFile(filepath.Join(dest, ".gitignore"))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	t.Run("never creates a gitignore", func(t *testing.T) {
		dest := t.TempDir()
		if err := Init(dest, "wiki"); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(filepath.Join(dest, ".gitignore")); !os.IsNotExist(err) {
			t.Errorf(".gitignore should not exist, stat err = %v", err)
		}
	})

	t.Run("appends once and keeps user lines", func(t *testing.T) {
		dest := t.TempDir()
		if err := os.WriteFile(filepath.Join(dest, ".gitignore"), []byte("bin/\n*.log"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := Init(dest, "wiki"); err != nil {
			t.Fatal(err)
		}
		if err := Init(dest, "wiki"); err != nil {
			t.Fatal(err)
		}
		if got := gitignore(dest); got != "bin/\n*.log\n.wiki-engine/\n" {
			t.Errorf(".gitignore = %q", got)
		}
	})

	t.Run("respects an existing entry", func(t *testing.T) {
		for _, entry := range []string{".wiki-engine", ".wiki-engine/", "/.wiki-engine/"} {
			dest := t.TempDir()
			want := "bin/\n" + entry + "\n"
			if err := os.WriteFile(filepath.Join(dest, ".gitignore"), []byte(want), 0o644); err != nil {
				t.Fatal(err)
			}
			res, err := Reconcile(dest, ReconcileOptions{WikiDir: "wiki"})
			if err != nil {
				t.Fatal(err)
			}
			if got := gitignore(dest); got != want {
				t.Errorf("entry %q: .gitignore changed to %q", entry, got)
			}
			for _, u := range res.Updated {
				if u == ".gitignore" {
					t.Errorf("entry %q: .gitignore reported as updated", entry)
				}
			}
		}
	})

	t.Run("refuses a symlink that leaves the repo", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need privileges on windows")
		}
		dest, outside := t.TempDir(), t.TempDir()
		target := filepath.Join(outside, "ignore")
		if err := os.WriteFile(target, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, filepath.Join(dest, ".gitignore")); err != nil {
			t.Fatal(err)
		}
		if err := Init(dest, "wiki"); err == nil {
			t.Error("Init should refuse to write through a .gitignore symlink that leaves the repo")
		}
		if data, _ := os.ReadFile(target); string(data) != "x\n" {
			t.Errorf("outside file was modified: %q", data)
		}
	})
}

func TestInitReconcilesIdempotently(t *testing.T) {
	dest := t.TempDir()
	if err := Init(dest, "wiki"); err != nil {
		t.Fatalf("first Init failed: %v", err)
	}

	// Simulate user edits to index.md, log.md, a custom page, .wikirc, and AGENTS.md.
	customIndex := "---\nid: index\nlifecycle: current\ndescription: Custom Index\n---\n# Custom Index\n"
	if err := os.WriteFile(filepath.Join(dest, "wiki", "index.md"), []byte(customIndex), 0o644); err != nil {
		t.Fatal(err)
	}
	customPage := "---\nid: custom\nlifecycle: current\ndescription: Custom\n---\n# Custom\n"
	if err := os.WriteFile(filepath.Join(dest, "wiki", "custom.md"), []byte(customPage), 0o644); err != nil {
		t.Fatal(err)
	}
	// Simulate prompt drift.
	promptPath := filepath.Join(dest, ".wiki-instructions", "ingest.md")
	if err := os.WriteFile(promptPath, []byte("drifted prompt"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Re-running init reconciles prompts without overwriting user content.
	res, err := Reconcile(dest, ReconcileOptions{WikiDir: "wiki"})
	if err != nil {
		t.Fatalf("second Reconcile failed: %v", err)
	}
	if res.Mode != "reconcile" {
		t.Errorf("Mode = %q, want reconcile", res.Mode)
	}
	gotIndex, _ := os.ReadFile(filepath.Join(dest, "wiki", "index.md"))
	if string(gotIndex) != customIndex {
		t.Errorf("reconcile overwrote user index.md:\n%s", gotIndex)
	}
	gotCustom, _ := os.ReadFile(filepath.Join(dest, "wiki", "custom.md"))
	if string(gotCustom) != customPage {
		t.Errorf("reconcile overwrote user custom.md:\n%s", gotCustom)
	}
	gotPrompt, _ := os.ReadFile(promptPath)
	if string(gotPrompt) == "drifted prompt" {
		t.Error("reconcile did not repair drifted prompt")
	}
}

func TestInitRefusesNonDirTarget(t *testing.T) {
	dest := t.TempDir()
	if err := os.WriteFile(filepath.Join(dest, "wiki"), []byte("file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := Init(dest, "wiki"); err == nil {
		t.Error("Init should fail when wiki target is an existing regular file")
	}
}

func TestInitRenameAndRefuseExistingDest(t *testing.T) {
	dest := t.TempDir()
	if err := Init(dest, "wiki"); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dest, "wiki", "custom.md"), []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}

	// Rename wiki -> docs.
	res, err := Reconcile(dest, ReconcileOptions{RenameTo: "docs"})
	if err != nil {
		t.Fatalf("Rename failed: %v", err)
	}
	if res.Mode != "rename" || res.RenamedFrom != "wiki" || res.WikiDir != "docs" {
		t.Errorf("unexpected rename result: %+v", res)
	}
	if _, err := os.Stat(filepath.Join(dest, "docs", "custom.md")); err != nil {
		t.Errorf("custom page missing after rename: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "wiki")); !os.IsNotExist(err) {
		t.Error("old wiki/ directory still exists after rename")
	}
	rcData, _ := os.ReadFile(filepath.Join(dest, ".wikirc"))
	if !strings.Contains(string(rcData), `wiki_dir = "docs"`) || !strings.Contains(string(rcData), `"docs/"`) {
		t.Errorf(".wikirc not updated on rename:\n%s", rcData)
	}
	agentsData, _ := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if !strings.Contains(string(agentsData), "docs/index.md") {
		t.Errorf("AGENTS.md shim not updated on rename:\n%s", agentsData)
	}

	// Refuse rename when destination already exists.
	if err := os.MkdirAll(filepath.Join(dest, "knowledge"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Reconcile(dest, ReconcileOptions{RenameTo: "knowledge"}); err == nil {
		t.Error("Rename should refuse when destination directory already exists")
	}
}

func TestInitPreservesExistingWikirc(t *testing.T) {
	dest := t.TempDir()
	custom := []byte("wiki_dir = \"custom\"\nlog_lines = 42\n")
	if err := os.WriteFile(filepath.Join(dest, ".wikirc"), custom, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Init(dest, "custom"); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, ".wikirc"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "log_lines = 42") {
		t.Errorf(".wikirc user setting lost on Init:\n%s", data)
	}
}

func TestInitCustomDir(t *testing.T) {
	dest := t.TempDir()
	err := Init(dest, "docs")
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dest, "docs", "index.md")); os.IsNotExist(err) {
		t.Error("missing docs/index.md")
	}
	data, err := os.ReadFile(filepath.Join(dest, ".wikirc"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `wiki_dir = "docs"`) || !strings.Contains(string(data), `"docs/"`) {
		t.Errorf(".wikirc did not remap to docs:\n%s", data)
	}
}

func TestInitPreservesUserShimsAndAppendsFencedPointer(t *testing.T) {
	dest := t.TempDir()
	custom := "# My custom agents instructions\n\nDo not lose this line.\n"
	if err := os.WriteFile(filepath.Join(dest, "AGENTS.md"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := Init(dest, "wiki"); err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "Do not lose this line.") {
		t.Errorf("Init lost user content in AGENTS.md:\n%s", text)
	}
	if !strings.Contains(text, shimStartMarker) || !strings.Contains(text, "wiki/index.md") {
		t.Errorf("Init did not append fenced wiki pointer to AGENTS.md:\n%s", text)
	}

	// Second init must be idempotent (no duplicate fenced block).
	if err := Init(dest, "wiki"); err != nil {
		t.Fatalf("second Init failed: %v", err)
	}
	data2, _ := os.ReadFile(filepath.Join(dest, "AGENTS.md"))
	if strings.Count(string(data2), shimStartMarker) != 1 {
		t.Errorf("second Init duplicated fenced block in AGENTS.md:\n%s", data2)
	}
}

func TestSyncPrompts(t *testing.T) {
	dest := t.TempDir()
	updated, _, err := SyncPrompts(dest)
	if err != nil {
		t.Fatalf("SyncPrompts failed: %v", err)
	}
	if len(updated) == 0 {
		t.Fatal("SyncPrompts returned no updated files")
	}
	for _, f := range []string{
		".wiki-instructions/ingest.md",
		".wiki-instructions/wiki-maintainer.md",
		".github/prompts/wiki-ingest.prompt.md",
		".claude/commands/wiki-ingest.md",
		".pi/skills/wiki/SKILL.md",
		".agents/skills/wiki-ingest/SKILL.md",
		".agents/skills/wiki-query/SKILL.md",
		".agents/skills/wiki-seed/SKILL.md",
		".agents/skills/wiki-save/SKILL.md",
		".agents/skills/wiki-plan/SKILL.md",
		".agents/skills/wiki-upgrade/SKILL.md",
		"AGENTS.md",
		"CLAUDE.md",
	} {
		if _, err := os.Stat(filepath.Join(dest, f)); os.IsNotExist(err) {
			t.Errorf("SyncPrompts missing %s", f)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "wiki")); !os.IsNotExist(err) {
		t.Error("SyncPrompts should not create wiki/")
	}
	assertPromptSymlinks(t, dest)
}

func TestSyncPromptsPreservesExistingShimsAndUserFiles(t *testing.T) {
	dest := t.TempDir()
	custom := "# My custom Claude instructions\n"
	if err := os.WriteFile(filepath.Join(dest, "CLAUDE.md"), []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := SyncPrompts(dest); err != nil {
		t.Fatalf("SyncPrompts failed: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(dest, "CLAUDE.md"))
	if string(data) != custom {
		t.Errorf("SyncPrompts modified custom CLAUDE.md:\n%s", data)
	}

	userFile := filepath.Join(dest, ".claude", "commands", "review.md")
	if err := os.WriteFile(userFile, []byte("user"), 0o644); err != nil {
		t.Fatal(err)
	}
	retired := filepath.Join(dest, ".wiki-instructions", "migrate-shims.md")
	if err := os.WriteFile(retired, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, removed, err := SyncPrompts(dest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(userFile); err != nil {
		t.Error("SyncPrompts deleted user-owned file")
	}
	if _, err := os.Stat(retired); !os.IsNotExist(err) {
		t.Error("SyncPrompts did not remove retired file")
	}
	if len(removed) == 0 {
		t.Error("expected removed list to report retired file")
	}
}

func TestInitRejectsUnsafeWikiDirs(t *testing.T) {
	dest := t.TempDir()
	for _, bad := range []string{"", ".", "..", "../escape", "../../escape", "/absolute/path", "docs/wiki", `docs\wiki`, ".git", ".github"} {
		if err := Init(dest, bad); err == nil {
			t.Errorf("Init with wiki dir %q should fail, got nil error", bad)
		}
	}
}

func assertPromptSymlinks(t *testing.T, dest string) {
	if runtime.GOOS == "windows" {
		return
	}
	for _, f := range []string{
		".github/prompts/wiki-ingest.prompt.md",
		".github/prompts/wiki-query.prompt.md",
		".claude/commands/wiki-upgrade.md",
		".github/instructions/wiki-maintainer.instructions.md",
	} {
		p := filepath.Join(dest, f)
		fi, err := os.Lstat(p)
		if err != nil {
			t.Errorf("missing %s: %v", f, err)
			continue
		}
		if fi.Mode()&os.ModeSymlink == 0 {
			t.Errorf("%s should be a symlink, got mode %s", f, fi.Mode())
		}
	}
}

func TestInitCreatesVocabularyAndPreservesEdits(t *testing.T) {
	dest := t.TempDir()
	if err := Init(dest, "wiki"); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	path := filepath.Join(dest, "wiki", "vocabulary.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("init must create vocabulary.yaml: %v", err)
	}
	if !strings.Contains(string(data), "free-form") || !strings.Contains(string(data), "wiki-engine lint") {
		t.Errorf("scaffold header missing the free-form explanation:\n%s", data)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" && !strings.HasPrefix(trimmed, "#") {
			t.Errorf("scaffold vocabulary.yaml must hold only comments, got %q", line)
		}
	}

	edited := "concerns:\n  - testing\n"
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Reconcile(dest, ReconcileOptions{})
	if err != nil {
		t.Fatalf("Reconcile failed: %v", err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != edited {
		t.Errorf("re-running init overwrote the user vocabulary:\n%s", got)
	}
	preserved := false
	for _, p := range res.Preserved {
		preserved = preserved || p == "wiki/vocabulary.yaml"
	}
	if !preserved {
		t.Errorf("vocabulary.yaml not reported as preserved: %v", res.Preserved)
	}
}

func TestInitCreatesVocabularyInCustomDirAndRenameCarriesIt(t *testing.T) {
	dest := t.TempDir()
	if err := Init(dest, "docs"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "docs", "vocabulary.yaml")); err != nil {
		t.Fatalf("vocabulary.yaml missing in custom wiki dir: %v", err)
	}
	edited := "areas:\n  - api\n"
	if err := os.WriteFile(filepath.Join(dest, "docs", "vocabulary.yaml"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Reconcile(dest, ReconcileOptions{RenameTo: "knowledge"}); err != nil {
		t.Fatalf("rename failed: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dest, "knowledge", "vocabulary.yaml"))
	if err != nil || string(got) != edited {
		t.Errorf("rename must carry the vocabulary unchanged: %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dest, "docs")); !os.IsNotExist(err) {
		t.Error("old directory still exists after rename")
	}
}

func TestInitRefusesVocabularySymlinkOutsideRepo(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dest := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dest, "wiki"), 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "outside.yaml") // does not exist: dangling link
	if err := os.Symlink(outside, filepath.Join(dest, "wiki", "vocabulary.yaml")); err != nil {
		t.Fatal(err)
	}
	if err := Init(dest, "wiki"); err == nil {
		t.Fatal("init must refuse a vocabulary.yaml symlink that leaves the repo")
	}
	if _, err := os.Lstat(outside); !os.IsNotExist(err) {
		t.Error("init wrote through the symlink")
	}
}
