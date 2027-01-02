package main

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

// A plugin gives connections of three kinds (docs/connections.md): a program that speaks ACP
// (connection with AgentSpec), a program that the plugin's script speaks to
// (installedProgram), and an address (connection with Service).

type connection struct {
	ID        string            `json:"id"`
	Title     string            `json:"title"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Env       map[string]string `json:"env"`
	PassEnv   []string          `json:"pass_env"`
	Install   string            `json:"install"`
	Platforms []string          `json:"platforms"`
	AgentSpec
	Service
}

// AgentSpec is what a program that speaks ACP may have besides how it is started.
type AgentSpec struct {
	Find        []string      `json:"find"`
	VersionArgs []string      `json:"version_args"`
	Home        *agentHome    `json:"home"`
	SignIn      *signIn       `json:"sign_in"`
	Files       []programFile `json:"files"`
	Tools       *hostTools    `json:"host_tools"`
	Session     *struct {
		Mode     string         `json:"mode"`
		Meta     jsontext.Value `json:"meta"`
		Titles   bool           `json:"titles"`
		Counts   bool           `json:"counts"`
		Commands []string       `json:"commands"`
	} `json:"session"`
	Check   *logCheck `json:"check"`
	History *history  `json:"history"`
}

type agentHome struct {
	Folders         []string `json:"folders"`
	KeychainWithout string   `json:"keychain_without"`
	Keychain        bool     `json:"keychain"`
}

type signIn struct {
	Hint       string   `json:"hint"`
	LinkAfter  string   `json:"link_after"`
	LogMissing string   `json:"log_missing"`
	LogDone    []string `json:"log_done"`
	LogShow    []string `json:"log_show"`
}

type hostTools struct {
	Prefix          string         `json:"prefix"`
	ResultBytes     int            `json:"result_bytes"`
	CallSeconds     int            `json:"call_seconds"`
	ListMeta        map[string]any `json:"list_meta"`
	ConversationKey string         `json:"conversation_key"`
	ExtraArgs       []string       `json:"extra_args"`
}

type logCheck struct {
	EachSession string   `json:"each_session"`
	Never       []string `json:"never"`
}

type history struct {
	File   string   `json:"file"`
	Delete []string `json:"delete"`
	Rest   string   `json:"rest"`
}

// programArgs are arguments that are given When a value is there ("!name": is not).
type programArgs struct {
	When string   `json:"when"`
	Args []string `json:"args"`
}

type programEnv struct {
	When  string `json:"when"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

type programFile struct {
	Path string `json:"path"`
	Text string `json:"text"`
}

// Service is what an address has.
type Service struct {
	URL       string            `json:"url"`
	Format    string            `json:"format"`
	ChatGPT   bool              `json:"chatgpt"`
	Headers   map[string]string `json:"headers"`
	Secret    string            `json:"secret"`
	LoginFile *struct {
		Program      string           `json:"program"`
		Path         string           `json:"path"`
		AccessToken  jsontext.Pointer `json:"access_token"`
		RefreshToken jsontext.Pointer `json:"refresh_token"`
		IDToken      jsontext.Pointer `json:"id_token"`
		Account      jsontext.Pointer `json:"account"`
		Token        string           `json:"token"`
		ClientID     string           `json:"client_id"`
	} `json:"login_file"`
	Account jsontext.Pointer `json:"account"`
	Version *struct {
		Min  string           `json:"min"`
		File string           `json:"file"`
		At   jsontext.Pointer `json:"at"`
	} `json:"version"`
	Models *struct {
		URL     string             `json:"url"`
		Headers map[string]string  `json:"headers"`
		List    []jsontext.Pointer `json:"list"`
		modelEntry
		Entries map[string]modelEntry `json:"entries"`
	} `json:"models"`
	Additions []addition `json:"additions"`
}

// modelEntry says how an entry of a list of models is read.
type modelEntry struct {
	ID            []jsontext.Pointer `json:"id"`
	Window        jsontext.Pointer   `json:"window"`
	WindowPercent int                `json:"window_percent"`
	Hidden        *match             `json:"hidden"`
}

type match struct {
	At     jsontext.Pointer `json:"at"`
	Values []string         `json:"values"`
}

type condition struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

type addition struct {
	When    *condition       `json:"when"`
	Body    jsontext.Value   `json:"body"`
	Offered *match           `json:"offered"`
	Applied jsontext.Pointer `json:"applied"`
	Refused []string         `json:"refused"`
}

// installedProgram is a program that the plugin's script speaks to. The fields from Tools on are
// for one that takes tools only from a server which it starts itself.
type installedProgram struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Label       string   `json:"label"`
	Provider    string   `json:"provider"`
	Command     string   `json:"command"`
	Find        []string `json:"find"`
	Install     string   `json:"install"`
	Platforms   []string `json:"platforms"`
	VersionArgs []string `json:"version_args"`
	Versions    struct {
		Min    string   `json:"min"`
		Tested string   `json:"tested"`
		Broken []string `json:"broken"`
	} `json:"versions"`
	Args         []programArgs       `json:"args"`
	Env          []programEnv        `json:"env"`
	PassEnv      []string            `json:"pass_env"`
	Opening      []jsontext.Value    `json:"opening"`
	Says         map[string][]string `json:"says"`
	Home         programHome         `json:"home"`
	SharedSystem bool                `json:"shared_system"`
	ResultBytes  int                 `json:"result_bytes"`
	Efforts      []string            `json:"efforts"`
	When         *condition          `json:"when"` // it is used in place of what has its name without one
	Tools        *hostTools          `json:"host_tools"`
	PerMessage   bool                `json:"per_message"`
	Files        []programFile       `json:"files"`
	SignIn       *signIn             `json:"sign_in"`
	Check        *logCheck           `json:"check"`
	History      *history            `json:"history"`
}

type programHome struct {
	Folders     []string `json:"folders"`
	Env         string   `json:"env"`
	Transcripts string   `json:"transcripts"`
	Suffix      string   `json:"suffix"`
	Leftovers   string   `json:"leftovers"`
	// With Tools.
	KeychainWithout string `json:"keychain_without"`
	Keychain        bool   `json:"keychain"`
	Journal         string `json:"journal"`
}

