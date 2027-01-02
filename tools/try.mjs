// Runs a plugin's script without agenticc and prints the actions it emits:
//
//	node tools/try.mjs plugins/<name> '{"event": "open", "panel": "main"}'
//
// Several events may follow each other. Nothing carries the actions out: an answer
// such as http.done or store.value is one more event you pass. An action that agenticc
// would refuse for its fields or for a missing permission ends the run with the reason, and
// none of that answer is printed: agenticc shows and sends nothing of it. What an error in
// done drops, and what stands after done, is not printed either.
//
// A script that speaks to a program (docs/connections.md) is tried with the functions that
// agenticc calls, each by its name with what it is given:
//
//	node tools/try.mjs plugins/<name> '{"line": {"hello": true}}' '{"turn": {"prompt": [{"text": "Hi"}]}}' '{"cut": null}'
//
// You play the program: no program is started. What the script calls of program.* is printed.
// One with per_message is given its message before it starts, so turn comes first.
import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";
import {spawnSync} from "node:child_process";
import {fileURLToPath} from "node:url";

let [dir, ...lines] = process.argv.slice(2);
if (!lines.length) {
  console.error(`usage: node tools/try.mjs plugins/<name> '{"event": "open", "panel": "main"}'
   or: node tools/try.mjs plugins/<name> '{"line": {…}}' '{"turn": {"prompt": [{"text": "Hi"}]}}'   # a script of programs`);
  process.exit(2);
}
// node:vm keeps nothing from a script that wants out, and the script may be another's. So it runs
// in a Node.js that may read this file and the plugin only, start nothing, and has no environment.
if (!process.permission) {
  const self = fs.realpathSync(fileURLToPath(import.meta.url));
  dir = fs.realpathSync(dir);
  const flag = process.allowedNodeEnvironmentFlags.has("--permission") ? "--permission" : "--experimental-permission";
  const {status} = spawnSync(process.execPath, [flag, "--no-warnings", `--allow-fs-read=${self}`, `--allow-fs-read=${path.join(dir, "*")}`, self, dir, ...lines],
    {stdio: "inherit", env: process.env.SystemRoot ? {SystemRoot: process.env.SystemRoot} : {}});
  process.exit(status ?? 1);
}
const manifest = JSON.parse(fs.readFileSync(path.join(dir, "plugin.json"), "utf8"));
if (!manifest.code?.js) {
  console.error("plugin.json names no script in code.js; a Go module is tried with: echo '<request>' | go run ./src/<module>");
  process.exit(2);
}
const given = lines.map(line => JSON.parse(line));
const asProgram = given.every(one => !("event" in one));
if (asProgram ? !manifest.programs?.length : given.some(one => !("event" in one))) {
  console.error('an event needs "event"; the functions of a script that speaks to a program need programs in plugin.json, and stand in a run without events');
  process.exit(2);
}
const near = s => Math.min(Math.max(0, s.min ?? -Infinity), s.max ?? Infinity);
const empty = {bool: () => false, choice: s => s.options[0], integer: near, number: near, text: () => "", list: () => []};
const settings = {};
for (const s of manifest.settings ?? []) {
  if (s.kind !== "secret") settings[s.key] = s.default ?? empty[s.kind](s);
}

// What each action has beside do, and each element of a panel beside kind (docs/events-and-actions.md, docs/panels.md).
const actions = {
  "panel": "id title elements", "composer.insert": "text", "notify": "text level", "progress": "text share",
  "http": "method url headers body body_base64 body_secrets with", "login": "with", "store.get": "keys prefix with", "store.set": "values",
  "changes.threads": "view base threads count", "chat.send": "text", "done": "text data error",
};
const elements = {
  text: "text", table: "columns rows", list: "items", field: "id label value placeholder lines", choice: "id label options value",
  toggle: "id label value", progress: "label share", image: "data alt", button: "id label icon style off",
};
const parts = {
  item: "id label detail buttons", button: "id label icon style off", thread: "id state reply place notes buttons",
  note: "id author text at", place: "file side start end lines before after unique",
};
const needs = {"notify": "notify", "chat.send": "chat.send", "store.get": "kv", "store.set": "kv", "changes.threads": "changes"};

// The fields that hold a text, and those that hold a list of texts, or of rows of them.
const texts = new Set("id title text level method url body body_base64 prefix view base error label placeholder alt icon style detail author at file side state".split(" "));
const lists = new Set("columns rows options keys lines before after body_secrets".split(" "));
const noText = value => value != null && typeof value !== "string"; // agenticc takes null for an empty one

