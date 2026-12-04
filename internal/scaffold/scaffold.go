// Package scaffold handles `wiki-engine init`, idempotent reconciliation,
// wiki directory rename, and `wiki-engine sync-prompts`.
package scaffold

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ramayac/go-wiki-engine/internal/paths"
)

//go:embed all:files
var files embed.FS

// shimFiles are root-level agent entrypoint files managed via versioned fenced blocks.
var shimFiles = []string{"AGENTS.md", "CLAUDE.md"}

const (
	shimStartMarker = "<!-- wiki-engine:shim:v2 -->"
	shimEndMarker   = "<!-- /wiki-engine:shim -->"
)

var (
	wikiDirAssignRe   = regexp.MustCompile(`(?m)^wiki_dir\s*=\s*"[^"]*"`)
	ignoreWikiEntryRe = regexp.MustCompile(`(?m)^\s*"wiki/"`)
	ignoreBlockRe     = regexp.MustCompile(`(?ms)(ignore\s*=\s*\[)(.*?)(\])`)
	fencedShimRe      = regexp.MustCompile(`(?ms)<!-- wiki-engine:shim:v\d+ -->.*?<!-- /wiki-engine:shim -->`)
)

// promptWorkflows are the canonical workflow files in .wiki-instructions/ that
// are symlinked into the tool-specific directories.
var promptWorkflows = []string{"ingest", "plan", "query", "save", "seed", "upgrade"}

// toolDirLinks maps destination-relative paths to symlink targets relative to
// the directory containing the link.
var toolDirLinks = buildToolDirLinks()

func buildToolDirLinks() map[string]string {
	links := map[string]string{
		".github/instructions/wiki-maintainer.instructions.md": "../../.wiki-instructions/wiki-maintainer.md",
	}
	for _, w := range promptWorkflows {
		target := "../../.wiki-instructions/" + w + ".md"
		links[".github/prompts/wiki-"+w+".prompt.md"] = target
		links[".claude/commands/wiki-"+w+".md"] = target
	}
	return links
}

// skillDir is the engine-managed benchmark skill. Its files are refreshed by
// sync-prompts, except the user-owned ones.
const skillDir = ".claude/skills/wiki-benchmark"

// userOwnedFiles are files inside a managed directory that the engine creates
// when missing and never touches again. Paths are relative to the repo root.
var userOwnedFiles = map[string]bool{
	skillDir + "/questions.md": true,
}

// warnOut receives one-line notices such as backups. Tests replace it.
var warnOut io.Writer = os.Stderr

// guardWrite refuses to touch target when its real location is outside root.
// It resolves symlinks on the deepest existing ancestor of target, so a
// symlinked managed directory or file that leaves the repo is an error.
func guardWrite(root, target string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if err := paths.CheckSymlinkContainment(absRoot, absTarget); err != nil {
		rel, rerr := filepath.Rel(absRoot, absTarget)
		if rerr != nil {
			rel = target
		}
		return fmt.Errorf("refusing to write %s: %w", filepath.ToSlash(rel), err)
	}
	return nil
}

// backupFile copies data to the first free name in <dest>.bak, <dest>.bak.1, ...
// and never overwrites an existing backup.
func backupFile(dest string, data []byte) (string, error) {
	for i := 0; ; i++ {
		name := dest + ".bak"
		if i > 0 {
			name = fmt.Sprintf("%s.bak.%d", dest, i)
		}
		f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return "", err
		}
		_, werr := f.Write(data)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		return name, werr
	}
}

// writeScaffoldFile writes one managed file under root. A symlink already at
// dest is replaced, never followed. A hand-edited regular file that is about
// to become a tool-directory symlink is copied to a .bak file first.
func writeScaffoldFile(root, dest, rel string, data []byte) error {
	if err := guardWrite(root, filepath.Dir(dest)); err != nil {
		return err
	}
	info, lerr := os.Lstat(dest)
	if lerr == nil && info.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(dest); err != nil {
			return err
		}
	}
	target, isLink := toolDirLinks[rel]
	if !isLink {
		if strings.HasPrefix(rel, skillDir+"/") {
			if err := backupIfEdited(dest, rel, data); err != nil {
				return err
			}
		}
		return writeManagedFile(dest, rel, data)
	}
	if err := backupIfEdited(dest, rel, data); err != nil {
		return err
	}
	if err := os.Remove(dest); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Symlink(target, dest); err == nil {
		return nil
	}
	return writeManagedFile(dest, rel, data)
}