var (
	numbersRE    = regexp.MustCompile(`^\d{1,9}(\.\d{1,9}){0,7}$`)
	versionRE    = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z.+_-]{0,63}$`)
	suffixRE     = regexp.MustCompile(`^\.[A-Za-z0-9.]{1,20}$`)
	secretNameRE = regexp.MustCompile(`(?i)token|secret|password|api_?key|credential`)
	agentUseRE   = regexp.MustCompile(`\$\{([a-z_]+)(/[^}:]*)?(:json)?\}`) // ${files/<path>} and ${…:json} too

	programValues = []string{"system_file", "model", "tools", "session", "resume", "effort", "thinking_off", "max_output", "short_cache", "alone", "touch", "touch_at", "list"}
	// What an argument of a program with host_tools may have: the program and argument that serve
	// agenticc's tools, and the names of the two variables these read, which stay as they are written.
	closedValues = []string{"model", "effort", "session", "tools", "name", "log", "files", "chat"}
	relayValues  = []string{"relay", "relay_arg", "AGENTICC_ACP_TOOLS_ADDR", "AGENTICC_ACP_TOOLS_TOKEN"}

	// The connections that agenticc has itself, and its providers: a program that speaks ACP and is
	// only the model may not have the name of one, for openai:sdk would read as OpenAI's own.
	builtIn   = []string{"openai:key", "anthropic:key", "gemini:key", "gemini:oauth", "copilot:oauth"}
	providers = []string{"openai", "anthropic", "gemini", "copilot", "bedrock", "vertex"}
	ownFields = []string{"model", "messages", "input", "instructions", "system", "tools", "stream", "contents", "systemInstruction", "system_instruction",
		"generationConfig", "generation_config", "store", "include", "stream_options", "tool_choice", "parallel_tool_calls", "functions", "function_call",
		"prompt", "prompt_cache_key", "prompt_cache_retention", "prompt_cache_options", "previous_response_id", "conversation",
		"context_management", "truncation", "reasoning", "reasoning_effort", "service_tier", "background", "type", "n",
		"max_tokens", "max_completion_tokens", "max_output_tokens"}
	ownHeaders = []string{"authorization", "proxy-authorization", "cookie", "host", "connection", "upgrade", "content-type", "content-length",
		"transfer-encoding", "accept", "accept-encoding", "openai-beta", "x-codex-turn-state"}
)

func connectionName(plugin, id string) string {
	if id == plugin {
		return plugin
	}
	return plugin + "_" + id
}

// connectionID is the full name, by which a person picks the connection.
func (m manifest) connectionID(c connection) string {
	kind := "key"
	switch {
	case c.URL == "" && c.Tools != nil:
		kind = "sdk"
	case c.URL == "":
		kind = "acp"
	case c.LoginFile != nil:
		kind = "borrowed"
	case c.Secret == loginSecret:
		kind = "oauth"
	}
	return connectionName(m.Name, c.ID) + ":" + kind
}

// signsIn reports a connection that uses the login of auth, so no code has to.
func (m manifest) signsIn() bool {
	return slices.ContainsFunc(m.Connections, func(c connection) bool { return c.URL != "" && c.Secret == loginSecret })
}

var drivePath = regexp.MustCompile(`^[A-Za-z]:[/\\]`)

func (m manifest) checkGives(c *checker) {
	if len(m.Connections)+len(m.Programs) > 0 && m.Name != "" {
		if m.Name[0] <= '9' {
			c.fail("name", "%q must begin with a letter: a connection is named after it", m.Name)
		}
		if m.Name == "custom" {
			c.fail("name", "custom:… are the providers of the person's own: choose another")
		}
	}
	seen := map[string]bool{}
	for i, cn := range m.Connections {
		f := fmt.Sprintf("connections[%d]", i)
		m.checkGiven(c, f, cn.ID, m.connectionID(cn), cn.Title, cn.Platforms, seen)
		if cn.URL != "" {
			m.checkService(c, f, cn)
			continue
		}
		if !reflect.ValueOf(cn.Service).IsZero() {
			c.fail(f+".url", "is missing, and the fields of an address are there: add it, or remove format, headers, secret, login_file and the like")
		}
		c.once(f+".id", cn.ID, seen) // its files are named without the kind
		if name := connectionName(m.Name, cn.ID); cn.Tools != nil && slices.Contains(providers, name) {
			c.fail(f+".id", "%s:sdk would read as a provider of agenticc's own: choose another id, or leave out host_tools for a program that runs its own loop", name)
		}
		switch windows := drivePath.MatchString(cn.Command); {
		case !windows && !strings.HasPrefix(cn.Command, "/"):
			c.bareName(f+".command", cn.Command)
		case len(cn.Platforms) == 0 || slices.ContainsFunc(cn.Platforms, func(p string) bool { return (p == "windows") != windows }):
			c.fail(f+".command", "is a whole path, which is not one on every system: name in platforms those that have it, or write the name alone")
		}
		c.runs(f, program{command: cn.Command, env: cn.Env, passEnv: cn.PassEnv, install: cn.Install, envFilled: []string{"private"}}, cn.Find, cn.VersionArgs)
		c.count(f+".args", len(cn.Args), 64)
		for j, arg := range cn.Args {
			c.plain(fmt.Sprintf("%s.args[%d]", f, j), arg)
		}
		c.agent(f, cn.AgentSpec, cn.Args)
	}
	if len(m.Programs) == 0 {
		return
	}
	if m.Code.JS == "" {
		c.fail("programs", "need a script that speaks to them, and code.js is missing: add it, or describe a program that speaks ACP in connections")
	}
	for _, p := range m.Permissions {
		if p == "http" || strings.HasPrefix(p, "net:") {
			c.fail("permissions", "%q does not go with programs: what the script learns from a signed-in program must have no way out. Put what needs the network into another plugin", p)
		}
	}
	for i, p := range m.Programs {
		f := fmt.Sprintf("programs[%d]", i)
		if p.When == nil {
			m.checkGiven(c, f, p.ID, m.programID(p), p.Title, p.Platforms, seen)
			p.check(c, f)
		}
	}
	for i, p := range m.Programs {
		if p.When == nil {
			continue
		}
		f := fmt.Sprintf("programs[%d]", i)
		m.checkWhen(c, f+".when", *p.When)
		if !seen[m.programID(p)] {
			c.fail(f+".when", "chooses between two of one name, and nothing without a when is %s: give the connection or program that it stands in for the same id, or remove when", m.programID(p))
		}
		m.checkGiven(c, f, p.ID, m.programID(p), p.Title, p.Platforms, map[string]bool{})
		p.check(c, f)
	}
}

func (m manifest) programID(p installedProgram) string { return connectionName(m.Name, p.ID) + ":sdk" }

// inherit fills in the programs that stand in for a connection, as agenticc does: what the program
// says itself in raw, plugin.json, is read over what the connection says. So an empty value is one
// too, and null leaves out a whole object. args and version_args are always the program's own.
func (m *manifest) inherit(raw []byte) error {
	for i, own := range m.Programs {
		at := slices.IndexFunc(m.Connections, func(c connection) bool { return m.connectionID(c) == m.programID(own) })
		if own.When == nil || at < 0 {
			continue
		}
		var written struct { // read anew, for the lists would be written over
			Connections []connection     `json:"connections"`
			Programs    []jsontext.Value `json:"programs"`
		}
		if err := json.Unmarshal(raw, &written); err != nil {
			return err
		}
		c := written.Connections[at]
		p := installedProgram{Title: c.Title, Command: c.Command, Find: c.Find, Install: c.Install, Platforms: c.Platforms, PassEnv: c.PassEnv,
			ResultBytes: c.Tools.ResultBytes, Tools: c.Tools, Files: c.Files, SignIn: c.SignIn, Check: c.Check, History: c.History}
		for _, name := range slices.Sorted(maps.Keys(c.Env)) {
			p.Env = append(p.Env, programEnv{Name: name, Value: c.Env[name]})
		}
		if c.Home != nil {
			p.Home = programHome{Folders: c.Home.Folders, KeychainWithout: c.Home.KeychainWithout, Keychain: c.Home.Keychain}
		}
		p.Tools.ResultBytes, p.Tools.ConversationKey = 0, "" // no such program has them there
		if err := json.Unmarshal(written.Programs[i], &p); err != nil {
			return err
		}
		if own.Tools != nil && own.Tools.ListMeta != nil {
			p.Tools.ListMeta = own.Tools.ListMeta // one value, not fields
		}
		m.Programs[i] = p
	}
	return nil
}

// checkGiven checks what a connection of any kind has; full is its whole name.
func (m manifest) checkGiven(c *checker, f, id, full, title string, platforms []string, seen map[string]bool) {
	c.name(f+".id", id, pluginNameRE, slugWords)
	if slices.Contains(builtIn, full) {
		c.fail(f+".id", "%s is a connection of agenticc's own: choose another name for the plugin", full)
	}
	if id != "" {
		c.once(f+".id", full, seen)
	}
	if name := connectionName(m.Name, id); m.Name != "" && id != "" && len(name) > 64 {
		c.fail(f+".id", "full name %s is longer than 64 characters", name)
	}
	c.text(f+".title", title, true, 100)
	c.platforms(f, platforms)
}

// runs checks how a connection of either kind starts its program.
func (c *checker) runs(f string, p program, find, versionArgs []string) {
	c.process(f, p)
	c.count(f+".find", len(find), 16)
	for i, dir := range find {
		c.below(fmt.Sprintf("%s.find[%d]", f, i), dir)
	}
	c.count(f+".version_args", len(versionArgs), 8)
	for i, arg := range versionArgs {
		c.plain(fmt.Sprintf("%s.version_args[%d]", f, i), arg)
	}
	const own = "is set by agenticc or is the person's own: remove it"
	for _, k := range slices.Sorted(maps.Keys(p.env)) {
		if isWithheldEnv(k) && !(p.env[k] == private && slices.Contains(p.envFilled, "private") && !isCredentialEnv(k)) {
			c.fail(f+".env."+k, "is a credential variable or says where one is: remove it, the program has its own sign-in; one that says where sign-ins are kept may be ${private}, for a program that speaks ACP")
		}
		if isSetForAgent(k) || strings.EqualFold(k, "PATH") {
			c.fail(f+".env."+k, own)
		}
	}
	for i, k := range p.passEnv {
		if isSetForAgent(k) {
			c.fail(fmt.Sprintf("%s.pass_env[%d]", f, i), "%s "+own, k)
		}
	}
}

func (c *checker) bareName(f, command string) {
	if strings.ContainsAny(command, `/\`) {
		c.fail(f, "is a name, never a path: write the name alone, and in find the folders below the home folder where it may lie")
	}
}

// uses fails on a ${…}, closed or not, that is not one of allowed.
func (c *checker) uses(f, val string, allowed ...string) {
	for _, use := range filledRE.FindAllString(val, -1) {
		if name, closed := strings.CutSuffix(use[2:], "}"); closed && slices.Contains(allowed, name) {
			continue
		}
		known := ""
		if len(allowed) > 0 {
			known = "; it is one of ${" + strings.Join(allowed, "}, ${") + "}"
		}
		c.fail(f, "%s is nothing agenticc fills in here%s", use, known)
	}
}

// agentUses is uses for a text whose ${…} may also be a path in files or stand in JSON.
func (c *checker) agentUses(f, val string, allowed ...string) {
	c.uses(f, agentUseRE.ReplaceAllStringFunc(val, func(use string) string {
		part := agentUseRE.FindStringSubmatch(use)
		if part[2] != "" && (part[1] != "files" || !validRelPath(part[2][1:])) {
			return use
		}
		return "${" + part[1] + "}"
	}), allowed...)
}

// notes are what agenticc takes and what is hardly meant.
func (m manifest) notes() (notes []string) {
	inFiles := func(f, val string, files []programFile) {
		for _, use := range agentUseRE.FindAllStringSubmatch(val, -1) {
			name := strings.TrimPrefix(use[2], "/")
			if use[1] == "files" && name != "" && !slices.ContainsFunc(files, func(file programFile) bool { return file.Path == name || strings.HasPrefix(file.Path, name+"/") }) {
				notes = append(notes, fmt.Sprintf("plugin.json: %s: %s is not in files, and nobody says so when the program looks for it", f, use[0]))
			}
		}
	}
	for i, cn := range m.Connections {
		f := fmt.Sprintf("connections[%d]", i)
		for j, arg := range cn.Args {
			inFiles(fmt.Sprintf("%s.args[%d]", f, j), arg, cn.Files)
		}
		for j, file := range cn.Files {
			inFiles(fmt.Sprintf("%s.files[%d].text", f, j), file.Text, cn.Files)
		}
	}
	for i, p := range m.Programs {
		f := fmt.Sprintf("programs[%d]", i)
		for j, file := range p.Files {
			inFiles(fmt.Sprintf("%s.files[%d].text", f, j), file.Text, p.Files)
		}
		for _, member := range slices.Sorted(maps.Keys(p.Says)) {
			if len(p.Says[member]) == 0 && !strings.Contains(member, ".") {
				notes = append(notes, fmt.Sprintf("plugin.json: %s.says.%s: has no texts, so the script can write no line", f, member))
			}
		}
	}
	return notes
}

// below checks a path below the home folder or in the program's own one. Its parts may
// begin with a dot. agenticc would look for ~/x in a folder called ~.
func (c *checker) below(f, val string) {
	plain := strings.NewReplacer("${session}", "id", "${name}", "name", "${work}", "work").Replace(val)
	for part := range strings.SplitSeq(plain, "/") {
		if val == "~" || strings.HasPrefix(val, "~/") || strings.Contains(part, "$") || !validRelPath(strings.TrimPrefix(part, ".")) {
			c.fail(f, "%q must be a plain path with /, below the program's own folder or the home folder, without ~/ before it: .tool/bin", val)
			return
		}
	}
}

func (c *checker) lines(f string, vals []string, limit int) {
	c.count(f, len(vals), limit)
	for i, val := range vals {
		c.text(fmt.Sprintf("%s[%d]", f, i), val, true, 200)
	}
}

func (c *checker) resultBytes(f string, n int) {
	if n != 0 && (n < 1000 || n > 10_000_000) {
		c.fail(f, "must be from 1000 to 10000000, or absent for all of it")
	}
}

// folders checks a program's own folders below the home folder.
func (c *checker) folders(f string, folders []string, limit int, refused func(string) string) {
	c.count(f, len(folders), limit)
	if len(folders) == 0 {
		c.fail(f, "names no folder: write the program's own one below the home folder, such as .tool")
	}
	for i, folder := range folders {
		at := fmt.Sprintf("%s[%d]", f, i)
		c.below(at, folder)
		if why := refused(folder); why != "" {
			c.fail(at, "%s", why)
		}
		if slices.ContainsFunc(folders[:i], func(other string) bool { return nested(folder, other) || nested(other, folder) }) {
			c.fail(at, "%q lies in another one of the list: keep the outer one", folder)
		}
	}
}

// agent checks what a program that speaks ACP says of itself.
func (c *checker) agent(f string, p AgentSpec, args []string) {
	hasLog := false
	for i, arg := range args {
		c.agentUses(fmt.Sprintf("%s.args[%d]", f, i), arg, "files", "name", "log")
		hasLog = hasLog || strings.Contains(arg, "${log}")
	}
	if p.Home != nil {
		c.home(f, *p.Home)
	}
	c.signIn(f, p, hasLog)
	c.programFiles(f, p)
	if t := p.Tools; t != nil {
		c.hostTools(f, *t)
		// A program that starts the server from one of files has one for all sessions.
		starts := slices.ContainsFunc(p.Files, func(file programFile) bool { return strings.Contains(file.Text, "${relay") })
		c.text(f+".host_tools.conversation_key", t.ConversationKey, starts, 200)
	}
	if s := p.Session; s != nil {
		c.text(f+".session.mode", s.Mode, false, 64)
		if len(s.Meta) > 0 {
			if len(s.Meta) > 4096 || s.Meta.Kind() != jsontext.KindBeginObject {
				c.fail(f+".session.meta", "must be an object of at most 4 KiB")
			}
			c.agentUses(f+".session.meta", string(s.Meta), "system")
		}
		c.count(f+".session.commands", len(s.Commands), 100)
		for i, name := range s.Commands {
			c.name(fmt.Sprintf("%s.session.commands[%d]", f, i), name, toolNameRE, "the name of a command, without /")
		}
	}
	c.logCheck(f, p.Check, hasLog)
	if p.History != nil {
		c.history(f, p)
	}
}

const noLog = "reads a log, and no argument that is always there has ${log}: add the argument that names the program's log file"

func (c *checker) home(f string, h agentHome) {
	c.folders(f+".home.folders", h.Folders, 4, programFolder)
	if file := h.KeychainWithout; file != "" {
		if h.Keychain {
			c.fail(f+".home.keychain_without", "says when the keychain is open, and home.keychain that it always is: give one of them")
		}
		c.below(f+".home.keychain_without", file)
		if !slices.ContainsFunc(h.Folders, func(folder string) bool { return file != folder && nested(file, folder) }) {
			c.fail(f+".home.keychain_without", "%q is in none of the folders", file)
		}
	}
}

func (c *checker) signIn(f string, p AgentSpec, hasLog bool) {
	if s := p.SignIn; s != nil {
		c.text(f+".sign_in.hint", s.Hint, p.Home != nil, 300)
		c.text(f+".sign_in.link_after", s.LinkAfter, false, 200)
		c.text(f+".sign_in.log_missing", s.LogMissing, false, 200)
		c.lines(f+".sign_in.log_done", s.LogDone, 8)
		c.lines(f+".sign_in.log_show", s.LogShow, 8)
		if !hasLog && (s.LogMissing != "" || len(s.LogShow) > 0) {
			c.fail(f+".sign_in", noLog)
		}
	} else if p.Home != nil {
		c.fail(f+".sign_in", "is missing: say in hint how a person signs in to the program")
	}
}

func (c *checker) hostTools(f string, t hostTools) {
	c.name(f+".host_tools.prefix", t.Prefix, toolNameRE, "1-64 letters, digits, hyphens and underscores")
	c.resultBytes(f+".host_tools.result_bytes", t.ResultBytes)
	if t.CallSeconds != 0 && (t.CallSeconds < 10 || t.CallSeconds > 3600) {
		c.fail(f+".host_tools.call_seconds", "must be from 10 to 3600")
	}
	if raw, err := json.Marshal(t.ListMeta); err != nil || len(raw) > 4096 {
		c.fail(f+".host_tools.list_meta", "must be an object of at most 4 KiB")
	}
	c.count(f+".host_tools.extra_args", len(t.ExtraArgs), 16)
	for i, name := range t.ExtraArgs {
		c.name(fmt.Sprintf("%s.host_tools.extra_args[%d]", f, i), name, toolNameRE, "the name of an argument")
	}
}

func (c *checker) logCheck(f string, l *logCheck, hasLog bool) {
	if l == nil {
		return
	}
	if !hasLog {
		c.fail(f+".check", noLog)
	}
	c.text(f+".check.each_session", l.EachSession, true, 200)
	c.lines(f+".check.never", l.Never, 8)
	for _, text := range append(slices.Clone(l.Never), l.EachSession) {
		c.agentUses(f+".check", text, "name")
	}
}

func (c *checker) history(f string, p AgentSpec) {
	h := p.History
	if p.Home == nil {
		c.fail(f+".history", "needs home: a program in its private folder has no history of the person's")
	}
	for _, one := range [][2]string{{"file", h.File}, {"rest", h.Rest}} {
		if one[1] == "" && one[0] == "rest" {
			continue
		}
		at := f + ".history." + one[0]
		c.agentUses(at, one[1], "session")
		c.below(at, one[1])
		if !strings.Contains(path.Base(one[1]), "${session}") {
			c.fail(at, "%q must have ${session} in its last part, so that only the one conversation is deleted", one[1])
		}
	}
	c.count(f+".history.delete", len(h.Delete), 8)
	if len(h.Delete) == 0 {
		c.fail(f+".history.delete", "names no arguments: write those with which the program deletes conversations")
	}
	for i, arg := range h.Delete {
		c.plain(fmt.Sprintf("%s.history.delete[%d]", f, i), arg)
	}
}

// programFiles checks the files of p; more are what their texts may have besides.
func (c *checker) programFiles(f string, p AgentSpec, more ...string) {
	c.count(f+".files", len(p.Files), 16)
	seen := map[string]bool{"name": true} // agenticc keeps ${name} there
	for i, file := range p.Files {
		at := fmt.Sprintf("%s.files[%d]", f, i)
		c.agentUses(at+".path", file.Path, "name")
		c.below(at+".path", file.Path)
		c.once(at+".path", fold(file.Path), seen)
		for _, other := range p.Files {
			if other.Path != file.Path && nested(file.Path, other.Path) {
				c.fail(at+".path", "%q lies in %q, which is a file: rename one of them", file.Path, other.Path)
			}
		}
		if len(file.Text) > 32<<10 || strings.ContainsRune(file.Text, 0) {
			c.fail(at+".text", "must be text of at most 32 KiB")
		}
		c.agentUses(at+".text", file.Text, append(more, "files", "name", "relay", "relay_arg")...)
		if p.Tools == nil && strings.Contains(file.Text, "${relay") {
			c.fail(at+".text", "${relay} serves agenticc's tools and needs host_tools")
		}
	}
}

func (p installedProgram) check(c *checker, f string) {
	c.text(f+".label", p.Label, false, 100)
	if p.Provider != "" {
		c.name(f+".provider", p.Provider, pluginNameRE, slugWords)
	}
	c.bareName(f+".command", p.Command)
	when := func(at, name string) {
		if name = strings.TrimPrefix(name, "!"); name != "" {
			c.oneOf(at+".when", name, p.values())
		}
	}
	c.count(f+".args", len(p.Args), 64)
	for i, group := range p.Args {
		at := fmt.Sprintf("%s.args[%d]", f, i)
		when(at, group.When)
		c.count(at+".args", len(group.Args), 64)
		for j, arg := range group.Args {
			field, bare := fmt.Sprintf("%s.args[%d]", at, j), arg
			if p.Tools != nil {
				bare = strings.ReplaceAll(arg, ":json}", "}")
			}
			c.plain(field, arg)
			c.uses(field, bare, p.inArgs()...)
			if strings.Contains(arg, "${system}") {
				c.fail(field, "${system} is many lines: in an argument it is ${system:json}, inside a JSON string")
			}
		}
	}
	env, seen := map[string]string{}, map[string]bool{}
	for i, e := range p.Env {
		at := fmt.Sprintf("%s.env[%d]", f, i)
		when(at, e.When)
		c.once(at+".name", e.Name, seen)
		if e.Name != "" && strings.EqualFold(e.Name, p.Home.Env) {
			c.fail(at+".name", "%s is the person's own, for home.env names it: remove it here", e.Name)
		}
		env[e.Name] = e.Value
	}
	c.runs(f, program{command: p.Command, env: env, passEnv: p.PassEnv, install: p.Install, filled: p.values()}, p.Find, p.VersionArgs)
	for i, name := range p.PassEnv { // stricter than for ACP: the plugin's code speaks to it
		if secretNameRE.MatchString(name) {
			c.fail(fmt.Sprintf("%s.pass_env[%d]", f, i), "%s names a credential: remove it, the program has its own sign-in", name)
		}
	}
	if v := p.Versions; len(p.VersionArgs) == 0 && !reflect.ValueOf(v).IsZero() {
		c.fail(f+".versions", "need version_args: without them the program is not asked for its version")
	}
	for _, v := range [][2]string{{"min", p.Versions.Min}, {"tested", p.Versions.Tested}} {
		if v[1] != "" && !numbersRE.MatchString(v[1]) {
			c.fail(f+".versions."+v[0], "%q must be up to 8 numbers with dots, such as 2.1.40", v[1])
		}
	}
	c.count(f+".versions.broken", len(p.Versions.Broken), 64)
	for i, version := range p.Versions.Broken {
		c.name(fmt.Sprintf("%s.versions.broken[%d]", f, i), version, versionRE, "one version as the program prints it, such as 2.1.0 or 2.1.0-beta")
	}
	p.checkSays(c, f)
	p.checkHome(c, f+".home")
	for i, effort := range p.Efforts {
		c.name(fmt.Sprintf("%s.efforts[%d]", f, i), effort, pluginNameRE, slugWords)
	}
	c.resultBytes(f+".result_bytes", p.ResultBytes)
	p.checkClosed(c, f)
}

// values are what agenticc fills in for the program, and what when may name.
func (p installedProgram) values() []string {
	if p.Tools != nil {
		return closedValues
	}
	return programValues
}

func (p installedProgram) inArgs() []string {
	switch {
	case p.Tools == nil:
		return programValues
	case !p.PerMessage:
		return slices.Concat(closedValues, relayValues)
	}
	return slices.Concat(closedValues, relayValues, []string{"message", "system"})
}

// checkClosed checks what only a program with host_tools has, and that one can be used: it is given
// agenticc's instructions, and goes on with a conversation after a stop.
func (p installedProgram) checkClosed(c *checker, f string) {
	h := p.Home
	if p.Tools == nil {
		if len(p.Files) > 0 || p.SignIn != nil || p.Check != nil || p.History != nil || h.KeychainWithout+h.Journal != "" || h.Keychain {
			c.fail(f, "has files, sign_in, check, history, home.keychain, home.keychain_without or home.journal, which need host_tools")
		}
		if p.PerMessage {
			c.fail(f+".per_message", "needs host_tools: the program reads one message and nothing after it, so it cannot be answered a call in its lines")
		}
		return
	}
	var always, all []string // the arguments that each start has, and those of any
	resumes := false
	for _, group := range p.Args {
		words := strings.Join(group.Args, "\n")
		if all = append(all, words); group.When == "" {
			always = append(always, words)
		}
		resumes = resumes || group.When == "session" && strings.Contains(words, "${session}")
	}
	given, any := strings.Join(always, "\n"), strings.Join(all, "\n")
	hasLog := strings.Contains(given, "${log}")
	spec := AgentSpec{Home: &agentHome{Folders: h.Folders, KeychainWithout: h.KeychainWithout, Keychain: h.Keychain}, SignIn: p.SignIn, Files: p.Files, Tools: p.Tools, Check: p.Check, History: p.History}
	if len(h.Folders) == 0 {
		c.fail(f+".home.folders", "is missing: a program with host_tools reaches its sign-in nowhere else")
	} else {
		c.home(f, *spec.Home)
	}
	c.signIn(f, spec, hasLog)
	c.programFiles(f, spec, "system")
	c.hostTools(f, *p.Tools)
	c.logCheck(f, p.Check, hasLog)
	if p.History != nil {
		c.history(f, spec)
	}
	if h.Env+h.Transcripts+h.Leftovers != "" || p.SharedSystem || p.Tools.ResultBytes != 0 || p.Tools.ConversationKey != "" {
		c.fail(f+".host_tools", "does not go with home.env, transcripts, leftovers or shared_system, nor has it conversation_key or result_bytes here: the program keeps the conversation, each chat has a process, and result_bytes stands beside host_tools")
	}
	for _, use := range []string{"${message}", "${system:json}"} {
		if strings.Contains(any, use) && !strings.Contains(given, use) {
			c.fail(f+".args", "need %s in a group without when: each start is given it", use)
		}
	}
	ofChat := func(file programFile) bool { return strings.Contains(file.Text, "${system}") }
	if p.PerMessage && (len(p.Opening) > 0 || p.Check != nil) {
		c.fail(f+".per_message", "does not go with opening or check: the program starts with its message, and nothing comes or is looked at before; where the connection of its name has a check, write \"check\": null")
	}
	if p.PerMessage && slices.ContainsFunc(p.Files, func(file programFile) bool { return ofChat(file) && fold(file.Path) == "message.txt" }) {
		c.fail(f+".files", "message.txt is where agenticc puts the message: choose another path")
	}
	if !strings.Contains(any, "${system:json}") && (!slices.ContainsFunc(p.Files, ofChat) || !strings.Contains(given, "${chat}")) {
		c.fail(f+".files", "need one with ${system} in its text, and in args a group without when that has ${chat}, the folder it is in: the program gets agenticc's instructions, and what was said before, only there")
	}
	if !resumes {
		c.fail(f+".args", `need a group {"when": "session", "args": […]} with ${session}: after a stop the next process goes on with the conversation`)
	}
	if h.Journal == "" {
		return
	}
	c.agentUses(f+".home.journal", h.Journal, "session")
	c.below(f+".home.journal", h.Journal)
	if !slices.Contains(strings.Split(h.Journal, "/"), "${session}") {
		c.fail(f+".home.journal", "needs ${session} as a folder of its own, for the person's own conversations are beside it: logs/${session}/log.jsonl")
	} else if len(h.Folders) > 0 {
		if why := programPart(h.Folders[0], h.Journal); why != "" {
			c.fail(f+".home.journal", "%s", why)
		}
	}
}

func (p installedProgram) checkSays(c *checker, f string) {
	c.count(f+".opening", len(p.Opening), 16)
	for i, line := range p.Opening {
		at := fmt.Sprintf("%s.opening[%d]", f, i)
		if line.Kind() != jsontext.KindBeginObject {
			c.fail(at, "must be a JSON object")
		}
		_ = line.Compact() // sent as one line, however it is written here
		c.exact(at, string(line))
	}
	if len(p.Says) == 0 {
		if !p.PerMessage { // what it is given is then the message, as plain text
			c.fail(f+".says", `is missing: name what the script may write to the program, such as {"type": ["user"]}`)
		}
		return
	}
	c.count(f+".says", len(p.Says), 16)
	whole := false
	for _, member := range slices.Sorted(maps.Keys(p.Says)) {
		whole = whole || !strings.Contains(member, ".")
		c.text(f+".says", member, true, 200)
		c.exact(f+".says", member)
		c.count(f+".says."+member, len(p.Says[member]), 64)
		for _, val := range p.Says[member] {
			c.text(f+".says."+member, val, true, 200)
			c.exact(f+".says."+member, val)
		}
	}
	if !whole {
		c.fail(f+".says", "needs a member of the line itself, one without a dot, which every line then has")
	}
}

func (p installedProgram) checkHome(c *checker, f string) {
	h := p.Home
	if reflect.ValueOf(h).IsZero() {
		return
	}
	limit := 1
	if p.Tools != nil {
		limit = 4
	}
	c.folders(f+".folders", h.Folders, limit, func(folder string) string { return programPart(folder, "") })
	if h.Env != "" {
		c.name(f+".env", h.Env, envNameRE, "the name of an environment variable")
		if secretNameRE.MatchString(h.Env) {
			c.fail(f+".env", "%s names a credential, not a folder", h.Env)
		}
	}
	works := func(name, below string) {
		c.below(f+"."+name, below)
		if len(h.Folders) > 0 {
			if why := programPart(h.Folders[0], below); why != "" {
				c.fail(f+"."+name, "%s", why)
			}
		}
	}
	if h.Transcripts != "" {
		if !slices.Contains(strings.Split(h.Transcripts, "/"), "${work}") {
			c.fail(f+".transcripts", "needs ${work} as a folder of its own, for agenticc deletes there and the person's own sessions are beside it: chats/${work}")
		}
		works("transcripts", h.Transcripts)
		c.name(f+".suffix", h.Suffix, suffixRE, "the end of a file's name, such as .jsonl")
	}
	if h.Leftovers != "" {
		works("leftovers", h.Leftovers)
	}
}

func (m manifest) checkService(c *checker, f string, s connection) {
	if s.Command != "" || s.Install != "" || len(s.Args)+len(s.Env)+len(s.PassEnv)+len(s.Platforms) > 0 || !reflect.ValueOf(s.AgentSpec).IsZero() {
		c.fail(f, "command, args, env, home and the other fields of a program do not go with url, which is an address: keep one of the two")
	}
	c.https(f+".url", s.URL, true)
	if strings.ContainsAny(s.URL, "?#") {
		c.fail(f+".url", "must have no ? and no #: agenticc puts the path of the request after it")
	}
	c.oneOf(f+".format", s.Format, []string{"openai", "responses"})
	if s.ChatGPT && s.Format != "responses" {
		c.fail(f+".chatgpt", "is for the format responses")
	}
	c.headers(f+".headers", s.Headers, s.Service)
	m.checkSignIn(c, f, s.Service)
	if v := s.Version; v != nil {
		if !leastRE.MatchString(v.Min) {
			c.fail(f+".version.min", "%q must be a version such as 0.9.7", v.Min)
		}
		if v.File != "" || v.At != "" {
			c.homeFile(f+".version.file", v.File)
			c.pointer(f+".version.at", v.At, true)
		}
	}
	if l := s.Models; l != nil {
		at := f + ".models"
		if strings.Contains(l.URL, "${account}") {
			c.fail(at+".url", "${account} goes into a header, not into an address")
		}
		c.filled(at+".url", l.URL, s.Service)
		c.https(at+".url", strings.NewReplacer("${version}", "1", "${os}", "o", "${arch}", "a", "${account}", "").Replace(l.URL), true)
		c.headers(at+".headers", l.Headers, s.Service)
		c.places(at+".list", l.List)
		c.modelEntry(at, l.modelEntry)
		for _, list := range slices.Sorted(maps.Keys(l.Entries)) {
			if !slices.Contains(l.List, jsontext.Pointer(list)) {
				c.fail(at+".entries", "%q is not in list", list)
			}
			c.modelEntry(at+".entries."+list, l.Entries[list])
		}
	}
	c.count(f+".additions", len(s.Additions), 16)
	given := map[string][]*condition{}
	for i, a := range s.Additions {
		m.checkAddition(c, fmt.Sprintf("%s.additions[%d]", f, i), a, s.Service, given)
	}
}

func (c *checker) places(f string, places []jsontext.Pointer) {
	if c.count(f, len(places), 8); len(places) == 0 {
		c.fail(f, "is missing")
	}
	for i, at := range places {
		c.pointer(fmt.Sprintf("%s[%d]", f, i), at, true)
	}
}

func (c *checker) modelEntry(f string, e modelEntry) {
	c.places(f+".id", e.ID)
	c.pointer(f+".window", e.Window, false)
	if e.WindowPercent < 0 || e.WindowPercent > 100 || e.WindowPercent > 0 && e.Window == "" {
		c.fail(f+".window_percent", "must be from 1 to 100, and is for window")
	}
	c.match(f+".hidden", e.Hidden)
}

func (m manifest) checkSignIn(c *checker, f string, s Service) {
	if (s.Secret == "") == (s.LoginFile == nil) {
		c.fail(f, "needs either secret or login_file: how one signs in")
		return
	}
	if (s.LoginFile != nil || s.Secret == loginSecret) && s.Format != "responses" {
		c.fail(f+".format", "must be responses with a login, which agenticc renews during a turn for that format only; for openai use a setting of kind secret")
	}
	c.pointer(f+".account", s.Account, false)
	switch file := s.LoginFile; {
	case file != nil:
		at := f + ".login_file"
		c.text(at+".program", file.Program, true, 40)
		c.homeFile(at+".path", file.Path)
		c.pointer(at+".access_token", file.AccessToken, true)
		c.pointer(at+".refresh_token", file.RefreshToken, true)
		c.pointer(at+".id_token", file.IDToken, false)
		c.pointer(at+".account", file.Account, false)
		c.https(at+".token", file.Token, false)
		c.text(at+".client_id", file.ClientID, true, 200)
		c.exact(at+".client_id", file.ClientID)
	case s.Secret == loginSecret:
		if m.Auth == nil {
			c.fail(f+".secret", `"login" is the login of auth, and auth is missing: add it, or name a setting of kind secret`)
		}
	case !slices.ContainsFunc(m.Settings, func(st setting) bool { return st.Kind == "secret" && st.Key == s.Secret }):
		c.fail(f+".secret", `%q names no setting of kind secret, and is not "login" for the login of auth`, s.Secret)
	}
}

// homeFile checks a file of another program, which lies in that program's folder.
func (c *checker) homeFile(f, val string) {
	inHome, home := strings.CutPrefix(val, "~/")
	folder := homeFolder(inHome)
	switch owner := strings.TrimPrefix(path.Base(folder), "."); {
	case !home || !fs.ValidPath(inHome) || len(inHome) > 255 || !strings.HasSuffix(inHome, ".json") ||
		strings.ContainsAny(inHome, `\:*?"<>|`) || strings.ContainsFunc(inHome, invisible):
		c.fail(f, "%q must be a .json file in the person's home folder, such as ~/.tool/auth.json", val)
	case owner == "agenticc" || owner == "claude":
		c.fail(f, "%q is in the folder of agenticc or of Claude Code, whose logins no plugin reads: use a login of its own (auth), or for Claude Code its program", val)
	case folder == "":
		c.fail(f, "%q must lie in a folder of its own program, such as ~/.tool/auth.json or ~/.config/tool/auth.json", val)
	}
}

