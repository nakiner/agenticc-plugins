package main

import (
	"bytes"
	json "encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	textLimit = 64 << 10
	maxNames  = 128 // in a list of tools
	maxName   = 256
)

var (
	agentKeys     = []string{"name", "description", "tools", "disallowed_tools", "model", "effort", "permission_mode", "max_turns"}
	builtinAgents = []string{"reader", "verifier", "worker", "sidekick", "reviewer", "pair-sidekick", "pair-reviewer"}
)

// checkText reads one skill, command or agent and checks it against docs/parts.md. The
// efforts and tools an agent names are not looked at: which there are changes with agenticc.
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
	if !utf8.Valid(raw) || bytes.ContainsRune(raw, 0) {
		probs = append(probs, "must be a text in UTF-8")
	}
	for i := range probs {
		probs[i] = rel + ": " + probs[i]
	}
	return probs
}

// header reads the key: value lines between the two --- that begin a skill or an agent.
func header(text string) (map[string]string, []string) {
	head, ok := strings.CutPrefix(strings.ReplaceAll(text, "\r\n", "\n"), "---\n")
	head, _, closed := strings.Cut(head+"\n", "\n---\n")
	if !ok || !closed {
		return nil, []string{"must begin with a header between two lines that are only ---"}
	}
	var probs []string
	fields := map[string]string{}
	for line := range strings.SplitSeq(head, "\n") {
		key, value, found := strings.Cut(line, ":")
		key = strings.TrimSpace(key)
		switch _, twice := fields[key]; {
		case strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#"):
		case !found || strings.TrimLeft(line, " \t") != line:
			probs = append(probs, fmt.Sprintf("header: %q is not key: value", line))
		case twice:
			probs = append(probs, fmt.Sprintf("header: %s is there twice", key))
		default:
			fields[key] = strings.TrimSpace(value)
		}
	}
	return fields, probs
}

func skillHeader(text string) []string {
	fields, probs := header(text)
	if fields != nil && strings.Trim(fields["name"], `"'`) == "" {
		probs = append(probs, "header: name is missing")
	}
	return probs
}

func agentHeader(text, name string) []string {
	fields, probs := header(text)
	if fields == nil {
		return probs
	}
	for key, value := range fields {
		plain, ok := literal(value)
		fields[key] = plain
		switch {
		case !slices.Contains(agentKeys, key):
			probs = append(probs, fmt.Sprintf("header: %s is not one of %s", key, strings.Join(agentKeys, ", ")))
		case key == "tools" || key == "disallowed_tools":
			if !literalList(value) {
				probs = append(probs, fmt.Sprintf("header: %s must be a list of whole names, such as [inspect, edit]: at most %d, each of up to %d bytes", key, maxNames, maxName))
			}
		case key == "max_turns":
			if n, err := strconv.ParseUint(value, 10, 31); err != nil || strconv.FormatUint(n, 10) != value || n == 0 {
				probs = append(probs, "header: max_turns must be a whole number above 0, with nothing after it")
			}
		case !ok:
			probs = append(probs, fmt.Sprintf("header: %s must be a plain text, or in quotes if it has one of []{}&*!|> or #", key))
		case key == "model" && (len(plain) > 256 || strings.ContainsAny(plain, " \t\r\n")):
			probs = append(probs, "header: model must be one word of at most 256 bytes")
		}
	}
	slices.Sort(probs)
	if fields["name"] != name {
		probs = append(probs, fmt.Sprintf("header: name %q must be the file's name, %q", fields["name"], name))
	}
	if slices.Contains(builtinAgents, name) {
		probs = append(probs, fmt.Sprintf("header: name %q belongs to a built-in agent", name))
	}
	if n := len(fields["description"]); n == 0 || n > 1024 {
		probs = append(probs, "header: description must have 1 to 1024 bytes")
	}
	if mode, given := fields["permission_mode"]; given && !slices.Contains([]string{"inherit", "plan", "review"}, mode) {
		probs = append(probs, fmt.Sprintf("header: permission_mode %q is not one of inherit, plan, review", mode))
	}
	return probs
}

// literal reads one value of an agent's header: a plain text, or one in quotes.
func literal(value string) (text string, ok bool) {
	switch {
	case strings.HasPrefix(value, `"`):
		return text, json.Unmarshal([]byte(value), &text) == nil
	case strings.HasPrefix(value, "'"):
		if len(value) < 2 || !strings.HasSuffix(value, "'") {
			return "", false
		}
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'"), true
	}
	return value, !strings.ContainsAny(value, "\r\t[]{}&*!|>") && !strings.Contains(value, " #")
}

func literalList(value string) bool {
	inside, open := strings.CutPrefix(value, "[")
	inside, closed := strings.CutSuffix(inside, "]")
	if strings.TrimSpace(inside) == "" {
		return open && closed
	}
	items := strings.Split(inside, ",")
	for _, item := range items {
		if name, ok := literal(strings.TrimSpace(item)); !ok || name == "" || len(name) > maxName || strings.ContainsAny(name, " /\\\r\n\t*") {
			return false
		}
	}
	return open && closed && len(items) <= maxNames
}