function only(object, own, name, at = "") {
  for (const [field, value] of Object.entries(object)) {
    if (!own.split(" ").includes(field)) throw new Error(`${at}${field}: there is no such field in "${name}", which has: ${own.replaceAll(" ", ", ")}`);
    const text = texts.has(field) || field === "value" && name !== "toggle" || field === "data" && name === "image";
    if (text && noText(value)) throw new Error(`${at}${field}: must be a text`);
    if (lists.has(field) && name !== "field" && [value].flat(2).some(noText)) throw new Error(`${at}${field}: must hold texts`);
  }
}

function each(list, at, name, inside = () => {}) {
  (list ?? []).forEach((one, i) => {
    only(one, parts[name], name, `${at}[${i}].`);
    inside(one, `${at}[${i}].`);
  });
}
const buttons = (one, at) => each(one.buttons, at + "buttons", "button");

function check({do: name, ...rest}) {
  if (name === "end") throw new Error("is for a module; the answer of a script ends when its handlers have returned");
  if (name === "text") throw new Error("is only the answer of a module with speech to a recording");
  if (!Object.hasOwn(actions, name)) throw new Error("there is no such action");
  only(rest, actions[name], name);
  const granted = manifest.permissions ?? [];
  if (needs[name] && !granted.includes(needs[name])) throw new Error(`needs "${needs[name]}" in permissions`);
  if (name === "login" && !manifest.auth) throw new Error('needs "auth" in plugin.json');
  if (["chat.send", "login"].includes(name)) {
    if (person === false) throw new Error("comes only after a click or a command of a person");
    if (once.has(name)) throw new Error("only one for a click or a command");
    once.add(name);
  }
  if (name === "panel" && !(manifest.ui ?? []).some(u => u.id === rest.id && ["panel", "settings"].includes(u.place))) {
    throw new Error(`id: plugin.json has no panel "${rest.id}" in ui`);
  }
  (rest.elements ?? []).forEach(({kind, ...element}, i) => {
    const at = `elements[${i}].`;
    if (!Object.hasOwn(elements, kind)) throw new Error(`${at}kind: "${kind}" is not one of ${Object.keys(elements).join(", ")}`);
    only(element, elements[kind], kind, at);
    each(element.items, at + "items", "item", buttons);
  });
  each(rest.threads, "threads", "thread", (one, at) => {
    if (one.place) only(one.place, parts.place, "place", at + "place.");
    each(one.notes, at + "notes", "note");
    buttons(one, at);
  });
  if (rest.base && rest.view !== "branch") throw new Error("base: is for the view branch");
  if (name === "http") {
    if (rest.headers && (typeof rest.headers !== "object" || Array.isArray(rest.headers))) throw new Error("headers: must be an object");
    for (const [header, value] of Object.entries(rest.headers ?? {})) {
      if (noText(value)) throw new Error(`headers.${header}: must be a text`);
    }
    if ("body" in rest && "body_base64" in rest) throw new Error("body_base64: is in place of body; give one of them");
    const secrets = text => [...String(text ?? "").matchAll(/\$\{secret\.([^}]*)\}/g)].map(use => use[1]);
    if (secrets(rest.url).length) throw new Error("url: a secret goes into a header or the body, never into the address");
    const own = rest.body_secrets ?? []; // any other ${secret.…} in the body is text
    if (own.includes("login")) throw new Error("body_secrets: the login goes into a header, never into the body");
    for (const key of own) {
      const n = secrets(rest.body).filter(one => one === key).length;
      if (n !== 1) throw new Error(`body_secrets: \${secret.${key}} has to stand once in the body, and stands there ${n} times`);
    }
    const used = [...own, ...Object.values(rest.headers ?? {}).flatMap(secrets)];
    if (!URL.canParse(rest.url) || !new URL(rest.url).hostname) throw new Error("url: is not an address with a host");
    const {hostname, protocol} = new URL(rest.url), host = hostname.replace(/^\[|\]$/g, "");
    const named = granted.some(p => p.toLowerCase() === "net:" + host);
    if (used.length && !named) throw new Error(`a secret goes only to a host of a net:<host> permission, and there is none for ${host}`);
    if (used.length && protocol !== "https:") throw new Error("url: a secret goes only over https");
    if (!named && !granted.includes("http")) throw new Error(`the plugin has no permission for ${host}`);
    for (const key of used) {
      if (key === "login" && !manifest.auth) throw new Error("${secret.login} needs auth in plugin.json");
      if (key !== "login" && !(manifest.settings ?? []).some(s => s.kind === "secret" && s.key === key)) throw new Error(`\${secret.${key}} names no setting of kind secret`);
    }
  }
}

