// Comments on lines of the changes, sent to the agent as one message. The store has two
// entries for a comment: <workspace>/<chat>/<id> and its text under <the same>/text, which
// may be too long to travel in `with`. Nothing is kept in memory between two events.
// chat.send has no answer: the message may wait in the queue and be removed there. So a
// comment says that it was handed to the chat, at `sent`, and never that the agent has it.
const prefixOf = e => e.workspace + "/" + (e.chat ? e.chat + "/" : ""); // a shell has no chat: it sees those of all
const load = (e, then) => emit({do: "store.get", prefix: prefixOf(e), with: then});
const quoted = 20, wide = 500; // lines of the code in the message, and characters of one
const maxMessage = 87000;      // characters of up to 3 bytes: chat.send takes 256 KiB, and one comment always fits
const long = {do: "done", error: "a comment holds up to 64 KiB of text; shorten it"};

// agenticc shows no longer one, and none beside it: such a text must not get into the store.
function tooLong(text) {
  let bytes = 0; // in UTF-8; a pair of surrogates has 4
  if (text.length <= 65536) for (const c of text) bytes += c < "\x80" ? 1 : c < "\u0800" ? 2 : c.length + 2;
  return text.length > 65536 || bytes > 65536;
}

on("changes.updated", e => load(e, {then: "move", to: Object.fromEntries(e.threads.map(t => [t.id, [t.place.start, t.place.end, t.found]]))}));
on("changes.comment", e => e.thread ? edit(e, e.thread, e.text) : add(e, e.place, e.text));
on("click", e => load(e, {then: e.id, id: e.thread}));
on("command", e => {
  if (e.action === "comment") add(e, e.args.place, e.args.text);
  else if (e.action === "edit") edit(e, e.args.id, e.args.text);
  else load(e, {then: e.action, id: e.args.id});
});

function add(e, place, text) {
  if (!e.chat) return emit({do: "done", error: "a comment belongs to a chat; write it there"});
  if (tooLong(text)) return emit(long);
  const at = new Date().toISOString(), id = Date.now().toString(36) + Math.random().toString(36).slice(2, 5);
  emit({do: "store.set", values: {[prefixOf(e) + id]: {state: "open", at, view: e.view || "workspace", place}, [prefixOf(e) + id + "/text"]: text}});
  load(e, {then: "show"});
}

// The text is written at once; store.value takes it back if there is no such comment.
function edit(e, id, text) {
  if (tooLong(text)) return emit(long);
  emit({do: "store.set", values: {[prefixOf(e) + id + "/text"]: text}});
  load(e, {then: "edited", id});
}

on("store.value", e => {
  const prefix = prefixOf(e), ask = e.with, notes = [], changed = {};
  for (const [key, value] of Object.entries(e.values)) {
    if (!key.endsWith("/text")) notes.push({key, id: key.slice(prefix.length), text: e.values[key + "/text"], ...value});
  }
  notes.sort((a, b) => a.at + a.id < b.at + b.id ? -1 : 1); // the store has no order, and two may be of one moment
  const branch = notes.some(n => n.view === "branch"); // also if its last one goes now
  const fresh = notes.filter(n => n.state === "open" && !n.sent);
  const keep = n => { const {key, id, text, ...entry} = n; changed[key] = entry; };

  if (ask.id !== undefined) {
    const n = notes.find(n => n.id === ask.id);
    if (!n) {
      if (ask.then === "edited") emit({do: "store.set", values: {[prefix + ask.id + "/text"]: null}});
      return emit({do: "done", error: "there is no comment " + ask.id});
    }
    if (ask.then === "resolve") n.state = n.state === "open" ? "resolved" : "open";
    if (ask.then === "edited") delete n.sent; // this text was not handed to the chat
    keep(n);
    if (ask.then === "delete") {
      changed[n.key] = changed[n.key + "/text"] = null;
      notes.splice(notes.indexOf(n), 1);
    }
  }
  if (ask.then === "move") {
    for (const n of notes) {
      const [start, end, found] = ask.to[n.id] || [];
      if (!start || n.place.start === start && !n.lost === found) continue;
      Object.assign(n.place, {start, end});
      n.lost = !found;
      keep(n);
    }
  }
  let handed = [];
  if (ask.then === "list") return emit({do: "done", text: notes.map(n => n.id + (n.state === "open" ? n.sent ? " (handed to the chat)" : "" : " (resolved)") + " " + written(n)).join("\n\n") || "There are no comments."});
  if (ask.then === "submit") {
    if (!fresh.length) return emit({do: "done", text: "There is no new comment."});
    let left = maxMessage;
    handed = fresh.filter(n => (left -= written(n).length + 2) > 0); // the oldest; the others stay new
    if (!handed.length) return emit({do: "done", error: "comment " + fresh[0].id + " is too long for one message; shorten or delete it"});
    emit({do: "chat.send", text: "Review of the current changes:\n\n" + handed.map(written).join("\n\n")});
    for (const n of handed) {
      n.sent = new Date().toISOString();
      keep(n);
    }
  }
  if (Object.keys(changed).length) emit({do: "store.set", values: changed});
  show(notes, branch);
  const more = fresh.length - handed.length;
  if (ask.then === "submit") emit({do: "done", text: (handed.length === 1 ? "1 comment" : handed.length + " comments") + " handed to the chat" + (more ? "; " + more + " more did not fit into one message, so submit again" : "")});
});

// path:12-14, the lines, the comment.
function written(n) {
  const {file, side, start, end, lines} = n.place;
  const about = (side === "old" ? " (before the change)" : "") + (n.lost ? " (this code has changed since)" : "");
  const code = lines.slice(0, quoted).map(line => "    " + (line.length > wide ? line.slice(0, wide).replace(/[\uD800-\uDBFF]$/, "") + "…" : line));
  if (lines.length > quoted) code.push("    … " + (lines.length - quoted) + " more lines");
  return file + ":" + start + (end > start ? "-" + end : "") + about + "\n" + code.join("\n") + "\n" + n.text;
}

// A line of the new side is the same in the folder and the chat; an old side belongs to its
// view, and so does a line of the branch, whose commits may be older than the folder.
function show(notes, branch) {
  const count = notes.filter(n => n.state === "open" && !n.sent).length;
  for (const view of ["workspace", "chat", ...(branch ? ["branch"] : [])]) {
    emit({do: "changes.threads", view, count, threads: notes.filter(n => n.view === view || n.view !== "branch" && n.place.side === "new" && view !== "branch").slice(-500).map(n => ({
      id: n.id, state: n.state, place: n.place,
      notes: [{id: "text", author: "You", text: n.text, at: n.at}, ...(n.sent ? [{author: "Local review", text: "Handed to the chat", at: n.sent}] : [])],
      buttons: [{id: "resolve", label: n.state === "open" ? "Resolve" : "Open again"}, {id: "delete", label: "Delete"}]}))});
  }
}
