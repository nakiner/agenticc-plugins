// The print mode of the Antigravity CLI (agy --print= with stream-json both ways), which the
// setting "How agy runs" chooses; agy acp needs no script. agenticc starts agy, keeps the
// processes and the conversation, serves its tools and answers their calls. This script knows
// agy's events, what agy writes into its own record of a conversation, and how it says that a
// quota is used up. The shapes are measured: docs/research/agy-print-transport.md.
"use strict";

// agy's slash commands. A word that is one of them is told apart by a mark nobody sees.
const COMMANDS = ["goal", "compact", "schedule", "browser", "plan", "grill-me", "teamwork", "learn", "boost", "agy-customizations", "antigravity-guide", "run-workflow", "swarm"];
const plain = text => text.replace(/(^|\s)\/([A-Za-z][A-Za-z0-9_-]*)/g, (all, before, name) => COMMANDS.includes(name.toLowerCase()) ? `${before}/\u2060${name}` : all);

let asked = false;  // a message is not answered yet
let taken = false;  // agy began its turn: what came before that is the conversation's past
let steps = [];     // the model's steps in the record that nothing asked for
let ours = false;   // what comes next in the record is of this turn

on("turn", text => {
  const content = JSON.parse(text).prompt.map(m => ({type: "text", text: plain(m.text)}));
  while (program.added()); // what is there is of an earlier turn, and so is what is late for it
  steps = [];
  ours = taken = false;
  program.send(JSON.stringify({event: "user", message: {content, role: "user"}}));
  asked = true;
});

on("line", text => {
  const e = JSON.parse(text);
  if (e.event === "init") {
    program.own(e.conversation_id || "");
    return program.ready("{}");
  }
  if (!asked) return;
  if (e.event === "step_update") step(e.step_update || {});
  if (e.event === "result") result(e.result || {});
});

function step(s) {
  if (s.step_type === "user_input") {
    taken = true;
    program.taken();
  }
  if (!taken) return;
  if (s.step_type === "agent_response") {
    // agy ends what its model said with a line break of its own.
    const said = s.state === "DONE" ? (s.text_delta || "").replace(/\n$/, "") : s.text_delta;
    if (said) program.text(said);
  }
  if (s.step_type === "tool") program.tool("step-" + s.step_index, s.tool_name || s.tool_info?.name || "", s.state !== "ACTIVE");
  const u = s.state !== "ACTIVE" && s.usage;
  if (u) program.used(JSON.stringify({input: u.input_tokens, output: u.output_tokens, reasoning: u.thinking_tokens, read: u.cache_read_tokens}));
  if (s.step_type === "agent_response" && s.state === "DONE") {
    const thought = thinking(s.step_index || 0, u?.thinking_tokens > 0);
    if (thought) program.thinking(thought, true);
  }
}

// thinking is the model's thinking in the step index, which just ended. No event has it; agy
// writes it into its record at about the same moment. It is waited for, 40 ms at most, only
// where the model thought and there is a record. What is missing or broken is no thinking.
function thinking(index, thought) {
  for (const end = Date.now() + 40; ; program.pause(5)) {
    let line;
    while ((line = program.added())) note(line);
    for (let i = steps.length - 1; i >= 0; i--) {
      if ((steps[i].step_index || 0) !== index) continue;
      const found = steps[i].thinking;
      steps = steps.slice(i + 1); // a later step's
      return typeof found === "string" ? found : "";
    }
    steps = [];
    if (line === false || !thought || Date.now() > end) return "";
  }
}

function note(line) {
  let e;
  try { e = JSON.parse(line); } catch { return; }
  if (e?.type === "USER_INPUT") [steps, ours] = [[], true];
  if (e?.type === "PLANNER_RESPONSE" && ours) steps.push(e);
}

function result(r) {
  if (!taken && r.status === "SUCCESS") return; // of an earlier turn
  asked = false;
  const said = typeof r.error === "string" ? r.error : r.error ? JSON.stringify(r.error) : "";
  const denied = JSON.stringify(r.denied_actions || []);
  if (denied.includes('"mcp')) // also as the rule "mcp(ag_ag/…)"; the only server it has is agenticc's
    return fail("plain", `agy refused to call agenticc's tools (${denied}): its own settings deny what agenticc allows with --settings; look for a deny rule in agy's settings.json`);
  if (r.status === "SUCCESS" && r.finished_reason !== "print_timeout") return program.reply("{}");
  const limit = overLimit();
  if (limit) return fail("limit", said || limit);
  fail("ended", `agy ended the turn with ${r.status} ${r.finished_reason || ""}: ${said}`.trim());
}

// overLimit is what agy says of a request that a limit refused, "" for none. The result says
// only that the turn failed, and this is in another stream, so it is waited for a moment:
// AGY_ERROR: {"status":"RESOURCE_EXHAUSTED","error_code":429,…}
function overLimit() {
  for (const end = Date.now() + 200; ; program.pause(5)) {
    const all = program.errors(), at = all.lastIndexOf("AGY_ERROR: ");
    try {
      const line = at < 0 ? "" : all.slice(at + 11).split("\n")[0], e = JSON.parse(line);
      return e.status === "RESOURCE_EXHAUSTED" || String(e.error_code) === "429" ? line : "";
    } catch { /* it is not there yet, or not whole */ }
    if (Date.now() > end) return "";
  }
}

const fail = (kind, message) => program.fail(JSON.stringify({kind, message}));
