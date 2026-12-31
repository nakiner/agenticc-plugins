/// <reference path="../../sdk/agenticc.d.ts" />
// Starter script for a program that answers one message and ends. It gets the message on its
// standard input. The lines it prints are made up:
//
//	{"session": "0a1b2c3d"}  {"say": "Hi"}  {"tool": "mcp__ag__read", "id": "t1"}  {"tool_done": "t1"}
//	{"used": {"input": 30, "cached": 20, "output": 5}}  {"end": true}  {"error": "…", "quota": true}
//
// Change them to those of your program. Each message has a process and an instance of this script.

const tools = {}; // the names of the tools that run, by id

on("turn", step => {
  /** @type {ProgramStep} */
  const {prompt = []} = JSON.parse(step);
  program.send(prompt.map(message => message.text).join("\n\n"));
});

on("line", line => {
  const m = JSON.parse(line);
  if (m.session) {
    program.own(m.session); // the next message goes on with it
    program.taken();        // and the message is in it, so a stop keeps it
  }
  if (m.say) program.text(m.say);
  if (m.tool) program.tool(m.id, tools[m.id] = m.tool, false);
  if (m.tool_done) program.tool(m.tool_done, tools[m.tool_done], true);
  if (m.used) program.used(JSON.stringify({input: m.used.input - m.used.cached, read: m.used.cached, output: m.used.output}));
  if (m.error) program.fail(JSON.stringify({kind: m.quota ? "limit" : "ended", message: m.error}));
  if (m.end) program.reply("{}");
});
