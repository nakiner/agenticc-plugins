// The Claude Code connection. agenticc starts the program, keeps the processes
// and the conversation, runs the tools and hides credentials; this script knows
// how Claude Code is spoken to: its stream-json control protocol, its transcript
// format and what its result lines say. One instance follows one process.
"use strict";

const SERVER = "ag", PREFIX = "mcp__ag__";
const ANNOUNCED = ["environment", "model", "session_context", "date"];
const QUEUED = "queued_command";
const HIDDEN = "claude_binary_hidden_usage";
const LOGIN = /oauth|token (has )?expired|session expired|not logged in|please (run )?\/?login|invalid (x-)?api[ -]?key|authentication[_ ](error|failed)|unauthorized/i;
const UNANSWERED = /^(API Error: )?(Request timed out|Unable to connect to API|Connection error)/i;
const BAD_CERTIFICATE = /SSL|certificate/i;
const UNREADABLE = /no conversation found|failed to (load|parse|read|resume)|(invalid|unexpected|malformed|unknown) (transcript|session|conversation|entry|message)|transcript/i;
const ADDRESS = /[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}/g;

// JSON with members that are kept as they were written: each stands as a mark
// nobody else can know, until the text is made.
const MARK = `raw${Math.random()}${Math.random()}:`;
let raws = [];
class Raw {
  constructor(text) { this.text = text; }
  toJSON() { return MARK + (raws.push(this.text) - 1) + ";"; }
}
const raw = text => new Raw(text || "{}");
function json(v) {
  raws = [];
  const [first, ...rest] = JSON.stringify(v).split('"' + MARK);
  let out = first;
  for (const part of rest) {
    const end = part.indexOf(';"');
    out += raws[part.slice(0, end)] + part.slice(end + 2);
  }
  return out;
}
const quote = text => JSON.stringify(text);
const send = v => program.send(json(v));
const fail = (kind, message, more) => program.fail(JSON.stringify({kind, message, ...more}));
const bare = name => name.startsWith(PREFIX) ? name.slice(PREFIX.length) : name;

let b;                    // what this process was started for
let offered = new Set();  // the tools it may name
let checked = false;      // its own report of its tools was accepted
let model = "";           // the model it reported
let held = [];            // tool calls it asked about before their message ended
let todo = {};            // what this round brings
let results = new Map();  // results it has not asked for yet
let openCall = null;      // the transcript left this call pending
let m = message();        // the message being read
let streamed = sum(), hour = 0;               // use of the messages since the last result line
let reported = {}, costs = {}, total = 0;     // the last result line's running totals
let limit = null, skipped = 0, replied = false, stopping = false, opening = false;
let titling = "";         // the request for a title whose cost no result line told yet
let waiting = 0;          // until when complete waits for a call's arguments, 0 for not

// --- The transcript a new process resumes from. -----------------------------

let same, parent = null, stamp = 0, notes = [], known = [], learning = true;

// The program puts these words after the results of a turn it was resumed in the middle of,
// and not into its file. continued holds the calls they follow: the next process repeats
// them there, or it misses the cache from there on.
const CONTINUE = "Continue from where you left off.";
let continued = [];

// A message sent while the program waits for results is queued, and it puts it behind them as
// a row of a kind of its own. midTurn holds those rows with the call they follow: the next
// process gets each in its place, filled with the words the chat has.
let midTurn = [], follows = [];
let words = null; // such a message of this round: the call it follows, its row once it is there

on("begin", text => {
  b = JSON.parse(text);
  program.steers?.();
  program.titles?.();
  stamp = b.now;
  for (const t of b.tools) offered.add(t.name);
  const kept = JSON.parse(b.note || "[]");
  known = kept.filter(a => a.at < b.messages);
  continued = kept.filter(a => a.call).map(a => a.call);
  midTurn = kept.filter(a => a.row);
  notes = known.slice();
});

const exposed = name => b.marked ? PREFIX + name : name;