// What counts of an answer: nothing after done. An error in it drops what is shown, inserted or
// sent, and each store.set after one of these.
function counting(answer) {
  const end = answer.findIndex(action => action.do === "done");
  if (end < 0) return answer;
  let held = false;
  return answer.slice(0, end + 1).filter(action => {
    const waits = ["panel", "composer.insert", "notify", "chat.send"].includes(action.do);
    held ||= waits;
    return !answer[end].error || !waits && action.do !== "progress" && !(held && action.do === "store.set");
  });
}

let answer = [];
let person;             // whether a click or a command began the work; undefined: only its answers were given
const once = new Set(); // what the work may do one time, and did
const state = {inputs: {}}; // of a script that speaks to a program
const handlers = [];
const log = (...args) => console.error("log:", ...args);
const world = vm.createContext({
  on(type, run) {
    const entry = run ? {type, run} : {run: type};
    handlers.push(entry);
    return () => void handlers.splice(handlers.indexOf(entry), 1);
  },
  emit(action) {
    if (asProgram) throw new Error("emit: a script that speaks to a program calls program.*, and has no actions");
    const text = JSON.stringify(action);
    if (text === undefined) throw new TypeError("emit value is not JSON-serializable");
    if (answer.push(JSON.parse(text)) > 100) throw new RangeError("more than 100 actions for one event");
  },
  console: {log, debug: log, info: log, warn: log, error: log},
});
if (asProgram) world.program = Object.freeze(programFunctions());
vm.runInContext("delete globalThis.Intl; delete globalThis.WebAssembly", world);

// A script has these; Node.js has them from version 25 on. It runs in the script's world.
function base64(decode, encode) {
  if (Uint8Array.fromBase64) return;
  const letters = {base64: /^[A-Za-z0-9+/]*={0,2}$/, base64url: /^[\w-]*={0,2}$/};
  const add = (object, name, value) => Object.defineProperty(object, name, {value, writable: true, configurable: true});
  add(Uint8Array, "fromBase64", (text, {alphabet = "base64"} = {}) => {
    if (typeof text !== "string") throw new TypeError("fromBase64: expected a string");
    if (!Object.hasOwn(letters, alphabet)) throw new TypeError("fromBase64: alphabet must be base64 or base64url");
    const bare = text.replace(/[\t\n\f\r ]/g, ""), padded = bare.endsWith("=");
    // Four letters are three bytes. = fills up the last four, or is left out; one letter alone is no byte.
    if (!letters[alphabet].test(bare) || bare.replace(/=+$/, "").length % 4 === 1 || padded && bare.length % 4) throw new SyntaxError("fromBase64: not " + alphabet);
    return new Uint8Array(decode(text));
  });
  add(Uint8Array.prototype, "toBase64", function ({alphabet = "base64", omitPadding = false} = {}) {
    const text = alphabet === "base64" ? encode(this) : encode(this).replaceAll("+", "-").replaceAll("/", "_");
    return omitPadding ? text.replaceAll("=", "") : text;
  });
}
vm.runInContext(`(${base64})`, world)(text => Buffer.from(text, "base64"), bytes => Buffer.from(bytes).toString("base64"));
const lost = error => console.error("lost: agenticc does not tell of a promise that nobody waits for, or that fails only in a later event:", error);
process.on("unhandledRejection", lost);

function stop(error) {
  console.error("agenticc would stop here:", error?.stack ?? error);
  if (answer.length) console.error("nothing of this answer is shown or sent:", answer.map(action => action?.do).join(", "));
  process.exit(1);
}

const file = path.join(dir, manifest.code.js);
try {
  vm.runInContext(fs.readFileSync(file, "utf8"), world, {filename: file, timeout: 500});
} catch (error) {
  stop(error);
}

