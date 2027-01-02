package main

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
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
	maxBound      = 1<<53 - 1 // as far as a number of JSON is exact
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
	leastRE      = regexp.MustCompile(`^\d{1,9}\.\d{1,9}\.\d{1,9}$`)
	filledRE     = regexp.MustCompile(`\$\{[^}]*\}?`) // closed or not
	deviceRE     = regexp.MustCompile(`(?i)^(con|prn|aux|nul|conin\$|conout\$|(com|lpt)[1-9¹²³])$`)
	fileNameRE   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	digestRE     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	secretUseRE  = regexp.MustCompile(`\$\{secret\.([^}]*)\}`)
	plainMatchRE = regexp.MustCompile(`^(\*|[A-Za-z0-9_-]*)$`)

	allowedPerms = []string{"kv", "log", "notify", "llm", "http", "microphone", "changes", "chat.send"}
	settingKinds = []string{"bool", "choice", "integer", "number", "text", "list", "secret"}
	argKinds     = []string{"text", "integer", "choice", "file", "place"}
	buttonPlaces = []string{"composer", "message", "changes"}
	panelPlaces  = []string{"panel", "settings"}
	systems      = []string{"darwin", "linux", "windows"}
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
	ownParams     = []string{"response_type", "client_id", "redirect_uri", "state", "code_challenge", "code_challenge_method", "scope"}
	setForAgent   = []string{"HOME", "USERPROFILE", "APPDATA", "LOCALAPPDATA", "TMPDIR", "TEMP", "TMP", "BROWSER"}
	credentialEnv = []string{
		"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "OPENAI_API_KEY", "GEMINI_API_KEY", "GOOGLE_API_KEY",
		"AWS_BEARER_TOKEN_BEDROCK", "AWS_ACCESS_KEY_ID", "AWS_SECRET_ACCESS_KEY", "AWS_SESSION_TOKEN",
	}
	signInPlaceEnv = []string{ // they say where sign-ins are kept
		"CODEX_HOME", "CLAUDE_CONFIG_DIR", "GEMINI_CLI_HOME", "GNUPGHOME",
		"AWS_SHARED_CREDENTIALS_FILE", "AWS_CONFIG_FILE",
		"DOCKER_CONFIG", "NPM_CONFIG_USERCONFIG", "npm_config_userconfig", "GH_CONFIG_DIR", "NETRC",
		"GOOGLE_APPLICATION_CREDENTIALS", "CLOUDSDK_CONFIG", "KUBECONFIG",
	}
)