// entry is one line of the transcript; value is JSON text. A long chat has thousands of
// lines, so they are put together from texts: to stringify an object takes ten times longer.
function entry(type, what, value) {
  const uuid = program.uuid(), before = parent === null ? "null" : `"${parent}"`;
  stamp += 5;
  parent = uuid;
  same ??= `","sessionId":${quote(b.session)},"userType":"external","cwd":${quote(b.work)},"version":${quote(b.version)},"`;
  return `{"parentUuid":${before},"isSidechain":false,"type":"${type}","uuid":"${uuid}","timestamp":"${new Date(stamp).toISOString()}${same}${what}":${value}}`;
}

// again puts an entry the program announced earlier into this chain.
function again(line) {
  const uuid = program.uuid();
  stamp += 5;
  const fields = Object.assign({}, line, {parentUuid: parent, uuid, sessionId: b.session, timestamp: new Date(stamp).toISOString(), cwd: b.work, version: b.version});
  parent = uuid;
  return sorted(fields);
}

function sorted(v) {
  if (Array.isArray(v)) return "[" + v.map(sorted).join(",") + "]";
  if (v === null || typeof v !== "object") return JSON.stringify(v);
  return "{" + Object.keys(v).sort().map(k => JSON.stringify(k) + ":" + sorted(v[k])).join(",") + "}";
}

on("restore", text => {
  const t = JSON.parse(text), out = [];
  const add = (...args) => out.push(entry(...args));
  if (t.role !== "results" || !t.open || t.results.length > 1)
    while (notes.length && notes[0].at <= t.at) out.push(...notes.shift().lines.map(again));
  if (t.role === "user") {
    const put = midTurn.find(a => follows.includes(a.after));
    if (put) out.push(again({...put.row, attachment: {...put.row.attachment, prompt: turnContent(t.messages)}}));
    else add("user", "message", json({role: "user", content: turnContent(t.messages)}));
  }
  follows = t.role === "results" ? t.results.map(r => r.id) : [];
  if (t.role === "assistant") {
    const id = "msg_ag" + String(t.at).padStart(24, "0");
    for (const block of assistantBlocks(t))
      add("assistant", "message", `{"id":"${id}","type":"message","role":"assistant","model":${quote(b.model)},"content":[${block}],` +
        `"stop_reason":"${t.calls ? "tool_use" : "end_turn"}","stop_sequence":null,"usage":{"input_tokens":0,"output_tokens":0}}`);
  }
  if (t.role === "results") {
    // The last result of the newest calls stays out: the program finds its call
    // pending, asks for it, and gets it (answer).
    const last = t.open ? t.results.pop() : null;
    const blocks = t.results.map(r =>
      `{"type":"tool_result","tool_use_id":${quote(r.id)},"content":${resultContent(r.text, r.id === t.notes_for ? t.notes || [] : [])}}`);
    if (!last && continued.includes(t.results.at(-1).id)) blocks.push(textBlock(CONTINUE));
    if (blocks.length) add("user", "message", `{"role":"user","content":[${blocks}]}`);
    if (last) {
      openCall = last.id;
      add("attachment", "attachment", json({type: "hook_deferred_tool", toolUseID: last.id, toolName: exposed(last.tool), toolInput: raw(last.args),
        hookName: "settings", hookEvent: "PreToolUse", permissionMode: "default"}));
    }
  }
  return out.join("\n");
});

const textBlock = text => `{"type":"text","text":${quote(text)}}`;
const useBlock = (id, name, input) => `{"type":"tool_use","id":${quote(id)},"name":${quote(exposed(name))},"input":${input || "{}"}}`;

// assistantBlocks are the blocks of a reply as JSON texts.
function assistantBlocks(t) {
  if (t.kept) return JSON.parse(t.kept).map((block, i) => {
    if (block.type !== "tool_use") return JSON.stringify(block);
    return useBlock(block.id, bare(block.name), program.raw(i + ".input", t.kept));
  });
  if (t.foreign) {
    const n = JSON.parse(t.foreign).filter(x => x.type === "thinking" || x.type === "redacted_thinking").length;
    if (n) program.dropped(n);
  }
  const out = [];
  if (t.text) out.push(textBlock(t.text));
  for (const c of t.calls || []) out.push(useBlock(c.id, c.tool, c.args));
  return out.length ? out : [textBlock("(no reply)")]; // the API refuses an empty turn
}