if (asProgram) runProgram();
else for (const one of given) {
  const event = {agenticc: "0.9.7", surface: "window", locale: "en", workspace: "w5f1c2a9b3d8e4f01", chat: "main", ...one, settings: {...settings, ...one.settings}};
  const named = handlers.filter(h => h.type === event.event);
  const always = handlers.filter(h => !h.type);
  if (!["http.done", "login.done", "store.value"].includes(event.event)) { // an answer goes on with the work
    person = ["click", "command"].includes(event.event);
    once.clear();
  }
  answer = [];
  let over = false;
  try {
    const promises = named.concat(always).map(h => Promise.resolve(h.run(event)));
    for (const promise of promises) promise.catch(error => over && lost(error));
    await Promise.race([Promise.all(promises), new Promise(setImmediate)]); // the script's own promises have finished by then
  } catch (error) {
    stop(error);
  }
  over = true;
  for (const action of answer) {
    try {
      check(action);
    } catch (error) {
      stop(`${action?.do}: ${error.message}`);
    }
  }
  const kept = counting(answer), dropped = answer.filter(action => !kept.includes(action));
  if (dropped.length) console.error("dropped, by an error in done or because it stands after done:", dropped.map(action => action.do).join(", "));
  for (const action of kept) console.log(JSON.stringify(action));
}

// --- A script that speaks to a program. -----------------------------------------------

// programFunctions are program.*, each printed with what it was given.
function programFunctions() {
  const text = value => {
    if (typeof value !== "string") throw new Error("a text is missing");
    return value;
  };
  const say = (name, value) => console.log(JSON.stringify({[name]: value}));
  const counts = {input: "integer", output: "integer", read: "integer", write: "integer", write_long: "integer"};
  const kinds = {
    ready: {models: [{id: "string", name: "string", about: "string", efforts: ["string"], thinking_off: "boolean"}], plan: "string"},
    reply: {text: "string", thinking: "string", calls: [{id: "string", tool: "string", args: "string"}], usage: {...counts, reasoning: "integer"},
      partial: "boolean", keep: "string", cause: "string"},
    end: {unmetered: "string", priced: {...counts, usd: "number"}},
    fail: {kind: "string", message: "string", shown: "string", status: "integer", resets_at: "integer", retry: "boolean", never_sent: "boolean",
      reason: "string", tokens: "integer", tool: "string", arguments: "string", unmetered: "string"},
    limit: {status: "string", resetsAt: "integer", rateLimitType: "string", utilization: "number"},
  };
  kinds.skipped = kinds.reply;
  kinds.title_used = kinds.end.priced;
  kinds.used = {input: "integer", output: "integer", read: "integer", write: "integer", reasoning: "integer", requests: "integer"};
  const fits = (value, kind, at) => {
    if (value === null) return; // agenticc takes it as not there
    const list = Array.isArray(kind), object = !list && typeof kind === "object";
    const right = list ? Array.isArray(value) : object ? typeof value === "object" && !Array.isArray(value)
      : kind === "integer" ? Number.isInteger(value) : typeof value === kind;
    if (!right) throw new Error(`${at}: must be of the kind ${list ? "list" : object ? "object" : kind}`);
    if (list) value.forEach((one, i) => fits(one, kind[0], `${at}[${i}]`));
    if (object) for (const [field, one] of Object.entries(value)) {
      if (Object.hasOwn(kind, field)) fits(one, kind[field], `${at}: ${field}`);
      else console.error(`${at}: agenticc knows no field ${field}`);
    }
  };
  const told = (name, value) => { // what the script tells as JSON text
    const object = JSON.parse(text(value));
    fits(object, kinds[name], name);
    for (const call of object.calls ?? []) if (typeof call.args !== "string") throw new Error(`${name}: calls: args must be a text, the JSON as the model wrote it`);
    say(name, object);
  };
  const at = (value, steps) => steps.reduce((v, step) => v !== null && typeof v === "object" && Object.hasOwn(v, step) ? v[step] : undefined, value);
  let file = null;
  const spec = spoken();
  // What the script of a program with host_tools calls besides, or otherwise (docs/connections.md).
  const closed = {
    own(id) {
      if (!/^[A-Za-z0-9-]{8,64}$/.test(text(id))) throw new Error(`own: a conversation is named by 8 to 64 letters, digits and -, not ${JSON.stringify(id)}`);
      if (state.session && state.session !== id) throw new Error(`own: the program goes on with ${id} and not with ${state.session}, so agenticc ends it unused`);
      state.session = id;
      state.own = true;
      say("own", id);
    },
    reply(r) {
      if (spec.per_message && !state.own) throw new Error("reply: program.own has to name the conversation before the answer is over");
      told("reply", r);
      state.over = true;
    },
    taken() { say("taken", true); },
    used(u) { told("used", u); },
    tool(id, name, over) { say("tool", {id, name: text(name), over: over === true}); },
    added: () => (state.journal ? state.journal.shift() ?? null : false),
    errors: () => state.errors ?? "",
    pause() {},
  };
  return {
    send(line) {
      if (spec.per_message && state.step !== "turn") throw new Error("send: the program is given only its message, in turn");
      state.sent = true;
      if (spec.per_message && !Object.keys(spec.says ?? {}).length) return say("send", text(line));
      const value = JSON.parse(text(line));
      for (const [member, allowed] of Object.entries(spec.says)) {
        const steps = member.split(".");
        let found = value;
        for (const [i, step] of steps.entries()) {
          if (found === undefined) break;
          if (found === null || typeof found !== "object" || Array.isArray(found)) throw new Error(`send: ${steps.slice(0, i).join(".") || "a line"} has to be an object, for says in plugin.json has ${member}`);
          found = at(found, [step]);
        }
        if (found === undefined && member.includes(".")) continue;
        if (!allowed.includes(found)) throw new Error(`send: the plugin may not write ${member} ${JSON.stringify(found) ?? "(nothing)"} to the program; says in plugin.json has: ${allowed.join(", ")}`);
      }
      say("send", value);
    },
    ready(answer) { told("ready", answer); state.ready = true; },
    text(t) { say("text", text(t)); },
    thinking(t, whole) { say(whole === true ? "thinking, whole" : "thinking", text(t)); },
    input(key, tool, piece) { state.inputs[key] = (state.inputs[key] ?? "") + text(piece); say("input", {key, tool, piece}); },
    input_text: key => state.inputs[key] ?? "",
    reply(r, more) { told("reply", r); if (more === true) say("more", "agenticc waits for program.end"); },
    skipped(r) { told("skipped", r); },
    end(x) { told("end", x); },
    fail(f) { told("fail", f); state.failed = true; },
    limit(l) { told("limit", l); },
    window(model, window, max_output) { say("window", {model, window, max_output}); },
    within(ms) { say("within", ms); },
    own(id) { say("own", text(id)); state.own = true; },
    file() { file = state.own && state.file ? state.file.values() : null; return file !== null; },
    next: () => file?.next().value ?? null,
    // The text as it was written, but for what JSON.parse makes of a number or of spaces.
    raw(where, whole = state.line) { return JSON.stringify(at(JSON.parse(whole), text(where).split("."))) ?? null; },
    object(t) { try { const v = JSON.parse(t); return v !== null && typeof v === "object" && !Array.isArray(v); } catch { return false; } },
    uuid: () => crypto.randomUUID(),
    mark() { say("mark", true); },
    dropped(n) { say("dropped", n); },
    broken() { say("broken", true); },
    steers() { say("steers", true); },
    titles() { say("titles", true); },
    title(name) { say("title", text(name)); },
    title_used(u) { told("title_used", u); },
    trace(note) { console.error("trace:", text(note)); },
    ...(spec.host_tools ? closed : {}),
  };
}