func (c *checker) pointer(f string, val jsontext.Pointer, req bool) {
	switch {
	case val == "" && req:
		c.fail(f, "is missing")
	case val != "" && (!val.IsValid() || len(val) > 500):
		c.fail(f, "%q must be a JSON pointer, such as /tokens/access_token", val)
	}
	c.exact(f, string(val))
}

func (c *checker) headers(f string, headers map[string]string, s Service) {
	c.count(f, len(headers), 32)
	for _, k := range slices.Sorted(maps.Keys(headers)) {
		c.name(f, k, headerNameRE, "the name of an HTTP header")
		if slices.Contains(ownHeaders, strings.ToLower(k)) {
			c.fail(f+"."+k, "is written by agenticc: remove it")
		}
		c.filled(f+"."+k, headers[k], s)
	}
}

// filled checks a value in which ${account} and ${version} stand only if the connection says
// what they are.
func (c *checker) filled(f, val string, s Service) {
	c.text(f, val, true, 4096)
	c.exact(f, val)
	known := []string{"os", "arch"}
	if s.Account != "" {
		known = append(known, "account")
	}
	if s.Version != nil {
		known = append(known, "version")
	}
	c.uses(f, val, known...)
}

func (c *checker) match(f string, one *match) {
	if one == nil {
		return
	}
	c.pointer(f+".at", one.At, true)
	if c.count(f+".values", len(one.Values), 100); len(one.Values) == 0 {
		c.fail(f+".values", "is missing")
	}
}