const picture = i => ({type: "image", source: {type: "base64", media_type: i.type, data: i.data}});

function resultContent(text, notes) {
  if (text === "" && !notes.length) return '""';
  const out = [textBlock(text)];
  for (const n of notes) out.push(textBlock(n.text), ...(n.images || []).map(i => JSON.stringify(picture(i))));
  return `[${out}]`;
}

// turnContent is one user turn of one or more messages. Every text but the last
// ends with a blank line, and a repeated host note is sent once.
function turnContent(messages) {
  if (messages.length === 1) {
    const {text, images} = messages[0];
    return images ? [{type: "text", text}, ...images.map(picture)] : text;
  }
  const out = [], seen = new Set();
  let last = -1;
  for (const {text, host, images} of messages) {
    if (host && !images) {
      if (seen.has(text)) continue;
      seen.add(text);
    }
    last = out.length;
    out.push({type: "text", text}, ...(images || []).map(picture));
  }
  for (let i = 0; i < last; i++)
    if (out[i].type === "text" && !out[i].text.endsWith("\n\n")) out[i].text = out[i].text.replace(/\n$/, "") + "\n\n";
  return out;
}

on("unreadable", text => UNREADABLE.test(text));

// What the program announced after the first message has to stand in the same
// place when it is resumed, or it misses the cache from there on.
on("rest", () => {
  if (learning) {
    if (!program.file()) return null;
    const found = [];
    let user = false, complete = false;
    for (let line; !complete && (line = program.next()) !== null;) {
      const e = JSON.parse(line);
      if (e.type === "user") user = true;
      else if (e.type === "api-request") complete = true;
      else if (user && e.type === "attachment" && ANNOUNCED.includes(e.attachment?.type)) found.push(e);
    }
    if (!complete) return null;
    for (const a of known) found.splice(0, a.lines.length);
    if (found.length) known.push({at: b.messages, lines: found});
    learning = false;
  }
  return JSON.stringify([...known, ...continued.slice(-200).map(call => ({call})), ...midTurn.slice(-200)]);
});

// The user entry the newest reply answered, or "" when something was announced
// after it: a touch that resumes there does not write the reply to the cache.
on("resume_at", () => {
  let at = "", asked = "";
  if (!program.file()) return "";
  for (let line; (line = program.next()) !== null;) {
    const e = JSON.parse(line);
    if (e.type === "user") asked = e.uuid || "";
    else if (e.type === "assistant") at = asked;
    else if (e.attachment?.type === QUEUED || ANNOUNCED.includes(e.attachment?.type)) asked = "";
  }
  return at;
});

// --- The round. ---------------------------------------------------------------

on("stop", () => {
  stopping = true;
  waiting = 0;
  send({type: "control_request", request_id: "req_interrupt", request: {subtype: "interrupt"}});
});

on("turn", text => {
  todo = JSON.parse(text);
  limit = null; skipped = 0; waiting = 0; replied = false;
  m = message();
  results = new Map((todo.results || []).filter(r => !openCall || r.id === openCall).map(r => [r.id, r]));
  todo.last = todo.results?.at(-1).id;
  if (openCall) {
    program.trace(`the binary adds ${quote(CONTINUE)} to the resumed turn`);
    continued = [...continued.filter(call => call !== openCall), openCall];
  }
  openCall = null;
  if (todo.prompt) send({type: "user", message: {role: "user", content: turnContent(todo.prompt)}, parent_tool_use_id: null, session_id: "default"});
  // Before the results, so that it is there when the last call ends. As it is written: without
  // the mark a text that begins with "/" is a command and waits for the end of the turn.
  words = todo.words ? {after: todo.last, row: null} : null;
  if (words) send({type: "user", message: {role: "user", content: turnContent(todo.words)}, parent_tool_use_id: null, session_id: "default", priority: "next", client_composed: true});
  // Answered beside the turn, by a small model of its choice. persist: the chat is agenticc's.
  if (todo.title) send({type: "control_request", request_id: titling = todo.title.id, request: {subtype: "generate_session_title", description: todo.title.text, persist: false}});
  const asked = held;
  held = [];
  opening = true;
  for (const one of asked) answer(one);
  opening = false;
  if (held.length) fail("plain", "the binary asked to run a tool call agenticc holds no result for; refusing");
});

