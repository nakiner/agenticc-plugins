package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const textLimit = 64 << 10

var (
	agentKeys     = []string{"name", "description", "tools", "disallowed_tools", "model", "effort", "permission_mode", "max_turns"}
	builtinAgents = []string{"reader", "verifier", "worker", "sidekick", "reviewer", "pair-sidekick", "pair-reviewer"}
)

// checkText reads one skill, command or agent and checks it against docs/parts.md.
func checkText(dir, kind, name string) []string {
	rel := kind + "s/" + name + ".md"
	if kind == "skill" {
		rel = "skills/" + name + "/SKILL.md"
	}
	raw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil {
		return []string{rel + ": missing"}
	}
	var probs []string
	switch kind {
	case "skill":
		probs = skillHeader(string(raw))
	case "agent":
		probs = agentHeader(string(raw), name)
	}
	if kind != "skill" && len(raw) > textLimit {
		probs = append(probs, fmt.Sprintf("larger than %d bytes (%d)", textLimit, len(raw)))
	}
	for i := range probs {
		probs[i] = rel + ": " + probs[i]
	}
	return probs
}

// header reads the key: value lines between the two --- that begin a skill or an agent.
func header(text string) (map[string]string, []string) {
	head, ok := strings.CutPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "---\n")
	head, _, closed := strings.Cut(head, "\n---")
	if !ok || !closed {
		return nil, []string{"must begin with a header between two lines of ---"}
	}
	var probs []string
	fields := map[string]string{}
	for line := range strings.SplitSeq(head, "\n") {
		key, value, found := strings.Cut(line, ":")
		switch _, twice := fields[key]; {
		case strings.TrimSpace(line) == "":
		case !found || key != strings.TrimSpace(key):
			probs = append(probs, fmt.Sprintf("header: %q is not key: value", line))
		case twice:
			probs = append(probs, fmt.Sprintf("header: %s is there twice", key))
		default:
			fields[key] = strings.Trim(strings.TrimSpace(value), `"'`)
		}
	}
	return fields, probs
}

func skillHeader(text string) []string {
	fields, probs := header(text)
	if fields != nil && fields["name"] == "" {
		probs = append(probs, "header: name is missing")
	}
	return probs
}

func agentHeader(text, name string) []string {
	fields, probs := header(text)
	if fields == nil {
		return probs
	}
	for key := range fields {
		if !slices.Contains(agentKeys, key) {
			probs = append(probs, fmt.Sprintf("header: %s is not one of %s", key, strings.Join(agentKeys, ", ")))
		}
	}
	slices.Sort(probs)
	if fields["name"] != name {
		probs = append(probs, fmt.Sprintf("header: name %q must be the file's name, %q", fields["name"], name))
	}
	if slices.Contains(builtinAgents, name) {
		probs = append(probs, fmt.Sprintf("header: name %q belongs to a built-in agent", name))
	}
	if n := utf8.RuneCountInString(fields["description"]); n == 0 || n > 1024 {
		probs = append(probs, "header: description must have 1 to 1024 characters")
	}
	if mode := fields["permission_mode"]; mode != "" && !slices.Contains([]string{"inherit", "plan", "review"}, mode) {
		probs = append(probs, fmt.Sprintf("header: permission_mode %q is not one of inherit, plan, review", mode))
	}
	return probs
}