// checkWhen checks what a person switches with a setting.
func (m manifest) checkWhen(c *checker, f string, w condition) {
	if len(w.Values) == 0 || !slices.ContainsFunc(m.Settings, func(st setting) bool {
		return st.Key == w.Key && (st.Kind == "bool" || st.Kind == "choice")
	}) {
		c.fail(f, "must name a setting of kind bool or choice and its values")
	}
}

// checkAddition checks what a request gets besides. given has the fields of the additions
// before it: two give one field only for different values of the same setting.
func (m manifest) checkAddition(c *checker, f string, a addition, s Service, given map[string][]*condition) {
	if a.When != nil {
		m.checkWhen(c, f+".when", *a.When)
	}
	var fields map[string]jsontext.Value
	if len(a.Body) > 1000 || json.Unmarshal(a.Body, &fields) != nil || len(fields) == 0 {
		c.fail(f+".body", "must be a JSON object of at most 1000 bytes with the fields to add")
	}
	body := slices.Clone(a.Body)
	_ = body.Compact()
	c.exact(f+".body", string(body))
	for _, k := range slices.Sorted(maps.Keys(fields)) {
		if strings.TrimSpace(k) == "" {
			c.fail(f+".body", "has a field without a name")
		}
		if slices.Contains(ownFields, k) {
			c.fail(f+".body."+k, "is written by agenticc: an addition adds a field and changes none")
		}
		if slices.ContainsFunc(given[k], func(other *condition) bool {
			return other == nil || a.When == nil || other.Key != a.When.Key ||
				slices.ContainsFunc(a.When.Values, func(v string) bool { return slices.Contains(other.Values, v) })
		}) {
			c.fail(f+".body."+k, "is given by another addition too: give it once, or for different values of one setting")
		}
		given[k] = append(given[k], a.When)
	}
	if c.match(f+".offered", a.Offered); a.Offered != nil && s.Models == nil {
		c.fail(f+".offered", "is read in the list of models: say in models where that is")
	}
	if (a.Applied != "" || len(a.Refused) > 0) && s.Format != "responses" {
		c.fail(f, "applied and refused are for the format responses")
	}
	if c.pointer(f+".applied", a.Applied, false); a.Applied != "" && !hasText(a.Body, a.Applied) {
		c.fail(f+".applied", "%q must name a text of body: what was asked for", a.Applied)
	}
	c.count(f+".refused", len(a.Refused), 32)
	for i, code := range a.Refused {
		c.name(fmt.Sprintf("%s.refused[%d]", f, i), code, toolNameRE, "an error code of 1-64 letters, digits, hyphens and underscores")
	}
}

