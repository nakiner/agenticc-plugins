// muse exec --json, a Muse for each message, which the setting "How Muse runs" chooses; muse acp
// needs no script. agenticc starts Muse, serves its tools and answers their calls. This script
// knows the lines Muse prints.
"use strict";

let named = false;   // Muse said which session it has
let said = false;    // there is text of the answer
let allowance = {};  // how much of the plan is used, as Muse last told it
const tools = {};    // the tools that run, by task

on("turn", text => program.send(JSON.parse(text).prompt.map(m => m.text).join("\n\n")));

on("line", text => {
  const {stream, payload_type: type, payload: p} = JSON.parse(text);
  if (!type || !p) return;
  if (!named && stream?.kind === "session") {
    named = true;
    program.own(stream.id);
  }
  if (type === "run.lifecycle.started") program.taken(); // the message is in the session
  if (type === "run.output.delta" && p.text) {
    said = true;
    program.text(p.text);
  }
  if (type.startsWith("task.lifecycle.")) task(p.task_id, p.event || {});
  if (type === "run.usage") usage(p);
  if (type.startsWith("run.terminal.")) terminal(type, p);
});

function task(id, event) {
  if (event.kind === "proposed" && event.task_kind?.startsWith("tool.")) program.tool(id, tools[id] = event.task_kind.slice(5), false);
  if (tools[id] && ["completed", "failed", "cancelled"].includes(event.kind)) {
    program.tool(id, tools[id], true);
    delete tools[id];
  }
}

// usage is the sum of all that the message asked of the model. What was read from the cache is in
// input_tokens, and the thinking in output_tokens.
function usage(p) {
  allowance = p.allowance || {};
  for (const m of p.models || [])
    program.used(JSON.stringify({input: m.input_tokens - (m.cached_tokens || 0), output: m.output_tokens, reasoning: m.reasoning_tokens, read: m.cached_tokens || 0, requests: m.calls}));
}

function terminal(type, p) {
  if (type === "run.terminal.completed") {
    if (!said && p.text) program.text(p.text);
    return program.reply("{}");
  }
  const reason = typeof p.reason === "string" ? p.reason : p.reason ? JSON.stringify(p.reason) : "";
  const message = `Muse ended the turn with ${p.terminal || type.slice(13)}: ${reason || p.text || "it gave no reason"}`;
  const full = [allowance.window, allowance.weekly].filter(one => one?.used_percent >= 100);
  if (!full.length) return program.fail(JSON.stringify({kind: "ended", message}));
  program.fail(JSON.stringify({kind: "limit", message, resets_at: Math.ceil(Math.max(...full.map(one => one.resets_at_ms || 0)) / 1000)}));
}