on("line", text => {
  const e = JSON.parse(text);
  if (waiting) { // the time of within begins anew with each line
    const left = waiting - Date.now();
    if (left <= 0) return late();
    program.within(left);
  }
  switch (e.type) {
    case "stream_event": return e.event && event(e.event);
    case "control_request": return e.request && answer({id: e.request_id, request: e.request, input: undefined});
    case "control_response": return opened(e.response);
    case "assistant":
      for (const [i, c] of (Array.isArray(e.message?.content) ? e.message.content : []).entries()) {
        const input = c.type === "tool_use" && c.id ? program.raw(`message.content.${i}.input`) : null;
        if (input !== null) m.read.set(c.id, input);
      }
      return waiting && complete();
    case "system": return e.subtype === "init" && accept(e);
    case "rate_limit_event": {
      const l = e.rate_limit_info;
      if (!l) return;
      if (!replied) limit = l;
      return program.limit(JSON.stringify({status: l.status, resetsAt: l.resetsAt, rateLimitType: l.rateLimitType, utilization: l.utilization}));
    }
    case "result": return waiting ? late() : result(e);
  }
});

function opened(r) {
  if (titling && r?.request_id === titling) return titled(r);
  if (r?.request_id !== "req_init") return;
  if (r.subtype !== "success") return fail("plain", "the binary refused to start a session: " + (r.error || ""));
  program.ready(b.list ? JSON.stringify(models(r.response || {})) : "{}");
}

// titled gives the title on. A version that knows no such request answers with an error.
function titled(r) {
  if (r.subtype !== "success") titling = "";
  program.title(r.subtype === "success" && r.response?.title || "");
}

// models is what the program offers this account. The account's address stays here.
function models(answer) {
  const byID = new Map();
  for (const x of answer.models || []) {
    const id = x.resolvedModel || (x.value?.startsWith("claude-") ? x.value : "");
    if (!id || byID.has(id) && x.value !== id) continue;
    byID.set(id, {id, name: x.displayName, about: x.description, efforts: x.supportsEffort ? x.supportedEffortLevels : [], thinking_off: !!x.supportsThinkingOff});
  }
  return {models: [...byID.values()], plan: answer.account?.subscriptionType};
}

// accept checks what the program says it runs with, before any of its output is used.
function accept(e) {
  for (const name of e.tools || []) {
    if (!offered.has(bare(name))) return fail("plain", "the binary reports a tool agenticc did not offer: " + name, {shown: "billed"});
    if (bare(name) !== name) program.mark();
  }
  if (e.apiKeySource !== "none")
    return fail("plain", `the binary would bill an API key (source ${JSON.stringify(e.apiKeySource || "")}), not its own login; refusing`, {shown: "billed"});
  if (b.model && e.model !== b.model) return fail("plain", `asked for model ${b.model}, the binary chose ${e.model}`, {shown: "billed"});
  model = e.model;
  program.own(e.session_id || "");
  checked = true;
}

function message() { return {blocks: new Map(), read: new Map(), usage: {}, started: false, stopped: false, stop: ""}; }