// backupIfEdited copies a regular file at dest to a .bak file when its bytes
// differ from data. A missing file or a symlink needs no backup.
func backupIfEdited(dest, rel string, data []byte) error {
	info, err := os.Lstat(dest)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	existing, err := os.ReadFile(dest)
	if err != nil {
		return err
	}
	if bytes.Equal(existing, data) {
		return nil
	}
	bak, err := backupFile(dest, existing)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(warnOut, "backed up edited %s to %s\n", rel, filepath.ToSlash(filepath.Base(bak)))
	return nil
}

// writeManagedFile writes data to dest. Shell scripts get mode 0755, because
// the embedded files keep no mode bits. os.WriteFile keeps the mode of an
// existing file, so the chmod also repairs a script that lost its executable bit.
func writeManagedFile(dest, rel string, data []byte) error {
	mode := os.FileMode(0o644)
	if strings.HasSuffix(rel, ".sh") {
		mode = 0o755
	}
	if err := os.WriteFile(dest, data, mode); err != nil {
		return err
	}
	if mode != 0o644 {
		return os.Chmod(dest, mode)
	}
	return nil
}

func renderShimBlock(name, wikiDir string) string {
	return renderShimBlockForTools(name, wikiDir, AllTools())
}

func renderShimBlockForTools(name, wikiDir string, tools []string) string {
	heading := "# AI Agent Instructions"
	if name == "CLAUDE.md" {
		heading = "# Claude Instructions"
	}
	var refs []string
	if slices.Contains(tools, "copilot") {
		refs = append(refs, "`.github/prompts/` (GitHub Copilot)")
	}
	if slices.Contains(tools, "claude") {
		refs = append(refs, "`.claude/commands/` (Claude Code)")
	}
	if slices.Contains(tools, "antigravity") {
		refs = append(refs, "`.agents/skills/` (Antigravity)")
	}
	if slices.Contains(tools, "pi") && len(refs) == 0 {
		refs = append(refs, "`.pi/skills/wiki/` (pi.dev)")
	}
	if len(refs) == 0 {
		refs = append(refs, "`.wiki-instructions/`")
	}
	var workflowList string
	switch len(refs) {
	case 1:
		workflowList = refs[0]
	case 2:
		workflowList = refs[0] + " or " + refs[1]
	default:
		workflowList = strings.Join(refs[:len(refs)-1], ", ") + ", or " + refs[len(refs)-1]
	}
	return fmt.Sprintf(`%s
%s

This project uses a structured wiki for all documentation and agent context.

Start here: **[%s/index.md](%s/index.md)**

The wiki covers architecture, conventions, active phases, and the project change log.
To update or query the wiki, use the tool-specific workflows in
%s.
%s`, shimStartMarker, heading, wikiDir, wikiDir, workflowList, shimEndMarker)
}

// isPristineLegacyShim reports whether data matches the unedited v1 scaffold shim.
func isPristineLegacyShim(name string, data []byte) bool {
	embedded, err := files.ReadFile("files/" + name)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(data)) == strings.TrimSpace(string(embedded))
}

