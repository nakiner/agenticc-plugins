/// <reference path="../../sdk/agenticc.d.ts" />
// Starter script plugin. Nothing is kept in memory between events;
// store values in the KV store and pass context across async calls with `with`.
//
// Change:
// - BASE_URL and the matching `net:<host>` permission in plugin.json.
// - The panel layout in draw().

const BASE_URL = "https://api.example.com";

on("open", e => loadSaved(e));
on("click", e => {
  if (e.id === "refresh") fetchStatus(e.settings.endpoint);
});
on("command", e => {
  if (e.action === "refresh") fetchStatus(e.settings.endpoint);
});

/** @param {BaseEvent} e */
function keyOf(e) {
  return e.workspace + "/last";
}

/** @param {BaseEvent} e */
function loadSaved(e) {
  emit({do: "store.get", keys: [keyOf(e)], with: {step: "open"}});
}

/** @param {string} path */
function fetchStatus(path) {
  emit({do: "panel", id: "main", title: "Example", elements: [{kind: "progress", label: "Loading"}]});
  emit({do: "http", url: BASE_URL + path, with: {step: "fetch"}});
}

on("store.value", e => {
  const last = e.values[keyOf(e)];
  draw(last ? "Last response: " + last : "No response saved yet.");
});

on("http.done", e => {
  if (e.error || e.status !== 200 || e.body === undefined) { // no body: the answer is bytes, in e.body_base64
    // agenticc shows the error, at the panel if it was asked for there. A panel drawn beside it would be dropped.
    emit({do: "done", error: "Request failed: " + (e.error || (e.status !== 200 ? "status " + e.status : "the answer is not a text"))});
    return;
  }
  const summary = e.body.slice(0, 200);
  emit({do: "store.set", values: {[keyOf(e)]: summary}});
  draw("Last response: " + summary);
});

/** @param {string} text */
function draw(text) {
  emit({
    do: "panel",
    id: "main",
    title: "Example",
    elements: [
      {kind: "text", text},
      {kind: "button", id: "refresh", label: "Refresh", icon: "refresh", style: "main"}
    ]
  });
}