type manifest struct {
	API         int      `json:"api"`
	Agenticc    string   `json:"agenticc"`
	Name        string   `json:"name"`
	Version     string   `json:"version"`
	Title       string   `json:"title"`
	About       string   `json:"about"`
	License     string   `json:"license"`
	Homepage    string   `json:"homepage"`
	WebSearch   string   `json:"web_search"`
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
	Speech *struct{} `json:"speech"`
	Auth   *struct {
		Authorize string            `json:"authorize"`
		Device    string            `json:"device"`
		Token     string            `json:"token"`
		ClientID  string            `json:"client_id"`
		Scopes    []string          `json:"scopes"`
		Port      int               `json:"port"`
		Params    map[string]string `json:"params"`
		Code      string            `json:"code"`
		Check     string            `json:"check"`
	} `json:"auth"`
	Files []struct {
		Name   string     `json:"name"`
		URL    string     `json:"url"`
		SHA256 string     `json:"sha256"`
		Size   int64      `json:"size"`
		When   *condition `json:"when"` // without it the file is always wanted
	} `json:"files"`
	MCP []struct {
		Name      string            `json:"name"`
		Command   string            `json:"command"`
		Args      []string          `json:"args"`
		Env       map[string]string `json:"env"`
		PassEnv   []string          `json:"pass_env"`
		Install   string            `json:"install"`
		URL       string            `json:"url"`
		Type      string            `json:"type"`
		Headers   map[string]string `json:"headers"`
		Platforms []string          `json:"platforms"`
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
	Connections []connection       `json:"connections"`
	Programs    []installedProgram `json:"programs"`
}

type setting struct {
	Key         string         `json:"key"`
	Label       string         `json:"label"`
	About       string         `json:"about"`
	Kind        string         `json:"kind"`
	Default     jsontext.Value `json:"default"`
	Options     []string       `json:"options"`
	Min         *float64       `json:"min"`
	Max         *float64       `json:"max"`
	Unit        string         `json:"unit"`
	Multiline   bool           `json:"multiline"`
	Placeholder string         `json:"placeholder"`
	VisibleWhen *condition     `json:"visible_when"`
}

type checker struct{ probs []string }

func (c *checker) fail(field, format string, args ...any) {
	if prob := fmt.Sprintf("plugin.json: %s: %s", field, fmt.Sprintf(format, args...)); !slices.Contains(c.probs, prob) {
		c.probs = append(c.probs, prob)
	}
}

func (c *checker) text(field, val string, req bool, limit int) {
	switch {
	case req && strings.TrimSpace(val) == "":
		c.fail(field, "is missing")
	case utf8.RuneCountInString(val) > limit:
		c.fail(field, "is longer than %d characters", limit)
	case strings.ContainsFunc(val, reorders):
		c.fail(field, "must be one line without control characters and ones that change the direction of text")
	}
}

// exact checks a value that a person has to see as it is.
func (c *checker) exact(field, val string) {
	if strings.ContainsFunc(val, invisible) {
		c.fail(field, "must be one line without control characters and invisible ones")
	}
}

// invisible is a character that has no place in what runs or is reached.
func invisible(r rune) bool {
	return r == '\u2800' || unicode.IsControl(r) ||
		unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Variation_Selector, unicode.Other_Default_Ignorable_Code_Point)
}

// reorders is a character that has no place in a readable line.
func reorders(r rune) bool {
	return r != '\t' && unicode.IsControl(r) || r >= 0x202A && r <= 0x202E || r >= 0x2066 && r <= 0x2069 || unicode.In(r, unicode.Zl, unicode.Zp)
}

func reordersLines(r rune) bool { return r != '\n' && r != '\r' && reorders(r) }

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
		strings.ContainsFunc(val, func(r rune) bool { return unicode.IsSpace(r) || invisible(r) }):
		c.fail(field, "%q is not an address without a user name", val)
	case !hostNameRE.MatchString(u.Hostname()) && net.ParseIP(u.Hostname()) == nil:
		c.fail(field, "%+q must name its host with the letters a-z, digits, dots and hyphens; another alphabet is written xn--…", val)
	case u.Scheme == "https":
	case loopback && u.Scheme == "http" && (strings.EqualFold(u.Hostname(), "localhost") || net.ParseIP(u.Hostname()).IsLoopback()):
	default:
		c.fail(field, "%q must begin with https://", val)
	}
}

func (c *checker) plain(field, val string) {
	if len(val) > 4096 {
		c.fail(field, "is longer than 4096 bytes")
	}
	c.exact(field, val)
	if secretUseRE.MatchString(val) {
		c.fail(field, "a secret goes to a host the plugin was granted, never to a program")
	}
}

// program is what an MCP server and a connection have in common; filled are the ${…} that
// agenticc fills in there, envFilled those of env alone.
type program struct {
	command, install string
	args             []string
	env              map[string]string
	passEnv, filled  []string
	envFilled        []string
}

// private is the private folder of a program that speaks ACP, in a value of its env.
const private = "${private}"