// reconcileShims ensures AGENTS.md and CLAUDE.md contain a pointer to wikiDir
// while preserving any user-authored content:
//   - Absent: write pristine generated shim with versioned marker.
//   - Pristine v1 shim: refresh to versioned v2 shim.
//   - Contains versioned marker block: refresh ONLY the fenced block, preserving surrounding user edits.
//   - Existing user-authored file without marker: append fenced pointer block (unless it already references wikiDir/index.md).
func reconcileShims(destDir, wikiDir string, appendToUser bool, tools []string) (updated []string, preserved []string, err error) {
	for _, name := range shimFilesForTools(tools) {
		dest := filepath.Join(destDir, name)
		block := renderShimBlockForTools(name, wikiDir, tools)
		if err := guardWrite(destDir, dest); err != nil {
			return updated, preserved, err
		}

		existing, rerr := os.ReadFile(dest)
		if os.IsNotExist(rerr) {
			if err := os.WriteFile(dest, []byte(block+"\n"), 0o644); err != nil {
				return updated, preserved, err
			}
			updated = append(updated, name)
			continue
		}
		if rerr != nil {
			return updated, preserved, rerr
		}

		text := string(existing)
		switch {
		case fencedShimRe.MatchString(text):
			// Update only the fenced wiki-engine block; keep any user content outside untouched.
			replaced := fencedShimRe.ReplaceAllLiteralString(text, block)
			if replaced != text {
				if err := os.WriteFile(dest, []byte(replaced), 0o644); err != nil {
					return updated, preserved, err
				}
				updated = append(updated, name)
			} else {
				preserved = append(preserved, name)
			}
		case isPristineLegacyShim(name, existing):
			if err := os.WriteFile(dest, []byte(block+"\n"), 0o644); err != nil {
				return updated, preserved, err
			}
			updated = append(updated, name)
		default:
			preserved = append(preserved, name)
			if appendToUser && !strings.Contains(text, wikiDir+"/index.md") {
				sep := "\n\n"
				if strings.HasSuffix(text, "\n\n") {
					sep = ""
				} else if strings.HasSuffix(text, "\n") {
					sep = "\n"
				}
				appended := text + sep + block + "\n"
				if err := os.WriteFile(dest, []byte(appended), 0o644); err != nil {
					return updated, preserved, err
				}
				updated = append(updated, name)
			}
		}
	}
	return updated, preserved, nil
}

// Init scaffolds a new wiki or idempotently reconciles an existing managed wiki
// in destDir. Existing user pages, index, log, .wikirc values, and user-authored
// AGENTS.md/CLAUDE.md content are preserved.
func Init(destDir, wikiDir string) error {
	if err := paths.ValidateWikiDir(wikiDir); err != nil {
		return err
	}
	_, err := Reconcile(destDir, ReconcileOptions{WikiDir: wikiDir})
	return err
}

// SyncPrompts overwrites the configured prompt and skill layers in destDir
// with the current embedded versions. It honors `tools` in `.wikirc` when set,
// or syncs all tool layers otherwise. It creates the user-owned questions.md
// when missing and never overwrites it. It does not touch wiki/ content or .wikirc.
func SyncPrompts(destDir string) (updated, removed []string, err error) {
	updated, removed, _, _, err = SyncPromptsWithTools(destDir, "")
	return updated, removed, err
}

// SyncPromptsWithTools syncs the prompt and skill layers for the tools named
// by toolsSpec (or .wikirc / all when empty). It returns the updated files,
// removed files, resolved tool list, and any auto-detection reasons.
func SyncPromptsWithTools(destDir, toolsSpec string) (updated, removed, tools, detected []string, err error) {
	tools, detected, _, err = resolveTools(destDir, toolsSpec)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	prefixes := syncPrefixesForTools(tools)
	for _, prefix := range prefixes {
		err := syncEmbeddedDir(destDir, prefix, &updated)
		if err != nil {
			return updated, removed, tools, detected, err
		}
	}

	cleanOrphanedFiles(destDir, prefixes, &removed)

	// In sync-prompts, create missing shims and refresh fenced/pristine shims
	// without appending to custom user-edited shims (preserving exact backward compat).
	wikiDir := detectWikiDir(destDir, "wiki")
	shims, _, err := reconcileShims(destDir, wikiDir, false, tools)
	updated = append(updated, shims...)
	return updated, removed, tools, detected, err
}

// retiredManagedFiles are files earlier releases shipped in the sync
// directories that the current embed no longer has. Paths are relative to the
// repo root, with forward slashes. The value lists the SHA-256 of every
// version this repo shipped at that path (see shippedDigests).
//
// A regular file whose bytes match a digest is deleted. A regular file with
// other bytes is backed up first. An empty list means the engine deletes the
// file as it is. A symlink into .wiki-instructions/ is deleted. The engine
// removes no other file.
var retiredManagedFiles = buildRetiredManagedFiles()