function event(e) {
  if (replied) return program.broken(); // a further message nobody asked for
  if (waiting) return late();
  if (!checked) return fail("plain", "the binary answered before reporting its tools; refusing its output", {shown: "billed"});
  if (results.size) return fail("restart", "the binary continued without the tool results", {shown: "billed"});
  switch (e.type) {
    case "content_block_delta": {
      const block = m.blocks.get(e.index || 0), d = e.delta;
      if (!block || !d) return broken("delta for an unknown content block");
      switch (d.type) {
        case "text_delta": block.text.push(d.text); return program.text(d.text);
        case "thinking_delta": block.text.push(d.thinking); return program.thinking(d.thinking);
        case "signature_delta": return void block.signature.push(d.signature);
        case "input_json_delta": return program.input(m.key + (e.index || 0), block.name, d.partial_json || "");
      }
      return;
    }
    case "message_start":
      if (m.started) return broken("a second message started before the first ended");
      m.started = true;
      m.key = (e.message?.id || "") + skipped + ":";
      heard();
      return use(e.message?.usage);
    case "content_block_start": {
      const c = e.content_block;
      if (!m.started || !c) return broken("content block outside a message");
      m.blocks.set(e.index || 0, {type: c.type, id: c.id || "", name: c.name || "", data: c.data, text: [c.text || c.thinking || ""],
        signature: [c.signature || ""], input: c.input === undefined ? "" : program.raw("event.content_block.input")});
      return;
    }
    case "message_delta":
      if (e.delta?.stop_reason) m.stop = e.delta.stop_reason;
      return use(e.usage);
    case "message_stop":
      if (!m.started) return broken("message end without a start");
      m.stopped = true;
      count(m.usage);
      return complete();
  }
}

// heard is whether the program put the words behind the results, by its own file. If the
// reply came without them, they would be answered in a turn of their own, after it.
function heard() {
  if (!words || words.row) return true;
  if (!program.file()) return false;
  let behind = false;
  for (let line; (line = program.next()) !== null;) {
    if (!line.includes(behind ? QUEUED : words.after)) continue;
    const e = JSON.parse(line), content = e.message?.content;
    if (behind && e.attachment?.type === QUEUED) words.row = e;
    behind ||= e.type === "user" && Array.isArray(content) && content.some(c => c.tool_use_id === words.after);
  }
  return !!words.row;
}

const broken = why => fail("stream", "claude sdk: " + why, {shown: "partial"});

// use keeps the latest value of each counter: later ones omit what did not change.
function use(u) {
  if (!u) return;
  for (const k of ["input_tokens", "output_tokens", "cache_read_input_tokens", "cache_creation_input_tokens"])
    if (u[k] != null) m.usage[k] = u[k];
  if (u.cache_creation?.ephemeral_1h_input_tokens != null) m.usage.long = u.cache_creation.ephemeral_1h_input_tokens;
  if (u.output_tokens_details) m.usage.thinking = u.output_tokens_details.thinking_tokens;
}

const texts = type => [...m.blocks.keys()].sort((x, y) => x - y).map(i => m.blocks.get(i)).filter(x => x.type === type).map(x => x.text.join("")).join("");

const whole = ["", "end_turn", "stop_sequence", "tool_use"]; // reasons to stop that leave a whole message

function said(more) {
  const u = m.usage;
  return {text: texts("text"), thinking: texts("thinking"), partial: !m.stopped, ...more,
    usage: {input: u.input_tokens, output: u.output_tokens, read: u.cache_read_input_tokens, write: u.cache_creation_input_tokens, write_long: u.long, reasoning: whole.includes(m.stop) ? u.thinking : undefined}};
}

on("cut", () => JSON.stringify(said()));

