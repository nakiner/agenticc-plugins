# JavaScript runtime for scripts

A script declared in `"code": {"js": "main.js"}` runs inside an isolated, pure-Go QuickJS virtual machine. No npm, no build step and no external runtime are needed.

This page is about a script that answers events. One that [speaks to a program](connections.md#a-program-that-the-script-speaks-to) has the same language, `on` and `console`, but `program` in place of `emit`, and other limits.

## Language level

The runtime has the JavaScript language as of 2025 with all its own built-ins, such as `Promise`, `BigInt`, `Map`, `Proxy`, `RegExp`, typed arrays, `Object.groupBy`, `Uint8Array.fromBase64` and `encodeURIComponent`.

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
- `fn` may be `async`. See [Microtasks](#microtasks-promise--async).

### `emit(action)`

Sends one action object to agenticc:

```js
emit({do: "http", url: "https://api.example.org/items", with: {step: "list"}});
```

- What each action has: [events-and-actions.md](events-and-actions.md#every-action). A field with the value `undefined` is left out.
- `action` is serialized with `JSON.stringify`. Non-JSON-serializable values (such as `undefined` or functions) throw `TypeError`.
- Actions are collected while the event runs and executed by agenticc after the handler (and its microtasks) finish.

### `console`

Writes a line to agenticc's log:

- `console` is frozen and has `log`, `debug`, `info`, `warn` and `error`. All five do the same.
- Objects are formatted as JSON when possible; other values use `String(v)`.

## Globals that do NOT exist

Beside the language, `on`, `emit` and `console` there is nothing: nothing of a browser, Node.js or the QuickJS command line. Using such a name stops the script, and the error says so: `main.js:3: ReferenceError: 'URL' is not defined; a script has the JavaScript language, on, emit and console, …`:

- **No timers:** no `setTimeout`, `setInterval`, `clearTimeout`, `clearInterval`, `queueMicrotask`
- **No network APIs:** no `fetch`, `XMLHttpRequest`, `WebSocket` (use `emit({do: "http", ...})`)
- **No web/Node helpers:** no `URL`, `URLSearchParams`, `TextEncoder`, `TextDecoder`, `atob`, `btoa`, `Buffer`, `crypto`, `Intl`, `structuredClone`
- **No filesystem or OS:** no `fs`, `os`, `std`, `process`, `window`, `document`
- **No module system:** no `require`, `module`, `exports`, `import`, `export`

Build query strings with `encodeURIComponent` (see [plugins/weather/main.js](../plugins/weather/main.js)). For base64 the language itself has `Uint8Array.fromBase64(text)` and `bytes.toBase64()`; the first one reads the `body_base64` of an `http.done`.

## Microtasks (`Promise` / `async`)

Microtasks queued during script load or during an event handler (for example `Promise.resolve().then(...)`) are drained before the event finishes, sharing the same 0.5 s timeout.

**An error in an `async` handler ends the work** like one that is thrown: agenticc looks at the promise the handler returns. So return or `await` every promise. The error of one that nobody waits for is lost, and so is that of one that is rejected only in a later event.

```js
on("open", async e => {
  const title = await Promise.resolve("Notes");
  emit({do: "panel", id: "main", title});
});
```

You cannot `await` an `http` or `store.get` response: those arrive as separate `http.done` and `store.value` events.

## Trying a script without agenticc

`tools/try.mjs` gives the script the events you name, with the defaults of its settings, and prints every action. The answer to `http` or `store.get` is one more event:

```sh
node tools/try.mjs plugins/weather '{"event": "open", "panel": "today"}' \
  '{"event": "http.done", "error": "no network", "with": {"step": "place", "city": "Berlin", "action": "show"}}'
```

It stops with an error where agenticc would: at an unknown action, a field that an action or an element does not have, a missing permission, a secret where none may stand, a `chat.send` or `login` that no click or command began, an error in a handler, the 101st action. Of the answer with the error it prints no action, and beside `done` with an `error` only [what stays](lifecycle-and-errors.md#errors). It sees a number where a text belongs, but checks no other values and no sizes, and its limits of time and memory are not those of agenticc.

## Limits

| Limit | Value | What happens if exceeded |
| --- | --- | --- |
| Script file size | 1 MiB | Refused on load/install |
| VM memory | 64 MiB | Work fails, VM is closed, next event starts a fresh VM |
| Time per load or per event | 0.5 s (including microtasks) | Work fails, VM is closed, next event starts a fresh VM |
| Call stack depth | 512 slots | Throws `RangeError` |
| Actions per event | 100 | The next `emit` throws `RangeError` |
| Emitted JSON per event | 4 MiB total | Work fails |
| Lines of `console` per event | 256 calls, 4,096 bytes each | Truncated / extra calls ignored |

A few native calls that could not be stopped throw `RangeError` too: an array operation on more than 1,000,000 entries, a search in a text (`indexOf`, `replace`, `split` and the like) where the lengths of text and pattern multiplied pass 50,000,000, `JSON.stringify` deeper than 256 levels, and `normalize` or `localeCompare` on a text with more than 1,000 combining marks in a row. A `BigInt` may have any size, but work with a very large one runs into the 0.5 s.

## Unloading and state

- The script is loaded lazily on its first event and receives `start` first.
- It stays loaded while in use and is unloaded after **1 minute** with no event, or earlier when the scripts that wait hold more than 32 MB together. Before unloading, it receives `stop` (with a 1 s budget; only `store.set` actions count in `start` and `stop`).
- **A script may be stopped between any two events** (idle timeout, file edit, uncaught error, disable or restart). Never rely on top-level variables to survive across events:
  - Keep durable data in `store.set` / `store.get` (with the `kv` permission).
  - Keep per-request continuation state in `with` on `http`, `login` and `store.get`.