// spoken is the program that is played. What one with when does not say itself it takes from the
// connection of its name: an empty value is said, and null leaves out a whole object.
function spoken() {
  const named = given.map(one => one.program).find(id => id !== undefined);
  const own = manifest.programs.find(p => p.id === named) ?? manifest.programs[0];
  const from = own.when && manifest.connections?.find(c => c.id === own.id && c.host_tools);
  if (!from) return own;
  const {title, command, find, install, platforms, pass_env, home, sign_in, files, host_tools: {result_bytes, conversation_key, ...host_tools}, check, history} = from;
  const env = Object.entries(from.env ?? {}).map(([name, value]) => ({name, value}));
  const spec = {title, command, find, install, platforms, pass_env, env, home, sign_in, files, result_bytes, host_tools, check, history, ...own};
  for (const [field, rest] of Object.entries({home, sign_in, host_tools, check, history})) {
    if (own[field] && rest) spec[field] = {...rest, ...own[field]};
  }
  return spec;
}

function runProgram() {
  const spec = spoken(), closed = !!spec.host_tools;
  const names = closed ? ["begin", "turn", "line", "late"] : ["begin", "restore", "turn", "line", "late", "cut", "stop", "rest", "resume_at", "unreadable"];
  const begin = closed ? {model: "", session: "", now: Date.now(), tools: [], side: false}
    : {model: "", version: "1.0.0", session: crypto.randomUUID(), work: "/work", now: Date.now(), tools: [], marked: false, messages: 0, side: false};
  const call = (name, ...args) => {
    const run = handlers.find(h => h.type === name)?.run;
    if (!run && ["turn", "line", closed ? "turn" : "cut"].includes(name)) throw new Error(`the script has no on("${name}", …), which agenticc needs`);
    const result = run?.(...args);
    if (typeof result?.then === "function") throw new Error("the function is async, and agenticc waits for none");
    return result;
  };
  // The command line that the values make (docs/connections.md), and the lines sent first.
  const start = () => {
    const both = {model: begin.model, effort: begin.effort, tools: begin.tools.map(t => t.name).join(), session: begin.session};
    const values = closed ? {...both, name: "<name>", log: "<log>", files: "<files>", chat: "<chat>", relay: "<relay>", relay_arg: "<relay_arg>", message: "<chat>/message.txt", system: "<system>"}
      : {...both, system_file: "<system_file>", resume: state.restored ? "1" : "", list: begin.list ? "1" : ""};
    const holds = when => !when || (when[0] === "!" ? !values[when.slice(1)] : !!values[when]);
    const fill = value => value.replace(/\$\{([a-z_]+)(?::json)?\}/g, (_, name) => values[name] ?? "");
    const shown = arg => /^[\w.,:=/<>*-]+$/.test(arg) ? arg : JSON.stringify(arg);
    console.error("agenticc would start:", spec.command, ...(spec.args ?? []).filter(a => holds(a.when)).flatMap(a => a.args.map(fill)).map(shown));
    for (const line of spec.opening ?? []) console.log(JSON.stringify({opening: line}));
  };
  let begun = false, started = false;
  for (const one of given) {
    for (const [name, value] of Object.entries(one)) {
      try {
        if (name === "program") {
          if (!manifest.programs.some(p => p.id === value)) throw new Error(`plugin.json has no program with the id ${JSON.stringify(value)}; it has: ${manifest.programs.map(p => p.id).join(", ")}`);
          continue;
        }
        if (name === "file") { state.file = value.map(line => JSON.stringify(line)); continue; } // the program's session file
        if (closed && name === "journal") { state.journal = (state.journal ?? []).concat(value.map(line => JSON.stringify(line))); continue; } // new lines of home.journal
        if (closed && name === "errors") { state.errors = value; continue; } // what it wrote to stderr
        if (!names.includes(name)) throw new Error(`agenticc calls no such function; it is one of ${names.join(", ")}. ${closed ? '"journal" gives new lines of home.journal, "errors" what the program wrote to stderr' : '"file" gives the lines of the session file'}, "program" the id of one of programs`);
        if (state.failed && !["cut", "rest", "unreadable"].includes(name)) throw new Error("program.fail has ended the round, and agenticc ends the process then: only cut, rest and unreadable follow");
        if (spec.per_message && name === "turn" && state.sent) throw new Error("each message has a process and a script of its own: run again, with the conversation in begin: {\"begin\": {\"session\": \"…\"}}");
        if (spec.per_message && ["line", "late"].includes(name) && !state.sent) throw new Error("the program starts with its message: give turn first");
        if (spec.per_message && name === "line" && state.over) throw new Error("nothing after program.reply is read");
        if (name === "begin") {
          Object.assign(begin, value);
          state.session = begin.session;
        }
        if (!begun) call("begin", JSON.stringify(begin));
        begun = true;
        if (name === "begin") continue;
        if (name !== "restore" && !started && !spec.per_message) { start(); started = true; }
        if (name === "turn" && closed && !spec.per_message && !state.own) throw new Error("agenticc waits 30 seconds for program.own, which names the conversation: give the line at which the script calls that first");
        if (name === "turn" && !spec.per_message && !state.ready) throw new Error("agenticc waits for program.ready before it: give the line at which the script calls that first");
        if (name === "turn") state.inputs = {}; // each round begins with none
        state.line = name === "line" ? JSON.stringify(value) : undefined;
        state.step = name;
        const result = call(name, ...["restore", "turn", "line"].includes(name) ? [JSON.stringify(value)] : name === "unreadable" ? [value] : []);
        if (name === "turn" && spec.per_message) {
          if (!state.sent) throw new Error("the script sent the program no message");
          start(); // now that its message is there
        }
        if (name === "restore") {
          state.restored = true;
          for (const line of (result ?? "").split("\n").filter(Boolean)) console.log(JSON.stringify({transcript: JSON.parse(line)}));
        } else if (name === "cut") console.log(JSON.stringify({cut: JSON.parse(result)}));
        else if (["rest", "resume_at", "unreadable"].includes(name)) console.log(JSON.stringify({[name]: result ?? null}));
      } catch (error) {
        stop(`${name}: ${error.message}`);
      }
    }
  }
}
