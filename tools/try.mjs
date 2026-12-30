// Runs a plugin's script without agenticc and prints the actions it emits:
//
//	node tools/try.mjs plugins/<name> '{"event": "open", "panel": "main"}'
//
// Several events may follow each other. Nothing carries the actions out: an answer
// such as http.done or store.value is one more event you pass.
import fs from "node:fs";
import path from "node:path";
import vm from "node:vm";

const [dir, ...lines] = process.argv.slice(2);
if (!lines.length) {
  console.error(`usage: node tools/try.mjs plugins/<name> '{"event": "open", "panel": "main"}'`);
  process.exit(2);
}
const manifest = JSON.parse(fs.readFileSync(path.join(dir, "plugin.json"), "utf8"));
const empty = {
  bool: () => false,
  choice: s => s.options[0],
  integer: s => Math.min(Math.max(0, s.min ?? 0), s.max ?? Infinity),
  number: () => 0,
  text: () => "",
  list: () => [],
};
const settings = {};
for (const s of manifest.settings ?? []) {
  if (s.kind !== "secret") settings[s.key] = s.default ?? empty[s.kind](s);
}

const handlers = [];
const world = vm.createContext({
  on(type, run) {
    const entry = run ? {type, run} : {run: type};
    handlers.push(entry);
    return () => void handlers.splice(handlers.indexOf(entry), 1);
  },
  emit: action => console.log(JSON.stringify(action)),
  console: {log: (...args) => console.error("log:", ...args)},
});
vm.runInContext("delete globalThis.Intl; delete globalThis.WebAssembly", world);
const file = path.join(dir, manifest.code.js);
vm.runInContext(fs.readFileSync(file, "utf8"), world, {filename: file, timeout: 500});

for (const line of lines) {
  const given = JSON.parse(line);
  const event = {surface: "window", locale: "en", workspace: "w5f1c2a9b3d8e4f01", ...given, settings: {...settings, ...given.settings}};
  const named = handlers.filter(h => h.type === event.event);
  const always = handlers.filter(h => !h.type);
  for (const h of named.concat(always)) h.run(event);
  await new Promise(setImmediate); // let the script's own promises finish
}