func (c *checker) process(field string, p program) {
	value := func(at, val string, more ...string) {
		if c.plain(at, val); !secretUseRE.MatchString(val) {
			c.uses(at, val, slices.Concat(p.filled, more)...)
		}
	}
	env, passEnv := p.env, p.passEnv
	c.text(field+".command", p.command, true, 1000)
	value(field+".command", p.command)
	c.text(field+".install", p.install, false, 500)
	c.count(field+".args", len(p.args), 64)
	c.count(field+".env", len(env), 64)
	c.count(field+".pass_env", len(passEnv), 64)
	for i, a := range p.args {
		value(fmt.Sprintf("%s.args[%d]", field, i), a)
	}
	written := map[string]string{} // as it was first, by its name on Windows
	for _, k := range slices.Sorted(maps.Keys(env)) {
		c.name(field+".env", k, envNameRE, "the name of an environment variable")
		if first, twice := written[strings.ToUpper(k)]; !twice {
			written[strings.ToUpper(k)] = k
		} else if env[first] != env[k] {
			c.fail(field+".env."+k, "is the same variable as %s on Windows, with another value", first)
		}
		value(field+".env."+k, env[k], p.envFilled...)
		if slices.ContainsFunc(passEnv, func(passed string) bool { return strings.EqualFold(passed, k) }) {
			c.fail(field+".env."+k, "is in pass_env too: keep it in pass_env to pass the person's own value, or in env to give one")
		}
	}
	for i, k := range passEnv {
		at := fmt.Sprintf("%s.pass_env[%d]", field, i)
		c.name(at, k, envNameRE, "the name of an environment variable")
		if isWithheldEnv(k) {
			c.fail(at, "%q is a credential variable", k)
		}
	}
}

func (c *checker) platforms(field string, names []string) {
	seen := map[string]bool{}
	for i, name := range names {
		at := fmt.Sprintf("%s.platforms[%d]", field, i)
		c.oneOf(at, name, systems)
		c.once(at, name, seen)
	}
}

