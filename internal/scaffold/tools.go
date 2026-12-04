package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ramayac/go-wiki-engine/internal/config"
)

// canonicalTools defines the supported AI tool harnesses in deterministic order.
var canonicalTools = []string{"antigravity", "claude", "copilot", "pi"}

var toolsBlockRe = regexp.MustCompile(`(?ms)^tools\s*=\s*\[.*?\]`)

// AllTools returns a copy of all supported tool names in canonical order.
func AllTools() []string {
	out := make([]string, len(canonicalTools))
	copy(out, canonicalTools)
	return out
}

// ParseToolsSpec parses a CLI --tools value ("auto", "all", or a comma-separated
// list of tool names such as "antigravity,claude").
func ParseToolsSpec(spec string) (tools []string, isAuto bool, err error) {
	trimmed := strings.TrimSpace(spec)
	if trimmed == "" {
		return nil, false, fmt.Errorf("empty --tools value (expected auto, all, or comma-separated: antigravity, claude, copilot, pi)")
	}
	parts := strings.Split(trimmed, ",")
	seen := make(map[string]bool, len(parts))
	for _, raw := range parts {
		p := strings.ToLower(strings.TrimSpace(raw))
		if p == "" {
			return nil, false, fmt.Errorf("invalid --tools value %q: empty entry", spec)
		}
		if p == "auto" {
			if len(parts) > 1 {
				return nil, false, fmt.Errorf("invalid --tools value %q: cannot combine auto with other tools", spec)
			}
			return nil, true, nil
		}
		norm := config.NormalizeTool(p)
		if norm == "" {
			return nil, false, fmt.Errorf("unknown tool %q (expected auto, all, antigravity, claude, copilot, or pi)", raw)
		}
		if norm == "all" {
			return AllTools(), false, nil
		}
		seen[norm] = true
	}
	out := make([]string, 0, len(seen))
	for _, t := range canonicalTools {
		if seen[t] {
			out = append(out, t)
		}
	}
	return out, false, nil
}

// DetectTools inspects destDir for existing tool markers and checks active
// agent environment variables. If nothing matches, it falls back to AllTools.
func DetectTools(destDir string) (tools []string, reasons []string) {
	type probe struct {
		tool    string
		markers []string
		envs    []string
	}
	probes := []probe{
		{
			tool:    "antigravity",
			markers: []string{".agents", ".agent", "GEMINI.md"},
			envs:    []string{"ANTIGRAVITY_AGENT"},
		},
		{
			tool:    "claude",
			markers: []string{".claude", "CLAUDE.md"},
			envs:    []string{"CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT"},
		},
		{
			tool:    "copilot",
			markers: []string{".github/prompts", ".github/instructions", ".github/copilot-instructions.md"},
		},
		{
			tool:    "pi",
			markers: []string{".pi"},
			envs:    []string{"PI_CODING_AGENT_DIR"},
		},
	}

	for _, p := range probes {
		var hits []string
		for _, m := range p.markers {
			if _, err := os.Stat(filepath.Join(destDir, filepath.FromSlash(m))); err == nil {
				hits = append(hits, "repo: "+m)
				break
			}
		}
		for _, e := range p.envs {
			if os.Getenv(e) != "" {
				hits = append(hits, "env: "+e)
				break
			}
		}
		if len(hits) > 0 {
			tools = append(tools, p.tool)
			reasons = append(reasons, fmt.Sprintf("%s (%s)", p.tool, strings.Join(hits, ", ")))
		}
	}
	if len(tools) == 0 {
		return AllTools(), []string{"fallback: all (no tool markers or agent env detected)"}
	}
	return tools, reasons
}

// resolveTools determines the active tool list from an explicit CLI spec,
// .wikirc tools setting, or the default (all).
func resolveTools(destDir, toolsSpec string) (tools []string, reasons []string, persist bool, err error) {
	if strings.TrimSpace(toolsSpec) != "" {
		parsed, isAuto, perr := ParseToolsSpec(toolsSpec)
		if perr != nil {
			return nil, nil, false, perr
		}
		if isAuto {
			detected, detReasons := DetectTools(destDir)
			return detected, detReasons, true, nil
		}
		return parsed, nil, true, nil
	}
	if _, serr := os.Stat(filepath.Join(destDir, ".wikirc")); serr == nil {
		if cfg, lerr := config.Load(destDir); lerr == nil && len(cfg.Tools) > 0 {
			if slices.Contains(cfg.Tools, "all") {
				return AllTools(), nil, false, nil
			}
			out := make([]string, 0, len(cfg.Tools))
			for _, t := range canonicalTools {
				if slices.Contains(cfg.Tools, t) {
					out = append(out, t)
				}
			}
			if len(out) > 0 {
				return out, nil, false, nil
			}
		}
	}
	return AllTools(), nil, false, nil
}

// syncPrefixesForTools returns the embedded directories to sync for the
// selected tools. .wiki-instructions is always synced as the canonical layer.
func syncPrefixesForTools(tools []string) []string {
	prefixes := []string{"files/.wiki-instructions"}
	has := func(t string) bool { return slices.Contains(tools, t) }
	if has("copilot") {
		prefixes = append(prefixes, "files/.github/prompts", "files/.github/instructions")
	}
	if has("claude") {
		prefixes = append(prefixes, "files/.claude/commands")
	}
	if has("pi") {
		prefixes = append(prefixes, "files/.pi/skills")
	}
	if has("antigravity") {
		prefixes = append(prefixes, "files/.agents/skills")
	}
	if has("claude") {
		prefixes = append(prefixes, "files/"+skillDir)
	}
	return prefixes
}

// shimFilesForTools returns the root shim files to manage for the selected tools.
// AGENTS.md is always managed; CLAUDE.md is managed only when claude is enabled.
func shimFilesForTools(tools []string) []string {
	if slices.Contains(tools, "claude") {
		return []string{"AGENTS.md", "CLAUDE.md"}
	}
	return []string{"AGENTS.md"}
}

// ensureWikircToolsEntry writes or updates the `tools = [...]` line in .wikirc.
func ensureWikircToolsEntry(wikircPath string, tools []string) (bool, error) {
	data, err := os.ReadFile(wikircPath)
	if err != nil {
		return false, err
	}
	quoted := make([]string, len(tools))
	for i, t := range tools {
		quoted[i] = `"` + t + `"`
	}
	line := "tools = [" + strings.Join(quoted, ", ") + "]"
	text := string(data)
	var updated string
	if toolsBlockRe.MatchString(text) {
		updated = toolsBlockRe.ReplaceAllLiteralString(text, line)
	} else {
		if text != "" && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		updated = text + "\n" + line + "\n"
	}
	if updated == text {
		return false, nil
	}
	return true, os.WriteFile(wikircPath, []byte(updated), 0o644)
}