// hasText reports a text, not an empty one, at a pointer through objects.
func hasText(raw jsontext.Value, at jsontext.Pointer) bool {
	for name := range at.Tokens() {
		var fields map[string]jsontext.Value
		if raw.Kind() != jsontext.KindBeginObject || json.Unmarshal(raw, &fields) != nil {
			return false
		}
		raw = fields[name]
	}
	var text string
	return len(raw) > 0 && json.Unmarshal(raw, &text) == nil && text != ""
}

// Folders of the home folder in which each program has one of its own. An inner one comes
// first. ~/.local itself is one only for a file.
var (
	sharedFolders = []string{".config", ".cache", ".local/share", ".local/state", ".local", "library/application support", "appdata/roaming", "appdata/local"}
	// Stores of coding agents that hold folders of several programs.
	agentStores = []string{".claude", ".codex", ".gemini", ".hermes"}
	// Where sign-ins and what a person typed lie, on any system.
	secretPlaces = []string{
		".ssh", ".aws", ".gnupg", ".agenticc", ".claude", ".codex", ".gemini", ".hermes", ".docker", ".config/gh", "library/keychains",
		".password-store", ".config/op", ".config/github-copilot", ".orbstack", ".colima", ".lima", ".zsh_sessions", ".bash_sessions",
		"library/application support/1password", "library/group containers/2bua8c4s2c.com.1password", "library/containers/com.1password.1password",
		"library/application support/code", "library/application support/code - insiders", "library/application support/cursor",
		"library/application support/slack", "library/containers/com.tinyspeck.slackmacgap", "library/application support/microsoft/teams",
		"library/containers/com.microsoft.teams2", ".kube", ".config/gcloud", ".azure", ".oci", "library/cookies", "library/safari",
		"library/application support/google/chrome", "library/application support/bravesoftware", "library/application support/microsoft edge",
		"library/application support/firefox", ".mozilla", ".config/google-chrome", ".config/chromium", ".local/share/keyrings", ".config/rclone",
		"library/application support/arc",
		".netrc", "_netrc", ".git-credentials", ".npmrc", ".pypirc", ".config/git/credentials", ".cargo/credentials", ".cargo/credentials.toml",
		".gem/credentials", ".m2/settings.xml", ".m2/settings-security.xml", ".gradle/gradle.properties", ".nuget/nuget/nuget.config",
		".composer/auth.json", ".config/composer/auth.json", ".hex/hex.config", ".zsh_history", ".bash_history", ".sh_history",
		".local/share/fish/fish_history", ".python_history", ".node_repl_history", ".psql_history", ".mysql_history", ".sqlite_history",
		".rediscli_history", ".lesshst", ".vault-token", ".pgpass", ".my.cnf", ".mylogin.cnf", ".terraform.d/credentials.tfrc.json",
		"appdata/roaming/gnupg", "appdata/roaming/github cli", "appdata/roaming/gcloud", "appdata/roaming/microsoft/credentials",
		"appdata/roaming/microsoft/protect", "appdata/roaming/microsoft/crypto", "appdata/roaming/microsoft/vault",
		"appdata/local/microsoft/credentials", "appdata/local/microsoft/vault", "appdata/local/google/chrome/user data",
		"appdata/local/chromium/user data", "appdata/local/microsoft/edge/user data", "appdata/local/bravesoftware",
		"appdata/local/vivaldi/user data", "appdata/roaming/opera software", "appdata/roaming/mozilla/firefox", "appdata/local/microsoft/outlook",
		"appdata/roaming/thunderbird", "appdata/roaming/code", "appdata/roaming/code - insiders", "appdata/roaming/cursor", "appdata/roaming/slack",
		"appdata/roaming/microsoft/teams", "appdata/local/1password", "appdata/local/github-copilot",
		"appdata/roaming/microsoft/windows/powershell/psreadline/consolehost_history.txt", "appdata/roaming/nuget/nuget.config",
	}
)

