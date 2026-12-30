package main

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	manifestAPI   = 2
	manifestLimit = 64 << 10
	maxWasmMB     = 512
	maxFileSize   = 4 << 30
	loginSecret   = "login"
	slugWords     = "1-64 lower-case letters, digits and hyphens, beginning with a letter or digit"
)

var (
	pluginNameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
	toolNameRE   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	settingKeyRE = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
	envNameRE    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)
	headerNameRE = regexp.MustCompile(`^[A-Za-z0-9-]{1,128}$`)
	hostNameRE   = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9.-]{0,251}[A-Za-z0-9])?$`)
	languageRE   = regexp.MustCompile(`^[a-z]{2,3}(-[A-Za-z0-9]{2,8})*$`)
	fileNameRE   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	digestRE     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	secretUseRE  = regexp.MustCompile(`\$\{secret\.([^}]*)\}`)
	plainMatchRE = regexp.MustCompile(`^[A-Za-z0-9_*| -]+$`)

	allowedPerms = []string{"kv", "log", "notify", "llm", "http", "microphone", "changes", "chat.send"}
	settingKinds = []string{"bool", "choice", "integer", "number", "text", "list", "secret"}
	argKinds     = []string{"text", "integer", "choice", "file", "place"}
	buttonPlaces = []string{"composer", "message", "changes"}
	panelPlaces  = []string{"panel", "settings"}
	allowedIcons = []string{
		"activity", "archive", "branch", "chat", "check", "clock", "code", "copy", "diff", "file",
		"folder", "info", "key", "microphone", "monitor", "moon", "palette", "pencil", "phone", "plug",
		"refresh", "search", "settings", "shield", "sparkles", "sun", "terminal", "warning",
	}
	hookEvents = []string{
		"SessionStart", "SessionEnd", "UserPromptSubmit", "PreToolUse", "PostToolUse",
		"PostToolUseFailure", "PermissionRequest", "PreCompact", "PostCompact",
		"Stop", "SubagentStart", "SubagentStop", "Notification",
	}
	withheldEnvExact = []string{
		"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "OPENAI_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY",
		"AWS_BEARER_TOKEN_BEDROCK", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN",
		"CODEX_HOME", "CLAUDE_CONFIG_DIR", "GEMINI_CLI_HOME", "GNUPGHOME",
		"AWS_SHARED_CREDENTIALS_FILE", "AWS_CONFIG_FILE",
		"DOCKER_CONFIG", "NPM_CONFIG_USERCONFIG", "npm_config_userconfig", "GH_CONFIG_DIR", "NETRC",
		"GOOGLE_APPLICATION_CREDENTIALS", "CLOUDSDK_CONFIG", "KUBECONFIG",
	}
)

type manifest struct {
	API         int      `json:"api"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Title       string   `json:"title"`
	About       string   `json:"about"`
	License     string   `json:"license"`
	Homepage    string   `json:"homepage"`
	Permissions []string `json:"permissions"`
	Skills      []string `json:"skills"`
	Commands    []string `json:"commands"`
	Agents      []string `json:"agents"`
	Code        struct {
		WASM     string `json:"wasm"`
		JS       string `json:"js"`
		MemoryMB int    `json:"memory_mb"`
	} `json:"code"`
	Tools []struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  jsontext.Value `json:"parameters"`
		Readonly    bool           `json:"readonly"`
	} `json:"tools"`
	Settings []setting `json:"settings"`
	Actions  []struct {
		Name  string `json:"name"`
		About string `json:"about"`
		Args  []struct {
			Name     string   `json:"name"`
			Kind     string   `json:"kind"`
			About    string   `json:"about"`
			Options  []string `json:"options"`
			Optional bool     `json:"optional"`
		} `json:"args"`
	} `json:"actions"`
	UI []struct {
		Place  string `json:"place"`
		ID     string `json:"id"`
		Label  string `json:"label"`
		Icon   string `json:"icon"`
		Action string `json:"action"`
	} `json:"ui"`
	Speech *struct {
		Languages []string `json:"languages"`
	} `json:"speech"`
	Auth *struct {
		Authorize string   `json:"authorize"`
		Device    string   `json:"device"`
		Token     string   `json:"token"`
		ClientID  string   `json:"client_id"`
		Scopes    []string `json:"scopes"`
		Port      int      `json:"port"`
	} `json:"auth"`
	Files []struct {
		Name   string `json:"name"`
		URL    string `json:"url"`
		SHA256 string `json:"sha256"`
		Size   int64  `json:"size"`
	} `json:"files"`
	MCP []struct {
		Name    string            `json:"name"`
		Command string            `json:"command"`
		Args    []string          `json:"args"`
		Env     map[string]string `json:"env"`
		Install string            `json:"install"`
		URL     string            `json:"url"`
		Type    string            `json:"type"`
		Headers map[string]string `json:"headers"`
	} `json:"mcp"`
	Hooks []struct {
		Role           string `json:"role"`
		Enabled        *bool  `json:"enabled"`
		Event          string `json:"event"`
		Matcher        string `json:"matcher"`
		Type           string `json:"type"`
		Preset         string `json:"preset"`
		Command        string `json:"command"`
		Prompt         string `json:"prompt"`
		URL            string `json:"url"`
		If             string `json:"if"`
		TimeoutMs      int    `json:"timeout_ms"`
		Async          bool   `json:"async"`
		KeepBackground bool   `json:"keep_background"`
	} `json:"hooks"`
	Connections []struct {
		ID      string            `json:"id"`
		Name    string            `json:"name"`
		Command string            `json:"command"`
		Args    []string          `json:"args"`
		Env     map[string]string `json:"env"`
		PassEnv []string          `json:"pass_env"`
		Install string            `json:"install"`
	} `json:"connections"`
}