func buildRetiredManagedFiles() map[string][]string {
	retired := map[string][]string{
		".claude/commands/wiki-migrate-shims.md":       nil,
		".github/prompts/wiki-migrate-shims.prompt.md": nil,
		".wiki-instructions/migrate-shims.md":          nil,
		".wiki-instructions/summarize.md":              nil,
	}
	for name, digests := range shippedDigests {
		retired[".wiki-instructions/"+name+".md"] = digests
		retired[".claude/commands/wiki-"+name+".md"] = digests
		retired[".github/prompts/wiki-"+name+".prompt.md"] = digests
	}
	return retired
}

// isEngineOwned reports whether the engine may delete path as it is. It owns a
// retired file without digests, and a symlink that points into
// .wiki-instructions/ (its own tool links).
func isEngineOwned(destDir, path, rel string, info os.FileInfo) bool {
	if digests, ok := retiredManagedFiles[rel]; ok && len(digests) == 0 {
		return true
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return false
	}
	link, err := os.Readlink(path)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(link) {
		link = filepath.Join(filepath.Dir(path), link)
	}
	inRel, err := filepath.Rel(filepath.Join(destDir, ".wiki-instructions"), link)
	return err == nil && inRel != "." && inRel != ".." && !strings.HasPrefix(inRel, ".."+string(filepath.Separator))
}

// retireRegular deletes a retired regular file. It copies the file to a .bak
// file first unless its bytes match a digest the engine shipped. It reports
// whether it deleted the file.
func retireRegular(destDir, path, rel string, digests []string) bool {
	if guardWrite(destDir, path) != nil {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	sum := sha256.Sum256(data)
	if !slices.Contains(digests, hex.EncodeToString(sum[:])) {
		bak, err := backupFile(path, data)
		if err != nil {
			return false
		}
		_, _ = fmt.Fprintf(warnOut, "backed up edited retired %s to %s\n", rel, filepath.ToSlash(filepath.Base(bak)))
	}
	return os.Remove(path) == nil
}

func cleanOrphanedFiles(destDir string, embedPrefixes []string, cleaned *[]string) {
	known := make(map[string]bool)
	for _, prefix := range embedPrefixes {
		_ = fs.WalkDir(files, prefix, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, _ := filepath.Rel("files", path)
			known[filepath.ToSlash(rel)] = true
			return nil
		})
	}

	for _, prefix := range embedPrefixes {
		relRoot, _ := filepath.Rel("files", prefix)
		walkRoot := filepath.Join(destDir, relRoot)
		if guardWrite(destDir, walkRoot) != nil {
			continue
		}
		_ = filepath.Walk(walkRoot, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(destDir, path)
			relSlash := filepath.ToSlash(rel)
			if known[relSlash] {
				return nil
			}
			if digests, ok := retiredManagedFiles[relSlash]; ok && len(digests) > 0 && info.Mode().IsRegular() {
				if retireRegular(destDir, path, relSlash, digests) {
					*cleaned = append(*cleaned, relSlash)
				}
				return nil
			}
			if !isEngineOwned(destDir, path, relSlash, info) {
				return nil
			}
			if err := os.Remove(path); err == nil {
				*cleaned = append(*cleaned, relSlash)
			}
			return nil
		})
	}
}

func syncEmbeddedDir(destDir, embedRoot string, updated *[]string) error {
	return fs.WalkDir(files, embedRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			rel, _ := filepath.Rel("files", path)
			rel = filepath.ToSlash(rel)
			if rel == "files" || rel == "." {
				return nil
			}
			dir := filepath.Join(destDir, filepath.FromSlash(rel))
			if err := guardWrite(destDir, dir); err != nil {
				return err
			}
			return os.MkdirAll(dir, 0o755)
		}

		rel, _ := filepath.Rel("files", path)
		rel = filepath.ToSlash(rel)
		dest := filepath.Join(destDir, filepath.FromSlash(rel))

		data, err := files.ReadFile(path)
		if err != nil {
			return err
		}

		if err := guardWrite(destDir, filepath.Dir(dest)); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if userOwnedFiles[rel] {
			if _, err := os.Lstat(dest); err == nil {
				return nil
			}
		}
		if err := writeScaffoldFile(destDir, dest, rel, data); err != nil {
			return err
		}
		*updated = append(*updated, rel)
		return nil
	})
}