// complete turns the ended message into the reply. When a call's arguments are
// no JSON object it waits for the program's own reading of them.
function complete() {
  if (!heard()) return fail("restart", "the binary answered without the message that was sent during its turn", {shown: "partial"});
  const stops = {
    max_tokens: ["output_limit", "response truncated (stop_reason max_tokens)"],
    refusal: ["model_refused", "the model refused (stop_reason refusal)"],
    pause_turn: ["paused", "the provider paused the turn (stop_reason pause_turn)"],
    model_context_window_exceeded: ["plain", "the reply reached the model's context window (stop_reason model_context_window_exceeded)"],
  };
  if (!whole.includes(m.stop)) {
    const [kind, text] = stops[m.stop] || ["plain", `unknown stop_reason ${JSON.stringify(m.stop)}`];
    return fail(kind, text, {reason: m.stop, tokens: m.usage.output_tokens, shown: "partial"});
  }
  const calls = [], keep = [], own = []; // own: calls the program answers itself
  let signed = false;
  for (const i of [...m.blocks.keys()].sort((x, y) => x - y)) {
    const x = m.blocks.get(i);
    if (x.type === "text") keep.push({type: "text", text: x.text.join("")});
    else if (x.type === "thinking") {
      const signature = x.signature.join("");
      signed ||= signature !== "";
      keep.push({type: "thinking", thinking: x.text.join(""), signature: signature || undefined});
    } else if (x.type === "redacted_thinking") {
      signed ||= !!x.data;
      keep.push({type: x.type, data: x.data});
    } else if (x.type === "tool_use") {
      if (!x.id || !x.name) return fail("plain", "the binary sent a tool call without a name or id", {shown: "partial"});
      const tool = bare(x.name);
      let args = program.input_text(m.key + i) || x.input || "{}";
      if (!program.object(args)) {
        const read = m.read.get(x.id);
        if (read === undefined) {
          if (!waiting) { waiting = Date.now() + 10000; program.within(10000); }
          return;
        }
        if (program.object(read) && Object.keys(JSON.parse(read)).join() === "__unparsedToolInput") { own.push(tool); continue; }
        if (!program.object(read)) return rejected(tool, args);
        args = read;
      }
      if (!offered.has(tool)) { own.push(tool); continue; }
      calls.push({id: x.id, tool, args});
      keep.push({type: "tool_use", id: x.id, name: x.name, input: raw(args)});
    }
  }
  if (waiting) { waiting = 0; program.within(0); }
  for (const one of held) if (!take(one, new Map(calls.map(c => [c.id, c])), true)) return;
  if (own.length && !calls.length) {
    if (skipped + 1 >= 3) return rejected(own[0], "");
    skipped++;
    program.skipped(JSON.stringify(said({cause: "binary_answered_tool_call"})));
    m = message();
    return;
  }
  if (words?.row.attachment.prompt !== undefined) midTurn.push({after: words.after, row: {...words.row, attachment: {...words.row.attachment, prompt: ""}}});
  words = null;
  replied = !calls.length;
  program.reply(JSON.stringify(said({calls, keep: signed ? json(keep) : ""})), replied);
}

const rejected = (tool, args) => fail("call", `tool call ${tool}: its input is not a JSON object`,
  {tool, arguments: args.length > 400 ? args.slice(0, 400).replace(/[\uD800-\uDBFF]$/, "") + "…" : args, shown: "partial"});
const late = () => fail("call", "a tool call arrived with input that is not a JSON object", {shown: "partial"});
on("late", late);

// --- The program's questions. ---------------------------------------------------

function answer(one) {
  const {id, request: q} = one;
  const reply = response => send({type: "control_response", response: {subtype: "success", request_id: id, response}});
  // The opening asks for this hook. It blocks nothing: with it a resumed process
  // asks about a call it finds pending.
  if (q.subtype === "hook_callback") return reply({hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "allow"}});
  if (q.subtype === "can_use_tool") return reply(offered.has(bare(q.tool_name || ""))
    ? {behavior: "allow", updatedInput: raw(program.raw("request.input") || "null")} : {behavior: "deny", message: "agenticc did not offer this tool"});
  if (q.subtype !== "mcp_message" || !q.message) return reply({});
  const {id: call, method, params} = q.message;
  const mcp = result => reply({mcp_response: {jsonrpc: "2.0", id: call, result}});
  if (method === "initialize") return mcp({protocolVersion: params?.protocolVersion || "2025-06-18", capabilities: {tools: {}}, serverInfo: {name: SERVER, version: "0"}});
  // Without the mark a result of more than 50,000 characters goes to a file no
  // offered tool can open.
  if (method === "tools/list") return mcp({tools: b.tools.map(t =>
    ({name: t.name, description: t.description, inputSchema: raw(t.parameters || '{"type":"object"}'), _meta: {"anthropic/maxResultSizeChars": 500000}}))});
  if (method !== "tools/call") return mcp({});
  const use = params?._meta?.["claudecode/toolUseId"] || "";
  // It asks as soon as a call is complete, before its message has ended: kept
  // until the loop has a result for exactly that call.
  if (!results.size) return void held.push(one);
  const r = take(one, results);
  if (!r) return;
  results.delete(use);
  const content = [{type: "text", text: r.text}];
  if (use === todo.last) {
    for (const text of todo.notes || []) content.push({type: "text", text});
    for (const i of todo.images || []) content.push({type: "image", data: i.data, mimeType: i.type});
  }
  mcp({content});
}