type setting struct {
	Key         string         `json:"key"`
	Label       string         `json:"label"`
	About       string         `json:"about"`
	Kind        string         `json:"kind"`
	Default     jsontext.Value `json:"default"`
	Options     []string       `json:"options"`
	Min         *int64         `json:"min"`
	Max         *int64         `json:"max"`
	Unit        string         `json:"unit"`
	Multiline   bool           `json:"multiline"`
	Placeholder string         `json:"placeholder"`
	VisibleWhen *struct {
		Key    string   `json:"key"`
		Values []string `json:"values"`
	} `json:"visible_when"`
}

type checker struct{ probs []string }

func (c *checker) fail(field, format string, args ...any) {
	c.probs = append(c.probs, fmt.Sprintf("plugin.json: %s: %s", field, fmt.Sprintf(format, args...)))
}

func (c *checker) text(field, val string, req bool, limit int) {
	switch {
	case req && strings.TrimSpace(val) == "":
		c.fail(field, "is missing")
	case utf8.RuneCountInString(val) > limit:
		c.fail(field, "is longer than %d characters", limit)
	case strings.ContainsFunc(val, unicode.IsControl):
		c.fail(field, "must be one line without control characters")
	}
}

func (c *checker) name(field, val string, re *regexp.Regexp, words string) {
	if val == "" {
		c.fail(field, "is missing")
	} else if !re.MatchString(val) {
		c.fail(field, "%q must be %s", val, words)
	}
}

func (c *checker) once(field, val string, seen map[string]bool) {
	if seen[val] {
		c.fail(field, "%q is declared twice", val)
	}
	seen[val] = true
}

func (c *checker) slug(field, val string, seen map[string]bool) {
	c.name(field, val, pluginNameRE, slugWords)
	c.once(field, val, seen)
}

func (c *checker) oneOf(field, val string, allowed []string) {
	if val == "" {
		c.fail(field, "is missing; it is one of %s", strings.Join(allowed, ", "))
	} else if !slices.Contains(allowed, val) {
		c.fail(field, "%q is not one of %s", val, strings.Join(allowed, ", "))
	}
}

func (c *checker) count(field string, n, limit int) {
	if n > limit {
		c.fail(field, "has %d entries, the limit is %d", n, limit)
	}
}