// programFolder says why rel is not a folder that one program can call its own, or "".
func programFolder(rel string) string {
	folder := fold(path.Clean(rel))
	within := func(inner, outer string) bool { return inner == outer || strings.HasPrefix(inner, outer+"/") }
	parents := slices.DeleteFunc(slices.Clone(sharedFolders), func(s string) bool { return s == ".local" })
	switch {
	case strings.Contains(folder, "~"):
		return fmt.Sprintf("%q has a ~: write the whole name, below the home folder", rel)
	case folder == "." || slices.ContainsFunc(parents, func(parent string) bool { return within(parent, folder) }):
		return fmt.Sprintf("%q holds the data of many programs: name the program's own folder in it, such as .config/tool", rel)
	case !strings.HasPrefix(folder, ".") && !slices.ContainsFunc(parents, func(parent string) bool { return within(folder, parent) }):
		return fmt.Sprintf("%q is not where programs keep their data and may be a person's own: name the program's own folder, such as .tool", rel)
	case slices.ContainsFunc(secretPlaces, func(secret string) bool {
		return within(secret, folder) || within(folder, secret) && !slices.Contains(agentStores, secret)
	}):
		return fmt.Sprintf("%q holds sign-ins of other programs: name a folder that only this program has", rel)
	}
	return ""
}

// programPart is programFolder for the part below of a folder, in which agenticc itself works.
// The folder may then be the whole store of a coding agent.
func programPart(folder, below string) string {
	if !slices.Contains(agentStores, fold(path.Clean(folder))) {
		if why := programFolder(folder); why != "" {
			return why
		}
	}
	if below == "" {
		return ""
	}
	return programFolder(path.Join(folder, below))
}

// homeFolder is the folder of one program that a path in the home folder lies in, such as
// .tool or .config/tool; "" where it lies in none.
func homeFolder(inHome string) string {
	inHome = fold(inHome)
	for _, shared := range sharedFolders {
		if rest, in := strings.CutPrefix(inHome, shared+"/"); in {
			if name, _, inside := strings.Cut(rest, "/"); inside {
				return shared + "/" + name
			}
			return ""
		}
	}
	if name, _, inside := strings.Cut(inHome, "/"); inside && strings.HasPrefix(name, ".") {
		return name
	}
	return ""
}

// nested reports that name is folder or lies in it, as macOS and Windows compare names.
func nested(name, folder string) bool {
	return strings.HasPrefix(fold(name)+"/", fold(folder)+"/")
}
