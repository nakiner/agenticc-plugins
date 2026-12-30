// Runs a plugin's script without agenticc and prints the actions it emits:
//
//	node tools/try.mjs plugins/<name> '{"event": "open", "panel": "main"}'
//
// Several events may follow each other. Nothing carries the actions out: an answer
// such as http.done or store.value is one more event you pass. An action that agenticc
// would refuse for its fields or for a missing permission ends the run with the reason.
import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";

const [dir, ...lines] = process.argv.slice(2);
if (!lines.length) {
  console.error(`usage: node tools/try.mjs plugins/<name> '{"event": "open", "panel": "main"}'`);
  process.exit(2);
}
const manifest = JSON.parse(fs.readFileSync(path.join(dir, "plugin.json"), "utf8"));
if (!manifest.code?.js) {
  console.error("plugin.json names no script in code.js; a Go module is tried with: echo '<request>' | go run ./src/<module>");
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
  "http": "method url headers body body_base64 with", "login": "with", "store.get": "keys prefix with", "store.set": "values",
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

function only(object, own, name, at = "") {
  for (const field of Object.keys(object)) {
    if (!own.split(" ").includes(field)) throw new Error(`${at}${field}: there is no such field in "${name}", which has: ${own.replaceAll(" ", ", ")}`);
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
  if (name === "text") throw new Error("is for a module with speech");
  if (!Object.hasOwn(actions, name)) throw new Error("there is no such action");
  only(rest, actions[name], name);
  const granted = manifest.permissions ?? [];
  if (needs[name] && !granted.includes(needs[name])) throw new Error(`needs "${needs[name]}" in permissions`);
  if (name === "login" && !manifest.auth) throw new Error('needs "auth" in plugin.json');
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
  if (name === "http") {
    if (rest.body && rest.body_base64) throw new Error("body_base64: is in place of body; give one of them");
    const host = new URL(rest.url).hostname.replace(/^\[|\]$/g, "");
    if (!granted.includes("http") && !granted.some(p => p.toLowerCase() === "net:" + host)) throw new Error(`the plugin has no permission for ${host}`);
  }
}

let answer = [];
const handlers = [];
const log = (...args) => console.error("log:", ...args);
const world = vm.createContext({
  on(type, run) {
    const entry = run ? {type, run} : {run: type};
    handlers.push(entry);
    return () => void handlers.splice(handlers.indexOf(entry), 1);
  },
  emit(action) {
    const text = JSON.stringify(action);
    if (text === undefined) throw new TypeError("emit value is not JSON-serializable");
    if (answer.push(JSON.parse(text)) > 100) throw new RangeError("more than 100 actions for one event");
    console.log(text);
  },
  console: {log, debug: log, info: log, warn: log, error: log},
});
vm.runInContext("delete globalThis.Intl; delete globalThis.WebAssembly", world);
process.on("unhandledRejection", error => console.error("lost: a promise nobody waits for failed, and agenticc does not tell of it:", error));

function stop(error) {
  console.error("agenticc would stop here:", error?.stack ?? error);
  process.exit(1);
}

const file = path.join(dir, manifest.code.js);
try {
  vm.runInContext(fs.readFileSync(file, "utf8"), world, {filename: file, timeout: 500});
} catch (error) {
  stop(error);
}

for (const line of lines) {
  const given = JSON.parse(line);
  const event = {agenticc: "0.9.7", surface: "window", locale: "en", workspace: "w5f1c2a9b3d8e4f01", chat: "main", ...given, settings: {...settings, ...given.settings}};
  const named = handlers.filter(h => h.type === event.event);
  const always = handlers.filter(h => !h.type);
  answer = [];
  try {
    const promises = named.concat(always).map(h => h.run(event));
    await Promise.race([Promise.all(promises), new Promise(setImmediate)]); // the script's own promises have finished by then
  } catch (error) {
    stop(error);
  }
  for (const action of answer) {
    try {
      check(action);
    } catch (error) {
      stop(`${action?.do}: ${error.message}`);
    }
  }
}
