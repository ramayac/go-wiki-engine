package config

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ramayac/go-wiki-engine/internal/paths"
)

// NormalizeTool returns the canonical tool name for a configured tool entry.
// It returns "" when the name is unknown.
func NormalizeTool(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "antigravity", "gemini":
		return "antigravity"
	case "claude":
		return "claude"
	case "copilot":
		return "copilot"
	case "pi":
		return "pi"
	case "all":
		return "all"
	default:
		return ""
	}
}

// Validate checks that configuration settings satisfy containment and syntax
// invariants. In particular, wiki_dir must be a single safe segment contained
// within repoDir (when repoDir is non-empty).
func (c *Config) Validate(repoDir string) error {
	if err := paths.ValidateWikiDir(c.WikiDir); err != nil {
		return fmt.Errorf(".wikirc: %w", err)
	}
	if repoDir != "" {
		if _, err := paths.ResolveWikiRoot(repoDir, c.WikiDir); err != nil {
			return fmt.Errorf(".wikirc: %w", err)
		}
	}
	if c.IssuePattern != "" {
		if _, err := regexp.Compile(c.IssuePattern); err != nil {
			return fmt.Errorf(".wikirc: invalid issue_pattern %q: %w", c.IssuePattern, err)
		}
	}
	if len(c.Tools) > 0 {
		seen := make(map[string]bool, len(c.Tools))
		normalized := make([]string, 0, len(c.Tools))
		for _, raw := range c.Tools {
			t := NormalizeTool(raw)
			if t == "" {
				return fmt.Errorf(".wikirc: unknown tool %q (expected antigravity, claude, copilot, pi, or all)", raw)
			}
			if !seen[t] {
				seen[t] = true
				normalized = append(normalized, t)
			}
		}
		c.Tools = normalized
	}
	return nil
}