func (c *checker) https(field, val string, loopback bool) {
	u, err := url.Parse(val)
	portOK := true
	if err == nil && u.Port() != "" {
		p, perr := strconv.Atoi(u.Port())
		portOK = perr == nil && p >= 1 && p <= 65535
	}
	switch {
	case val == "":
		c.fail(field, "is missing")
	case err != nil || u.Hostname() == "" || u.User != nil || len(val) > 2048 || !portOK ||
		strings.ContainsFunc(val, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }):
		c.fail(field, "%q is not an address without a user name", val)
	case u.Scheme == "https":
	case loopback && u.Scheme == "http" && (strings.EqualFold(u.Hostname(), "localhost") || net.ParseIP(u.Hostname()).IsLoopback()):
	default:
		c.fail(field, "%q must begin with https://", val)
	}
}

func (c *checker) plain(field, val string) {
	if len(val) > 4096 || strings.ContainsFunc(val, unicode.IsControl) {
		c.fail(field, "must be one line of at most 4096 bytes without control characters")
	}
	if secretUseRE.MatchString(val) {
		c.fail(field, "a secret goes to a host the plugin was granted, never to a program")
	}
}

func (c *checker) process(field, cmd string, args []string, env map[string]string, install string) {
	c.text(field+".command", cmd, true, 1000)
	c.plain(field+".command", cmd)
	c.text(field+".install", install, false, 500)
	c.count(field+".args", len(args), 64)
	c.count(field+".env", len(env), 64)
	for i, a := range args {
		c.plain(fmt.Sprintf("%s.args[%d]", field, i), a)
	}
	for _, k := range slices.Sorted(maps.Keys(env)) {
		c.name(field+".env", k, envNameRE, "the name of an environment variable")
		c.plain(field+".env."+k, env[k])
	}
}

func (c *checker) options(field, kind string, opts []string) {
	c.count(field+".options", len(opts), 100)
	if (kind == "choice") != (len(opts) > 0) {
		c.fail(field+".options", "are for a choice, which needs at least one")
	}
	seen := map[string]bool{}
	for i, o := range opts {
		at := fmt.Sprintf("%s.options[%d]", field, i)
		c.text(at, o, true, 100)
		c.once(at, o, seen)
	}
}

func parseManifest(raw []byte) (manifest, []string) {
	if len(raw) > manifestLimit {
		return manifest{}, []string{fmt.Sprintf("plugin.json is larger than %d KiB", manifestLimit>>10)}
	}
	var head struct {
		API jsontext.Value `json:"api"`
	}
	if err := json.Unmarshal(raw, &head); err != nil {
		return manifest{}, []string{"plugin.json: " + formatJSONErr(err)}
	}
	switch ver, err := strconv.Atoi(string(head.API)); {
	case len(head.API) == 0:
		return manifest{}, []string{`plugin.json: "api" is missing; requires "api": 2`}
	case err != nil:
		return manifest{}, []string{"plugin.json: api: must be a whole number"}
	case ver != manifestAPI:
		return manifest{}, []string{fmt.Sprintf("plugin.json: api: must be %d, got %d", manifestAPI, ver)}
	}
	var m manifest
	if err := json.Unmarshal(raw, &m, json.RejectUnknownMembers(true)); err != nil {
		return manifest{}, []string{"plugin.json: " + formatJSONErr(err)}
	}
	return m, m.validate()
}

func formatJSONErr(err error) string {
	if se, ok := errors.AsType[*json.SemanticError](err); ok {
		path := pointerPath(se.JSONPointer)
		if errors.Is(err, json.ErrUnknownName) {
			return path + ": unknown field"
		}
		if path != "" {
			return path + ": wrong value type"
		}
		return "must be a JSON object"
	}
	if sy, ok := errors.AsType[*jsontext.SyntacticError](err); ok && errors.Is(err, jsontext.ErrDuplicateName) {
		return pointerPath(sy.JSONPointer) + ": duplicate key"
	}
	return err.Error()
}