// take finds the call the program asks about. One agenticc did not get from the
// model, or with another name or other arguments, is refused.
function take(one, from, early) {
  const p = one.request.message.params || {}, id = p._meta?.["claudecode/toolUseId"] || "", call = from.get(id);
  const shown = early ? "billed" : opening ? "" : "partial";
  if (!call) return void fail("plain", `the binary asked to run tool call ${JSON.stringify(id)}, which agenticc holds no result for; refusing`, {shown});
  const want = JSON.parse(call.args || "{}"), got = p.arguments ?? {};
  if (bare(p.name || "") !== call.tool || difference("args", want, got) && difference("args", unescaped(want), unescaped(got)))
    return void fail("plain", `the binary asked for tool call ${JSON.stringify(id)} with another name or arguments than the model's (${
      bare(p.name || "") !== call.tool ? `tool ${JSON.stringify(bare(p.name || ""))}, not ${JSON.stringify(call.tool)}` : difference("args", want, got)}); refusing`, {shown});
  return call;
}

const kind = v => v === null ? "null" : Array.isArray(v) ? "a list" : typeof v;

// difference names the place where two values part and never the text there.
function difference(at, want, got) {
  if (kind(want) !== kind(got)) return `${at}: ${kind(want)} became ${kind(got)}`;
  if (want === null || typeof want !== "object") {
    if (want === got) return "";
    if (typeof want !== "string") return `${at}: another ${kind(want)}`;
    const x = [...want], y = [...got], hex = c => "U+" + c.codePointAt(0).toString(16).toUpperCase().padStart(4, "0");
    const i = x.findIndex((c, i) => i < y.length && c !== y[i]);
    return i < 0 ? `${at}: ${x.length} characters became ${y.length}`
      : `${at}: character ${i} of ${x.length} is ${hex(y[i])}, not ${hex(x[i])} (the binary's text has ${y.length})`;
  }
  if (Array.isArray(want) && want.length !== got.length) return `${at}: a list of ${want.length} became one of another length`;
  for (const k of Object.keys(want).sort()) {
    if (!Object.hasOwn(got, k)) return `${at}.${k} is missing`;
    const d = difference(Array.isArray(want) ? `${at}[${k}]` : `${at}.${k}`, want[k], got[k]);
    if (d) return d;
  }
  for (const k of Object.keys(got).sort()) if (!Object.hasOwn(want, k)) return `${at}.${k} was added`;
  return "";
}

// The program reads \uXXXX that stands written out in an argument.
function unescaped(v) {
  if (typeof v === "string") return v.replace(/\\u([0-9a-fA-F]{4})/g, (_, hex) => String.fromCharCode(parseInt(hex, 16)));
  if (Array.isArray(v)) return v.map(unescaped);
  if (v === null || typeof v !== "object") return v;
  return Object.fromEntries(Object.entries(v).map(([k, x]) => [k, unescaped(x)]));
}

// --- What a result line says of use and price. ------------------------------------

function sum(input = 0, output = 0, read = 0, write = 0) { return {input, output, read, write}; }
const all = t => t.input + t.output + t.read + t.write;
const beyond = (t, seen) => sum(...["input", "output", "read", "write"].map(k => Math.max(t[k] - seen[k], 0)));
// worth weighs tokens as all Claude models price them against each other.
const worth = (t, long) => t.input + 5 * t.output + t.read / 10 + 1.25 * t.write + 0.75 * Math.min(long, t.write);
const positive = n => n > 0 ? n : 0;

function count(u) {
  streamed = sum(streamed.input + positive(u.input_tokens), streamed.output + positive(u.output_tokens),
    streamed.read + positive(u.cache_read_input_tokens), streamed.write + positive(u.cache_creation_input_tokens));
  hour += positive(u.long);
}

