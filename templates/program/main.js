/// <reference path="../../sdk/agenticc.d.ts" />
// Starter script for a program that speaks lines of JSON. The lines here are made up:
//
//	from the program   {"hello": true, "models": ["small"]}  {"say": "Hi"}  {"end": true, "input": 3, "output": 2}  {"error": "…"}
//	to the program     {"kind": "ask", "text": "…"}  {"kind": "stop"}
//
// Change them to those of your program, and says in plugin.json with them. One instance
// follows one process, so what is kept here lasts as long as the process.

let started = /** @type {ProgramBegin} */ ({});
let text = "";
let stopping = false;

/** @param {object} line */
const send = line => program.send(JSON.stringify(line));

on("begin", begin => { started = JSON.parse(begin); });

on("turn", step => {
  /** @type {ProgramStep} */
  const {prompt = []} = JSON.parse(step);
  text = "";
  send({kind: "ask", text: prompt.map(message => message.text).join("\n\n")});
});

on("line", line => {
  const m = JSON.parse(line);
  if (m.hello) {
    const models = (m.models || []).map(id => ({id, name: id}));
    program.ready(JSON.stringify(started.list ? {models} : {}));
  }
  if (m.say) {
    text += m.say;
    program.text(m.say);
  }
  if (m.error) program.fail(JSON.stringify({kind: "turn", message: m.error, shown: "partial"}));
  if (m.end && stopping) {
    stopping = false;
    program.end("{}");
  } else if (m.end) {
    program.reply(JSON.stringify({text, usage: {input: m.input, output: m.output}}));
  }
});

on("cut", () => JSON.stringify({text, partial: true}));

on("stop", () => {
  stopping = true;
  send({kind: "stop"});
});