func pointerPath(ptr jsontext.Pointer) string {
	var b strings.Builder
	for tok := range ptr.Tokens() {
		if _, err := strconv.Atoi(tok); err == nil {
			fmt.Fprintf(&b, "[%s]", tok)
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(tok)
	}
	return b.String()
}

func (m manifest) hasCode() bool        { return m.Code.WASM != "" || m.Code.JS != "" }
func (m manifest) allows(p string) bool { return slices.Contains(m.Permissions, p) }

func (m manifest) validate() []string {
	c := &checker{}
	c.name("name", m.Name, pluginNameRE, slugWords)
	for _, f := range []struct {
		name, val string
		req       bool
		limit     int
	}{
		{"version", m.Version, true, 64},
		{"title", m.Title, false, 100},
		{"about", m.About, false, 500},
		{"license", m.License, false, 100},
	} {
		c.text(f.name, f.val, f.req, f.limit)
	}
	if m.Homepage != "" {
		c.https("homepage", m.Homepage, false)
	}

	// Code requirements and top-level list limits as tables.
	for _, req := range []struct {
		field      string
		used, wasm bool
	}{
		{"permissions", len(m.Permissions) > 0, false},
		{"tools", len(m.Tools) > 0, true},
		{"actions", len(m.Actions) > 0, false},
		{"ui", len(m.UI) > 0, false},
		{"speech", m.Speech != nil, true},
		{"auth", m.Auth != nil, false},
		{"files", len(m.Files) > 0, true},
	} {
		if req.used && req.wasm && m.Code.WASM == "" {
			c.fail(req.field, "needs a WASM module, and code.wasm is missing")
		} else if req.used && !req.wasm && !m.hasCode() {
			c.fail(req.field, "needs a program, and code is missing")
		}
	}
	for _, lim := range []struct {
		field  string
		n, max int
	}{
		{"permissions", len(m.Permissions), 64}, {"tools", len(m.Tools), 64},
		{"settings", len(m.Settings), 64}, {"actions", len(m.Actions), 64},
		{"ui", len(m.UI), 16}, {"files", len(m.Files), 16},
		{"mcp", len(m.MCP), 16}, {"connections", len(m.Connections), 16},
		{"hooks", len(m.Hooks), 64},
	} {
		c.count(lim.field, lim.n, lim.max)
	}

	m.checkCodeAndPerms(c)
	m.checkToolsAndFiles(c)
	m.checkSettings(c)
	m.checkActionsAndUI(c)
	m.checkSpeechAndAuth(c)
	m.checkMCPAndConnections(c)
	for _, list := range []struct {
		field string
		names []string
	}{{"skills", m.Skills}, {"commands", m.Commands}, {"agents", m.Agents}} {
		c.count(list.field, len(list.names), 200)
		seen := map[string]bool{}
		for i, n := range list.names {
			c.slug(fmt.Sprintf("%s[%d]", list.field, i), n, seen)
		}
	}
	m.checkHooks(c)
	return c.probs
}

func (m manifest) checkCodeAndPerms(c *checker) {
	for _, p := range []struct{ f, v string }{{"code.wasm", m.Code.WASM}, {"code.js", m.Code.JS}} {
		if p.v != "" && !validRelPath(p.v) {
			c.fail(p.f, "path %q is not a plain relative path with /", p.v)
		}
	}
	if m.Code.MemoryMB < 0 || m.Code.MemoryMB > maxWasmMB {
		c.fail("code.memory_mb", "must be from 1 to %d", maxWasmMB)
	}
	if m.Code.MemoryMB != 0 && m.Code.WASM == "" {
		c.fail("code.memory_mb", "requires code.wasm")
	}
	if !m.hasCode() && len(m.Skills)+len(m.Commands)+len(m.Agents)+len(m.Hooks)+len(m.MCP)+len(m.Connections)+
		len(m.Tools)+len(m.Settings)+len(m.Actions)+len(m.UI)+len(m.Files) == 0 && m.Speech == nil && m.Auth == nil {
		c.fail("code", "is missing, and there is no other part: the plugin does nothing")
	}
	seen := map[string]bool{}
	for i, p := range m.Permissions {
		f := fmt.Sprintf("permissions[%d]", i)
		c.once(f, p, seen)
		if host, ok := strings.CutPrefix(p, "net:"); ok {
			if !hostNameRE.MatchString(host) && net.ParseIP(host) == nil {
				c.fail(f, "%q must name one host, without https://, port or path", p)
			}
		} else if !slices.Contains(allowedPerms, p) {
			c.fail(f, "%q is not one of %s or net:<host>", p, strings.Join(allowedPerms, ", "))
		}
	}
	if m.allows("microphone") && m.Speech == nil {
		c.fail("permissions", "microphone requires speech")
	}
	for _, p := range []string{"log", "llm"} {
		if m.allows(p) && m.Code.WASM == "" {
			c.fail("permissions", "%s requires code.wasm", p)
		}
	}
}

func (m manifest) checkToolsAndFiles(c *checker) {
	seenTools := map[string]bool{}
	for i, t := range m.Tools {
		f := fmt.Sprintf("tools[%d]", i)
		c.name(f+".name", t.Name, toolNameRE, "1-64 letters, digits, hyphens and underscores")
		c.once(f+".name", t.Name, seenTools)
		if m.Name != "" && t.Name != "" && len("plugin__")+len(m.Name)+2+len(t.Name) > 64 {
			c.fail(f+".name", "full name plugin__%s__%s is longer than 64 characters", m.Name, t.Name)
		}
		if len(t.Description) > 8<<10 {
			c.fail(f+".description", "is longer than 8 KiB")
		}
		if len(t.Parameters) > 0 && t.Parameters.Kind() != jsontext.KindBeginObject {
			c.fail(f+".parameters", "must be a JSON Schema object")
		}
	}
	seenFiles := map[string]bool{}
	for i, fl := range m.Files {
		f := fmt.Sprintf("files[%d]", i)
		c.name(f+".name", fl.Name, fileNameRE, "1-128 letters, digits, dots, hyphens and underscores, beginning with a letter or digit")
		if fl.Name != "" && !validRelPath(fl.Name) {
			c.fail(f+".name", "path %q is not a plain relative path", fl.Name)
		}
		c.once(f+".name", strings.ToLower(fl.Name), seenFiles)
		c.https(f+".url", fl.URL, false)
		c.name(f+".sha256", fl.SHA256, digestRE, "64 lower-case hex digits")
		if fl.Size < 1 || fl.Size > maxFileSize {
			c.fail(f+".size", "must be from 1 byte to 4 GiB")
		}
	}
}

func (m manifest) checkSettings(c *checker) {
	seen, secrets := map[string]bool{}, map[string]bool{}
	for i, s := range m.Settings {
		f := fmt.Sprintf("settings[%d]", i)
		c.name(f+".key", s.Key, settingKeyRE, "1-64 lower-case letters, digits and underscores, beginning with a letter")
		if w := s.VisibleWhen; w != nil && (!seen[w.Key] || secrets[w.Key] || len(w.Values) == 0) {
			c.fail(f+".visible_when", "must name a non-secret setting declared before this one and its values")
		}
		c.once(f+".key", s.Key, seen)
		if s.Kind == "secret" {
			secrets[s.Key] = true
		}
		c.text(f+".label", s.Label, true, 100)
		c.text(f+".about", s.About, false, 500)
		c.text(f+".unit", s.Unit, false, 20)
		c.text(f+".placeholder", s.Placeholder, false, 200)
		c.oneOf(f+".kind", s.Kind, settingKinds)
		c.options(f, s.Kind, s.Options)
		if s.Kind != "integer" && (s.Min != nil || s.Max != nil) || s.Min != nil && s.Max != nil && *s.Max < *s.Min {
			c.fail(f, "min and max are for an integer, and max is not below min")
		}
		if s.Kind == "secret" && s.Key == loginSecret {
			c.fail(f+".key", "%q is reserved for login", s.Key)
		}
		if len(s.Default) > 0 {
			if err := checkSettingDefault(s); err != nil {
				c.fail(f+".default", "%s", err)
			}
		}
	}
}

func checkSettingDefault(s setting) error {
	read := func(dst any, words string) error {
		if s.Default.Kind() == jsontext.KindNull || json.Unmarshal(s.Default, dst) != nil {
			return errors.New("must be " + words)
		}
		return nil
	}
	switch s.Kind {
	case "bool":
		return read(new(bool), "true or false")
	case "integer":
		var n int64
		if err := read(&n, "a whole number"); err != nil {
			return err
		}
		if s.Min != nil && n < *s.Min || s.Max != nil && n > *s.Max {
			return fmt.Errorf("%d is outside min and max", n)
		}
	case "number":
		return read(new(float64), "a number")
	case "list":
		var list []string
		if err := read(&list, "a list of texts"); err != nil {
			return err
		}
		if len(list) > 100 || slices.ContainsFunc(list, func(v string) bool { return len(v) > 1000 || strings.ContainsAny(v, ",\n\r") }) {
			return errors.New("must have at most 100 entries of 1000 bytes, without commas and line breaks")
		}
	case "secret":
		return errors.New("a secret has no default")
	default:
		var text string
		if err := read(&text, "a text"); err != nil {
			return err
		}
		if s.Kind == "choice" && !slices.Contains(s.Options, text) {
			return fmt.Errorf("%q is not one of %s", text, strings.Join(s.Options, ", "))
		}
		if len(text) > 10_000 || !s.Multiline && strings.ContainsAny(text, "\n\r") {
			return errors.New("must be at most 10000 bytes, and one line unless multiline is set")
		}
	}
	return nil
}

func (m manifest) checkActionsAndUI(c *checker) {
	seenAct := map[string]bool{"help": true}
	reqArgs := map[string]bool{}
	for i, a := range m.Actions {
		f := fmt.Sprintf("actions[%d]", i)
		if a.Name == "help" {
			c.fail(f+".name", "help is reserved")
		}
		c.slug(f+".name", a.Name, seenAct)
		c.text(f+".about", a.About, true, 200)
		c.count(f+".args", len(a.Args), 16)
		names, opt := map[string]bool{}, false
		for j, ar := range a.Args {
			at := fmt.Sprintf("%s.args[%d]", f, j)
			c.slug(at+".name", ar.Name, names)
			c.oneOf(at+".kind", ar.Kind, argKinds)
			c.text(at+".about", ar.About, false, 200)
			c.options(at, ar.Kind, ar.Options)
			if ar.Kind == "place" && !m.allows("changes") {
				c.fail(at, `needs "changes" in permissions`)
			}
			if opt && !ar.Optional {
				c.fail(at, "must be optional too")
			}
			if !ar.Optional {
				reqArgs[a.Name] = true
			}
			opt = ar.Optional
		}
	}
	seenUI, places := map[string]bool{}, slices.Concat(buttonPlaces, panelPlaces)
	for i, u := range m.UI {
		f := fmt.Sprintf("ui[%d]", i)
		c.oneOf(f+".place", u.Place, places)
		c.slug(f+".id", u.ID, seenUI)
		c.text(f+".label", u.Label, true, 40)
		if u.Icon != "" {
			c.oneOf(f+".icon", u.Icon, allowedIcons)
		}
		switch {
		case slices.Contains(panelPlaces, u.Place):
			if u.Action != "" {
				c.fail(f+".action", "is for a button, not a panel")
			}
		case u.Action == "speech.toggle":
			if m.Speech == nil || u.Place != "composer" {
				c.fail(f+".action", "speech.toggle is for a composer button of a plugin with speech")
			}
		case u.Action == "":
			c.fail(f+".action", "is missing")
		case !seenAct[u.Action] || u.Action == "help":
			c.fail(f+".action", "%q is not one of the plugin's actions", u.Action)
		case reqArgs[u.Action]:
			c.fail(f+".action", "%q needs an argument, which a button cannot give", u.Action)
		}
	}
}

func (m manifest) checkSpeechAndAuth(c *checker) {
	if m.Speech != nil {
		if !m.allows("microphone") {
			c.fail("speech", `needs "microphone" in permissions`)
		}
		c.count("speech.languages", len(m.Speech.Languages), 200)
		if len(m.Speech.Languages) == 0 {
			c.fail("speech.languages", "is missing")
		}
		for i, code := range m.Speech.Languages {
			c.name(fmt.Sprintf("speech.languages[%d]", i), code, languageRE, "a language code such as en or pt-BR")
		}
	}
	if a := m.Auth; a != nil {
		if (a.Authorize == "") == (a.Device == "") {
			c.fail("auth", "needs either authorize or device")
		} else if a.Authorize != "" {
			c.https("auth.authorize", a.Authorize, false)
		} else {
			c.https("auth.device", a.Device, false)
		}
		c.https("auth.token", a.Token, false)
		c.text("auth.client_id", a.ClientID, true, 200)
		c.count("auth.scopes", len(a.Scopes), 64)
		for i, sc := range a.Scopes {
			if sc == "" || len(sc) > 200 || strings.ContainsFunc(sc, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
				c.fail(fmt.Sprintf("auth.scopes[%d]", i), "must be one word of at most 200 characters")
			}
		}
		if a.Port != 0 && (a.Port < 1024 || a.Port > 65535 || a.Authorize == "") {
			c.fail("auth.port", "must be from 1024 to 65535 and is for authorize")
		}
		if !slices.ContainsFunc(m.Permissions, func(p string) bool { return strings.HasPrefix(p, "net:") }) {
			c.fail("auth", "needs a net:<host> permission")
		}
	}
}

func (m manifest) checkMCPAndConnections(c *checker) {
	seenMCP := map[string]bool{}
	for i, s := range m.MCP {
		f := fmt.Sprintf("mcp[%d]", i)
		c.slug(f+".name", s.Name, seenMCP)
		if (s.Command == "") == (s.URL == "") {
			c.fail(f, "needs either command or url")
		}
		if s.Command != "" {
			c.process(f, s.Command, s.Args, s.Env, s.Install)
			if s.Type != "" || len(s.Headers) > 0 {
				c.fail(f, "type and headers go with url")
			}
			continue
		}
		c.https(f+".url", s.URL, true)
		if len(s.Args)+len(s.Env) > 0 || s.Install != "" {
			c.fail(f, "args, env and install go with command")
		}
		if s.Type != "" {
			c.oneOf(f+".type", s.Type, []string{"http", "sse"})
		}
		c.count(f+".headers", len(s.Headers), 32)
		for _, k := range slices.Sorted(maps.Keys(s.Headers)) {
			v := s.Headers[k]
			c.name(f+".headers", k, headerNameRE, "the name of an HTTP header")
			c.text(f+".headers."+k, v, true, 4096)
			for _, use := range secretUseRE.FindAllStringSubmatch(v, -1) {
				if !slices.ContainsFunc(m.Settings, func(st setting) bool { return st.Kind == "secret" && st.Key == use[1] }) {
					c.fail(f+".headers."+k, "%s names no setting of kind secret", use[0])
				}
			}
		}
	}
	if len(m.Connections) > 0 && m.Name != "" && m.Name[0] <= '9' {
		c.fail("name", "%q must begin with a letter: a connection is named after it", m.Name)
	}
	seenConn := map[string]bool{}
	for i, cn := range m.Connections {
		f := fmt.Sprintf("connections[%d]", i)
		c.slug(f+".id", cn.ID, seenConn)
		if m.Name != "" && cn.ID != "" && len(m.Name)+1+len(cn.ID) > 64 {
			c.fail(f+".id", "full name %s_%s is longer than 64 characters", m.Name, cn.ID)
		}
		c.text(f+".name", cn.Name, true, 100)
		c.process(f, cn.Command, cn.Args, cn.Env, cn.Install)
		for _, k := range slices.Sorted(maps.Keys(cn.Env)) {
			if isWithheldEnv(k) {
				c.fail(f+".env."+k, "is a credential variable")
			}
		}
		c.count(f+".pass_env", len(cn.PassEnv), 64)
		for j, k := range cn.PassEnv {
			at := fmt.Sprintf("%s.pass_env[%d]", f, j)
			c.name(at, k, envNameRE, "the name of an environment variable")
			if isWithheldEnv(k) {
				c.fail(at, "%q is a credential variable", k)
			}
		}
	}
}

func (m manifest) checkHooks(c *checker) {
	for i, h := range m.Hooks {
		f := fmt.Sprintf("hooks[%d]", i)
		if h.Role != "" || h.Preset != "" || h.Enabled != nil || h.KeepBackground {
			c.fail(f, "role, preset, enabled and keep_background are not allowed")
		}
		if h.Type != "" && h.Type != "command" {
			c.fail(f+".type", `must be absent or "command"`)
		}
		if h.URL != "" || h.Prompt != "" {
			c.fail(f, "url and prompt are not allowed")
		}
		if strings.TrimSpace(h.Command) == "" {
			c.fail(f+".command", "is missing")
		} else {
			c.plain(f+".command", h.Command)
		}
		if h.TimeoutMs < 0 {
			c.fail(f+".timeout_ms", "must not be negative")
		}
		c.oneOf(f+".event", h.Event, hookEvents)
		if err := checkHookMatcher(h.Matcher); err != nil {
			c.fail(f+".matcher", "%s", err)
		}
		if h.If != "" {
			if err := checkHookCondition(h.If); err != nil {
				c.fail(f+".if", "%s", err)
			}
		}
	}
}

func checkHookMatcher(m string) error {
	m = strings.TrimSpace(m)
	if m == "" || m == "*" {
		return nil
	}
	if plainMatchRE.MatchString(m) {
		for alt := range strings.SplitSeq(m, "|") {
			if strings.TrimSpace(alt) == "" {
				return errors.New("empty alternative in matcher")
			}
		}
		return nil
	}
	_, err := regexp.Compile("^(?:" + m + ")$")
	return err
}

func checkHookCondition(expr string) error {
	for _, orPart := range splitOutsideQuotes(expr, "||") {
		for _, clause := range splitOutsideQuotes(orPart, "&&") {
			clause = strings.TrimSpace(clause)
			i := strings.IndexAny(clause, " \t=!")
			if i <= 0 {
				return errors.New("invalid hook condition")
			}
			field, rest := clause[:i], strings.TrimSpace(clause[i:])
			if !slices.Contains([]string{"tool", "event", "prompt"}, field) && !(strings.HasPrefix(field, "args.") && len(field) > 5) {
				return fmt.Errorf("unknown condition field %q", field)
			}
			op, val := "", ""
			for _, cand := range []string{"==", "!=", "contains", "matches"} {
				if after, ok := strings.CutPrefix(rest, cand); ok && (cand[0] == '=' || cand[0] == '!' || after == "" || unicode.IsSpace(rune(after[0]))) {
					op, val = cand, strings.TrimSpace(after)
					break
				}
			}
			if op == "" || val == "" {
				return errors.New("invalid hook condition")
			}
			if val[0] == '"' || val[0] == '\'' {
				if len(val) < 2 || val[len(val)-1] != val[0] {
					return errors.New("unterminated quote")
				}
				val = val[1 : len(val)-1]
			}
			if op == "matches" {
				if _, err := regexp.Compile(val); err != nil {
					return errors.New("invalid regex")
				}
			}
		}
	}
	return nil
}

func splitOutsideQuotes(s, sep string) []string {
	var out []string
	var cur strings.Builder
	var q byte
	for i := 0; i < len(s); {
		if q == 0 && strings.HasPrefix(s[i:], sep) {
			out = append(out, cur.String())
			cur.Reset()
			i += len(sep)
			continue
		}
		if q == 0 && (s[i] == '"' || s[i] == '\'') {
			q = s[i]
		} else if q != 0 && s[i] == q {
			q = 0
		}
		cur.WriteByte(s[i])
		i++
	}
	return append(out, cur.String())
}

func isWithheldEnv(name string) bool {
	return strings.HasPrefix(strings.ToUpper(name), "AGENTICC_") ||
		slices.ContainsFunc(withheldEnvExact, func(v string) bool { return strings.EqualFold(v, name) })
}

func validRelPath(value string) bool {
	if value == "" || value == "." || len(value) > 255 || !fs.ValidPath(value) ||
		strings.ContainsAny(value, `\:`) || strings.ContainsFunc(value, unicode.IsControl) {
		return false
	}
	for part := range strings.SplitSeq(value, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
		stem, _, _ := strings.Cut(part, ".")
		upper := strings.ToUpper(stem)
		if slices.Contains([]string{"CON", "PRN", "AUX", "NUL"}, upper) ||
			len(upper) == 4 && (strings.HasPrefix(upper, "COM") || strings.HasPrefix(upper, "LPT")) && upper[3] >= '1' && upper[3] <= '9' {
			return false
		}
	}
	return true
}