func (c *checker) options(field, kind string, opts []string) {
	c.count(field+".options", len(opts), 100)
	if kind != "list" && (kind == "choice") != (len(opts) > 0) {
		c.fail(field+".options", "are for a choice, which needs at least one, and for a list")
	}
	seen := map[string]bool{}
	for i, o := range opts {
		at := fmt.Sprintf("%s.options[%d]", field, i)
		c.text(at, o, true, 100)
		c.once(at, o, seen)
		if kind == "list" && strings.Contains(o, ",") {
			c.fail(at, "must have no comma: an entry of a list has none")
		}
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
	if err := m.inherit(raw); err != nil {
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
	if m.Agenticc != "" && !leastRE.MatchString(m.Agenticc) {
		c.fail("agenticc", "%q must be a version such as 0.9.7", m.Agenticc)
	}
	c.name("name", m.Name, pluginNameRE, slugWords)
	c.exact("version", m.Version)
	for _, f := range [][2]string{{"name", m.Name}, {"title", m.Title}} {
		seen := strings.Map(func(r rune) rune {
			if unicode.In(r, unicode.Cf, unicode.Variation_Selector) {
				return -1
			}
			return r
		}, f[1])
		if strings.EqualFold(strings.TrimSpace(seen), "agenticc") {
			c.fail(f[0], "%q is the name of the program itself", f[1])
		}
	}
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
	if m.WebSearch != "" {
		hosts := map[string]string{"brave": "api.search.brave.com", "exa": "api.exa.ai"}
		c.oneOf("web_search", m.WebSearch, []string{"brave", "exa", "searxng"})
		if len(m.Tools) != 1 || m.Tools[0].Name != "search" || len(m.Permissions) != 1 || !strings.HasPrefix(m.Permissions[0], "net:") {
			c.fail("web_search", "needs exactly one tool, search, and exactly one permission, net:<host>")
		} else if host := hosts[m.WebSearch]; host != "" && m.Permissions[0] != "net:"+host {
			c.fail("web_search", "%s is at %s", m.WebSearch, host)
		}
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
		{"auth", m.Auth != nil && !m.signsIn(), false},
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
		{"ui", len(m.UI), 16}, {"files", len(m.Files), 64},
		{"mcp", len(m.MCP), 16}, {"connections", len(m.Connections), 16}, {"programs", len(m.Programs), 16},
		{"hooks", len(m.Hooks), 64},
	} {
		c.count(lim.field, lim.n, lim.max)
	}

	m.checkCodeAndPerms(c)
	m.checkToolsAndFiles(c)
	m.checkSettings(c)
	m.checkActionsAndUI(c)
	m.checkSpeechAndAuth(c)
	m.checkMCP(c)
	m.checkGives(c)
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
	if !m.hasCode() && len(m.Skills)+len(m.Commands)+len(m.Agents)+len(m.Hooks)+len(m.MCP)+len(m.Connections)+len(m.Programs)+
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
		if strings.ContainsFunc(t.Description, reordersLines) {
			c.fail(f+".description", "must not have control characters or ones that change the direction of text")
		}
		if len(t.Parameters) > 0 {
			if err := checkSchema(t.Parameters, 0); err != nil {
				c.fail(f+".parameters", "is not a JSON Schema agenticc can use: %s", err)
			} else if !isObjectSchema(t.Parameters) {
				c.fail(f+".parameters", `must be a JSON Schema with "type": "object"`)
			}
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
		if fl.When != nil {
			m.checkFileWhen(c, f+".when", *fl.When)
		}
	}
}

func (m manifest) checkFileWhen(c *checker, f string, w condition) {
	at := slices.IndexFunc(m.Settings, func(s setting) bool {
		return s.Key == w.Key && slices.Contains([]string{"bool", "choice", "list"}, s.Kind)
	})
	if at < 0 || len(w.Values) == 0 {
		c.fail(f, "must name a setting of kind bool, choice or list and its values")
		return
	}
	options := m.Settings[at].Options
	if m.Settings[at].Kind == "bool" {
		options = []string{"true", "false"}
	}
	for _, v := range w.Values {
		if len(options) > 0 && !slices.Contains(options, v) {
			c.fail(f+".values", "%q is no value of the setting %s", v, w.Key)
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
		for _, bound := range []*float64{s.Min, s.Max} {
			switch {
			case bound == nil:
			case s.Kind != "integer" && s.Kind != "number":
				c.fail(f, "min and max are for an integer or a number")
			case math.Abs(*bound) > maxBound:
				c.fail(f, "min and max are at most %d, above or below zero", int64(maxBound))
			case s.Kind == "integer" && *bound != math.Trunc(*bound):
				c.fail(f, "min and max of an integer are whole numbers")
			}
		}
		if s.Min != nil && s.Max != nil && *s.Max < *s.Min {
			c.fail(f, "max is below min")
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
	within := func(n float64) error {
		if s.Min != nil && n < *s.Min || s.Max != nil && n > *s.Max {
			return errors.New("is outside min and max")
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
		return within(float64(n))
	case "number":
		var n float64
		if err := read(&n, "a number"); err != nil {
			return err
		}
		return within(n)
	case "list":
		var list []string
		if err := read(&list, "a list of texts"); err != nil {
			return err
		}
		if len(list) > 100 || slices.ContainsFunc(list, func(v string) bool {
			return len(v) > 1000 || strings.ContainsRune(v, ',') || strings.ContainsFunc(v, reorders)
		}) {
			return errors.New("must have at most 100 entries of 1000 bytes, without commas, control characters and line breaks")
		}
		for _, v := range list {
			if len(s.Options) > 0 && !slices.Contains(s.Options, v) {
				return fmt.Errorf("%q is not one of %s", v, strings.Join(s.Options, ", "))
			}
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
		unfit := reorders
		if s.Multiline {
			unfit = reordersLines
		}
		if len(text) > 10_000 || strings.ContainsFunc(text, unfit) {
			return errors.New("must be at most 10000 bytes without control characters, and one line unless multiline is set")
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
	if m.Speech != nil && !m.allows("microphone") {
		c.fail("speech", `needs "microphone" in permissions`)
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
		c.exact("auth.client_id", a.ClientID)
		c.count("auth.scopes", len(a.Scopes), 64)
		for i, sc := range a.Scopes {
			if sc == "" || len(sc) > 200 || strings.ContainsFunc(sc, func(r rune) bool { return unicode.IsSpace(r) || invisible(r) }) {
				c.fail(fmt.Sprintf("auth.scopes[%d]", i), "must be one word of at most 200 characters")
			}
		}
		if a.Port != 0 && (a.Port < 1024 || a.Port > 65535 || a.Authorize == "") {
			c.fail("auth.port", "must be from 1024 to 65535 and is for authorize")
		}
		if a.Authorize == "" && (a.Code != "" || len(a.Params) > 0) {
			c.fail("auth", "params and code go with authorize")
		}
		if a.Code != "" {
			c.https("auth.code", a.Code, false)
		}
		if a.Check != "" {
			c.https("auth.check", a.Check, false)
		}
		c.count("auth.params", len(a.Params), 16)
		for _, k := range slices.Sorted(maps.Keys(a.Params)) {
			c.name("auth.params", k, toolNameRE, "1-64 letters, digits, hyphens and underscores")
			c.text("auth.params."+k, a.Params[k], true, 200)
			c.exact("auth.params."+k, a.Params[k])
			if slices.Contains(ownParams, k) {
				c.fail("auth.params."+k, "is written by agenticc: remove it")
			}
		}
		if !m.signsIn() && !slices.ContainsFunc(m.Permissions, func(p string) bool { return strings.HasPrefix(p, "net:") }) {
			c.fail("auth", "needs a net:<host> permission, or a connection with url and \"secret\": \"login\": the login is sent nowhere else")
		}
	}
}

func (m manifest) checkMCP(c *checker) {
	seenMCP := map[string]bool{}
	for i, s := range m.MCP {
		f := fmt.Sprintf("mcp[%d]", i)
		c.slug(f+".name", s.Name, seenMCP)
		c.platforms(f, s.Platforms)
		if (s.Command == "") == (s.URL == "") {
			c.fail(f, "needs either command or url")
		}
		if s.Command != "" {
			c.process(f, program{command: s.Command, args: s.Args, env: s.Env, passEnv: s.PassEnv, install: s.Install, filled: []string{"plugin"}})
			if s.Type != "" || len(s.Headers) > 0 {
				c.fail(f, "type and headers go with url")
			}
			continue
		}
		c.https(f+".url", s.URL, true)
		if len(s.Args)+len(s.Env)+len(s.PassEnv) > 0 || s.Install != "" {
			c.fail(f, "args, env, pass_env and install go with command")
		}
		if s.Type != "" {
			c.oneOf(f+".type", s.Type, []string{"http", "sse"})
		}
		c.count(f+".headers", len(s.Headers), 32)
		for _, k := range slices.Sorted(maps.Keys(s.Headers)) {
			v := s.Headers[k]
			c.name(f+".headers", k, headerNameRE, "the name of an HTTP header")
			c.text(f+".headers."+k, v, true, 4096)
			c.exact(f+".headers."+k, v)
			for _, use := range secretUseRE.FindAllStringSubmatch(v, -1) {
				if !slices.ContainsFunc(m.Settings, func(st setting) bool { return st.Kind == "secret" && st.Key == use[1] }) {
					c.fail(f+".headers."+k, "%s names no setting of kind secret", use[0])
				}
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

// matchedTools are the names a hook may match: agenticc's own of version 0.9.7 and those of Claude
// Code. A later agenticc may have more: add them here.
var matchedTools = strings.Fields(`agent_report agent_status apply_patch artifacts ask_user background_start background_stop background_wait
	browser_fetch current_time edit_file escalate_model exec format_file get_context_remaining job_kill job_list job_output kept_jobs
	launch_agent list_agents list_files notebook_edit notebook_read outline project_workflow read_file retire_agent search_files send_agent
	shell skill_manage skill_view sleep spawn_agent stop_agent task_board update_plan view_image wait_agents wake_after web_search workflow
	write_file write_stdin Bash Read Write Edit MultiEdit Grep Glob NotebookEdit WebFetch WebSearch`)

func checkHookMatcher(m string) error {
	const known = "no tool that agenticc has: name one, such as shell, read_file, write_file or edit_file, or begin with mcp__ or plugin__"
	m = strings.TrimSpace(m)
	if m == "" {
		return nil
	}
	names := strings.Split(m, "|")
	if slices.ContainsFunc(names, func(name string) bool { return !plainMatchRE.MatchString(strings.TrimSpace(name)) }) {
		re, err := regexp.Compile("^(?:" + m + ")$")
		if err == nil && !strings.HasPrefix(m, "mcp__") && !strings.HasPrefix(m, "plugin__") && !slices.ContainsFunc(matchedTools, re.MatchString) {
			return errors.New("selects " + known)
		}
		return err
	}
	for _, name := range names {
		name = strings.TrimSpace(name)
		ofPlugin := len(name) > len("mcp__") && strings.HasPrefix(name, "mcp__") || len(name) > len("plugin__") && strings.HasPrefix(name, "plugin__")
		switch {
		case name == "":
			return errors.New("empty alternative in matcher")
		case name != "*" && !ofPlugin && !slices.Contains(matchedTools, name):
			return fmt.Errorf("%q is %s", name, known)
		}
	}
	return nil
}

func checkHookCondition(expr string) error {
	for _, orPart := range splitOutsideQuotes(expr, "||") {
		for _, clause := range splitOutsideQuotes(orPart, "&&") {
			field, rest, spaced := strings.Cut(strings.TrimSpace(clause), " ")
			op, val, _ := strings.Cut(strings.TrimSpace(rest), " ")
			val = strings.TrimSpace(val)
			switch {
			case !spaced || val == "" || !slices.Contains([]string{"==", "!=", "contains", "matches"}, op):
				return errors.New(`must be <field> <operator> <value> with spaces between them, such as tool == "shell"; an operator is ==, !=, contains or matches`)
			case !slices.Contains([]string{"tool", "event", "prompt"}, field) && (!strings.HasPrefix(field, "args.") || field == "args."):
				return fmt.Errorf("unknown condition field %q", field)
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

// isWithheldEnv is a variable that no program is given of the person's: a credential, or the place of one.
func isWithheldEnv(name string) bool {
	return isCredentialEnv(name) || slices.ContainsFunc(signInPlaceEnv, func(v string) bool { return strings.EqualFold(v, name) })
}

func isCredentialEnv(name string) bool {
	return strings.HasPrefix(strings.ToUpper(name), "AGENTICC_") ||
		slices.ContainsFunc(credentialEnv, func(v string) bool { return strings.EqualFold(v, name) })
}

// isSetForAgent is a variable that agenticc sets itself for the agent of a connection.
func isSetForAgent(name string) bool {
	return slices.ContainsFunc(setForAgent, func(v string) bool { return strings.EqualFold(v, name) })
}

// validRelPath is a plain path inside the plugin that Linux, macOS and Windows can have.
func validRelPath(value string) bool {
	if value == "" || value == "." || len(value) > 255 || !fs.ValidPath(value) ||
		strings.ContainsAny(value, `\:*?"<>|`) || strings.ContainsFunc(value, invisible) {
		return false
	}
	for part := range strings.SplitSeq(value, "/") {
		if strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
		stem, _, _ := strings.Cut(part, ".")
		if deviceRE.MatchString(strings.TrimRight(stem, " ")) {
			return false
		}
	}
	return true
}
