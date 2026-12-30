# JavaScript runtime for scripts

A script declared in `"code": {"js": "main.js"}` runs inside an isolated, pure-Go QuickJS virtual machine. No npm, no build step and no external runtime are needed.

## Language level

The runtime supports modern ECMAScript (ES2023+):

- Arrow functions, `const`/`let`, classes, destructuring, spread/rest, template literals, optional chaining (`?.`), nullish coalescing (`??`)
- `Promise`, `async`/`await`, `BigInt`, `Map`, `Set`, `WeakMap`, `WeakSet`, `WeakRef`, `Proxy`, `Reflect`, `Symbol`, `Iterator`
- Recent built-in methods such as `Array.prototype.at`, `findLast`, `toSorted`, `Object.hasOwn`, `Object.groupBy`, `Promise.withResolvers`, `RegExp` `d` flag, typed arrays (including `Float16Array`)

The file is evaluated as a **classic global script**, not an ES module:

- `import` and `export` are not supported (module loading is disabled).
- Put all script code in the single file named by `code.js` (up to **1 MiB**).

## Host globals

Exactly three globals are provided by agenticc (all non-writable and non-configurable):

### `on(eventName, handler)` and `on(handler)`

Registers a listener for events:

```js
const off = on("command", e => {
  emit({do: "done", text: "Hello " + (e.args.name || "world")});
});

// Catch-all listener (runs after event-specific listeners):
on(e => {
  console.log("saw", e.event);
});
```

- `on(type, fn)` runs `fn(event)` when `event.event === type`.
- `on(fn)` runs `fn(event)` for every event.
- Both return an unsubscribe function `() => void`.
- Calling `on` with wrong argument types throws `TypeError`.

### `emit(action)`

Sends one action object to agenticc:

```js
emit({do: "http", url: "https://api.example.org/items", with: {step: "list"}});
```

- `action` is serialized with `JSON.stringify`. Non-JSON-serializable values (such as `undefined` or functions) throw `TypeError`.
- Actions are collected while the event runs and executed by agenticc after the handler (and its microtasks) finish.

### `console.log(...args)`

Writes a line to agenticc's log:

- `console` is frozen and has **only `console.log`** (there is no `console.warn`, `console.error`, `console.info` or `console.debug`).
- Objects are formatted as JSON when possible; other values use `String(v)`.
- Each log line is truncated at **4,096 bytes**.
- At most **256** `console.log` calls are recorded per event; further calls in that event are ignored.

## Standard globals present

Only standard ECMAScript built-ins exist alongside `on`, `emit` and `console`:

`Object`, `Array`, `String`, `Number`, `Boolean`, `Symbol`, `BigInt`, `Math`, `Date`, `RegExp`, `JSON`, `Map`, `Set`, `WeakMap`, `WeakSet`, `WeakRef`, `FinalizationRegistry`, `Promise`, `Proxy`, `Reflect`, `Iterator`, `ArrayBuffer`, `SharedArrayBuffer`, `DataView`, `Atomics`, typed arrays (`Int8Array`, `Uint8Array`, `Uint8ClampedArray`, `Int16Array`, `Uint16Array`, `Int32Array`, `Uint32Array`, `Float16Array`, `Float32Array`, `Float64Array`, `BigInt64Array`, `BigUint64Array`), `Error` types (`Error`, `AggregateError`, `EvalError`, `InternalError`, `RangeError`, `ReferenceError`, `SyntaxError`, `TypeError`, `URIError`), `encodeURI`, `encodeURIComponent`, `decodeURI`, `decodeURIComponent`, `escape`, `unescape`, `parseInt`, `parseFloat`, `isNaN`, `isFinite`, `eval`, `Function`, `globalThis`.

## Globals that do NOT exist

Do not use browser, Node.js or QuickJS CLI globals — they are `undefined`:

- **No timers:** no `setTimeout`, `setInterval`, `clearTimeout`, `clearInterval`, `queueMicrotask`
- **No network APIs:** no `fetch`, `XMLHttpRequest`, `WebSocket` (use `emit({do: "http", ...})`)
- **No web/Node helpers:** no `URL`, `URLSearchParams`, `TextEncoder`, `TextDecoder`, `atob`, `btoa`, `Buffer`, `crypto`, `Intl`, `structuredClone`
- **No filesystem or OS:** no `fs`, `os`, `std`, `process`, `window`, `document`
- **No module system:** no `require`, `module`, `exports`, `import`, `export`

Build query strings with `encodeURIComponent` (see [plugins/weather/main.js](../plugins/weather/main.js)).

## Microtasks (`Promise` / `async`)

Microtasks queued during script load or during an event handler (for example `Promise.resolve().then(...)`) are drained before the event finishes, sharing the same 0.5 s timeout. You cannot `await` an `http` or `store.get` response: those arrive as separate `http.done` and `store.value` events.

## Trying a script without agenticc

`tools/try.mjs` gives the script the events you name, with the defaults of its settings, and prints every action. The answer to `http` or `store.get` is one more event:

```sh
node tools/try.mjs plugins/weather '{"event": "open", "panel": "today"}' \
  '{"event": "http.done", "error": "no network", "with": {"step": "place", "city": "Berlin", "action": "show"}}'
```

It checks neither permissions nor the fields of an action.

## Limits

| Limit | Value | What happens if exceeded |
| --- | --- | --- |
| Script file size | 1 MiB | Refused on load/install |
| VM memory | 64 MiB | Work fails, VM is closed, next event starts a fresh VM |
| Time per load or per event | 0.5 s (including microtasks) | Work fails, VM is closed, next event starts a fresh VM |
| Call stack depth | 512 slots | Throws `RangeError` |
| Actions per event | 100 | Work fails |
| Emitted JSON per event | 4 MiB total | Work fails |
| `console.log` per event | 256 calls, 4,096 bytes each | Truncated / extra calls ignored |

To stop uninterruptible native loops, the runtime also throws `RangeError` if:

- An `Array` or `TypedArray` operation sees `.length > 1,000,000`
- `JSON.stringify` nesting depth exceeds `256`
- A `String` search (`indexOf`, `lastIndexOf`, `includes`, `replace`, `replaceAll`, `split`) has `string.length * pattern.length > 50,000,000`
- `normalize` or `localeCompare` is given a string longer than `8,192` characters
- A `BigInt` exceeds `±2^65536` or is parsed from a string longer than `65,536` characters

## Unloading and state

- The script is loaded lazily on its first event and receives `start` first.
- It stays loaded while in use and is unloaded after **1 minute** with no event. Before unloading, it receives `stop` (with a 1 s budget; only `store.set` actions count in `start` and `stop`).
- **A script may be stopped between any two events** (idle timeout, file edit, uncaught error, disable or restart). Never rely on top-level variables to survive across events:
  - Keep durable data in `store.set` / `store.get` (with the `kv` permission).
  - Keep per-request continuation state in `with` on `http`, `login` and `store.get`.