function totals(u) {
  if (!u || [u.inputTokens, u.outputTokens, u.cacheReadInputTokens, u.cacheCreationInputTokens].every(n => n == null)) return null;
  return sum(positive(u.inputTokens), positive(u.outputTokens), positive(u.cacheReadInputTokens), positive(u.cacheCreationInputTokens));
}

function result(e) {
  const use = e.modelUsage || {};
  for (const name in use) program.window(name, use[name].contextWindow || 0, use[name].maxOutputTokens || 0);
  const {hidden, priced} = audit(e, use);
  if (stopping || replied) return program.end(JSON.stringify({unmetered: hidden ? HIDDEN : "", priced}));
  const more = {shown: m.started ? "partial" : "billed", unmetered: hidden ? HIDDEN : ""};
  // The program's own words are journaled: never with the account's address.
  const text = (e.result || "").replace(ADDRESS, "[address]") || `the binary ended the turn without a reply (${e.subtype || ""} ${e.terminal_reason || ""})`;
  const status = e.api_error_status || 0;
  if (limit?.status === "rejected") return fail("limit", "subscription limit reached: " + text, {...more, resets_at: limit.resetsAt, status});
  if (status === 401 || LOGIN.test(text)) return fail("login", `the Claude Code login has expired or is not accepted (${text}). Run \`claude\` in a terminal, type /login and sign in, then send the message again; retrying before that cannot succeed`, {...more, status});
  if (m.started) return fail("ended", "the turn ended before the reply did: " + text, more);
  fail("turn", status ? `API error ${status}: ${text}` : text, {...more, status, retry: UNANSWERED.test(text) && !BAD_CERTIFICATE.test(text),
    never_sent: !status && text.includes("Unable to connect to API") && !text.includes("ECONNRESET")});
}

// audit compares the line's running totals with what was streamed: what is
// beyond it was spent unseen. The line's price is told only when it is for
// exactly what was streamed. The use of a title nobody saw either, but it was asked for:
// where the chat's own model wrote it, the one price is for both, and is shared out.
function audit(e, use) {
  const asked = model || b.model, seen = streamed, long = hour, before = reported, paid = costs, sum0 = total;
  streamed = sum(); hour = 0; reported = {}; costs = {};
  for (const name in use) if (use[name].costUSD != null) costs[name] = use[name].costUSD;
  if (e.total_cost_usd != null) total = e.total_cost_usd;
  const found = [];
  let priced;
  for (const name of Object.keys(use).sort()) {
    const now = totals(use[name]);
    if (!now) continue;
    reported[name] = now;
    const spent = beyond(now, before[name] || sum());
    const say = (t, how) => found.push(`model ${name} used ${all(t)} tokens ${how}(input ${t.input}, output ${t.output}, cache read ${t.read}, cache write ${t.write})`);
    const usd = name in costs ? costs[name] - (paid[name] || 0) : e.total_cost_usd != null && Object.keys(use).length === 1 ? total - sum0 : 0;
    const extra = name === asked ? beyond(spent, seen) : spent;
    if (all(extra) && titling) {
      const whole = name === asked && all(spent) === all(seen) + all(extra);
      const part = name !== asked ? usd : whole ? usd * worth(extra, 0) / worth(spent, long) : 0;
      program.title_used(JSON.stringify({...extra, usd: part}));
      if (whole && all(seen) && usd > part) priced = {...seen, write_long: Math.min(long, seen.write), usd: usd - part};
      titling = "";
    } else if (all(extra)) say(extra, name === asked ? "beyond its streamed messages " : "");
    if (name !== asked) continue;
    if (!all(spent) || JSON.stringify(spent) !== JSON.stringify(seen)) continue;
    if (usd > 0) priced = {...spent, write_long: Math.min(long, spent.write), usd};
  }
  if (found.length) program.trace("warning: hidden model use, not in agenticc's accounting: " + found.join("; "));
  return {hidden: found.length > 0, priced};
}
