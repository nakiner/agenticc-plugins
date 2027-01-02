// The review comments of the branch's pull request at github.com, as threads of the view
// "branch". What GitHub answers is other people's text: it goes into threads and lists,
// never to the agent. The store has one small entry for a folder: which pull request was read.
const api = "https://api.github.com/repos/";
const maxComments = 1000, maxPages = 50, maxThreads = 500, maxNotes = 100; // the newest are shown
const maxNote = 21000, maxAll = 1300000;               // characters of up to 3 bytes: agenticc takes 64 KiB and 4 MiB
const pages = {};         // the comments of a reading that is under way, by its id
// The chats read since the script was loaded, the last one last, with how many threads on lines
// each was shown: changes.updated names all of those in the view branch, and none without a line.
// A chat is not read at each change: only after a failure that may pass, a login or another token,
// or when agenticc forgot its threads. When GitHub takes no more requests it is not asked again by
// itself either: a person does that with refresh.
const looked = new Map();
const maxLooked = 10;     // agenticc remembers 32 views of a plugin, up to 3 for a chat

on("command", e => {
  if (e.action === "login") emit({do: "login"});
  else if (e.action === "refresh") look(e, {number: e.args.number});
  else answer(e.args.comment, e.args.text, e);
});
on("settings", () => looked.clear());
on("login.done", () => looked.clear());
on("login.done", e => emit(e.error ? {do: "done", error: e.error + "; an access token in the plugin's settings works without signing in"}
  : {do: "done", text: "Signed in to GitHub. Read the comments with: /github-review refresh"}));
on("changes.comment", e => e.thread ? answer(e.thread, e.text, e)
  : emit({do: "done", error: "this plugin answers comments that are on GitHub already; begin a new one on the pull request's page"}));
// After a restart the comments come back by themselves, if they were read before.
on("changes.updated", e => {
  const shown = looked.get(chatOf(e));
  if (shown === undefined || shown && e.view === "branch" && !e.threads.length) look(e, {quiet: true});
});

const chatOf = e => [e.workspace, e.chat, e.repo?.branch].join(" ");
const keyOf = e => e.workspace + "/pull";
const headOf = e => e.repo.path.split("/")[0] + ":" + e.repo.branch;

// A reading ends with a sentence. quiet: nobody asked, so it is not said; said: what
// went well before it, so that a failure now is no error of the whole.
function stop(ask, sentence) {
  delete pages[ask.id];
  emit(ask.quiet ? {do: "done"} : ask.said ? {do: "done", text: ask.said + " " + sentence} : {do: "done", error: sentence});
}

function request(e, path, step, more) {
  emit({do: "http", url: api + path, with: step, headers: {
    Authorization: "Bearer " + (e.signed_in ? "${secret.login}" : "${secret.token}"),
    Accept: "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"}, ...more});
}

function look(e, ask) {
  const {host, path, branch} = e.repo || {};
  if (!/^(ssh\.)?github\.com$/.test(host || "") || !/^[^/]+\/[^/]+$/.test(path || "")) {
    return stop(ask, "there is no repository of github.com here; open a full clone of one, whose remote origin is at github.com");
  }
  if (!branch) return stop(ask, "no branch is checked out; switch to the branch of the pull request");
  looked.delete(chatOf(e));
  looked.set(chatOf(e), 0);
  if (looked.size > maxLooked) looked.delete(looked.keys().next().value);
  emit({do: "store.get", keys: [keyOf(e)], with: ask});
}

on("store.value", e => {
  const ask = e.with, kept = e.values[keyOf(e)];
  if (kept?.branch === e.repo.branch) ask.kept = kept.number;
  if (ask.quiet && (!ask.kept || kept.login && !e.signed_in)) return;
  if (!ask.quiet) emit({do: "progress", text: "Reading the pull request"});
  ask.id = Date.now().toString(36) + Math.random().toString(36).slice(2);
  find(e, ask, e.repo.path);
});

const find = (e, ask, repo) => request(e, repo + "/pulls?state=open&per_page=100&head=" + encodeURIComponent(headOf(e)), {...ask, repo, step: "pulls"});
const read = (e, ask) => request(e, `${ask.repo}/pulls/${ask.number}/comments?sort=created&direction=desc&per_page=${ask.per}&page=${ask.page}`, {...ask, asked: (ask.asked || 0) + 1, step: "comments"});

// Whether an answer is what was asked for: another one must not pass for "no pull request", and
// agenticc refuses a thread with a number where a text belongs. GitHub sends null for what is not there.
const every = (kind, ...values) => values.every(v => v == null || typeof v === kind);
const readable = {
  pulls: all => Array.isArray(all) && all.every(p => typeof p?.number === "number" && p.base?.ref && typeof p.base.ref === "string"),
  fork: repo => typeof repo?.fork === "boolean" && (!repo.fork || !repo.parent || typeof repo.parent.full_name === "string"),
  comments: found => Array.isArray(found) && found.every(c => typeof c?.id === "number" && typeof c.path === "string"
    && every("string", c.body, c.diff_hunk, c.created_at, c.user?.login)
    && every("number", c.in_reply_to_id, c.line, c.start_line, c.original_line, c.original_start_line)),
};

on("http.done", e => {
  const ask = e.with;
  // Each comment brings its piece of the diff. A page too large for agenticc is read in five parts.
  if (ask.step === "comments" && ask.per > 4 && /larger than/.test(e.error || "")) return read(e, {...ask, per: ask.per / 5, page: (ask.page - 1) * 5 + 1});
  if (e.error || e.status >= 500) looked.delete(chatOf(e));
  if (ask.step === "sent" && (e.error || e.status >= 500)) return stop(ask, "GitHub did not say whether it has your answer; read the comments again before you send it once more");
  const sentence = wrong(e, ask.repo);
  if (sentence) stop(ask, sentence);
  else if (ask.step === "sent") look(e, {said: "Your answer is on GitHub."});
  else {
    let data;
    try { data = JSON.parse(e.body); } catch { /* it is none */ }
    if (!readable[ask.step](data)) {
      looked.delete(chatOf(e));
      return stop(ask, "GitHub sent an unreadable answer; try again later");
    }
    steps[ask.step](e, ask, data);
  }
});

// What to do about an answer that is none, "" for a good one.
function wrong({error, status, headers, body, signed_in}, what) {
  if (error) return `GitHub did not answer (${error}); check the network and try again`;
  if (status < 300) return "";
  if (status === 401) return signed_in ? "GitHub does not take the login any more; sign in again: /github-review login" : "GitHub does not take the access token; store a new one in the plugin's settings";
  if (status === 429 || status === 403 && (headers["x-ratelimit-remaining"] === "0" || headers["retry-after"] || /rate limit/i.test(body))) {
    const wait = Number(headers["retry-after"]) || headers["x-ratelimit-remaining"] === "0" && Number(headers["x-ratelimit-reset"]) - Date.now() / 1000;
    return `GitHub takes no more requests for now; try again in ${Math.max(1, Math.ceil((wait || 60) / 60))} min`;
  }
  if (status === 403) return "GitHub does not allow this; the login or the access token needs the right to read and write pull requests, and an organization may have to approve it";
  if (status === 404) return `GitHub shows no ${what}; if it is private, sign in or store an access token with a right to it`;
  return `GitHub answered HTTP ${status}; try again later, or use the pull request's page`;
}

const steps = {
  pulls(e, ask, all) {
    const pull = all.find(p => p.number === (ask.number || ask.kept)) || !ask.number && all.length === 1 && all[0];
    if (pull) {
      pages[ask.id] = [];
      return read(e, {...ask, number: pull.number, base: pull.base.ref, per: 100, page: 1});
    }
    if (all.length) return stop(ask, `the branch has other open pull requests: ${all.map(p => p.number + " into " + p.base.ref).join(", ")}; name the one to read: /github-review refresh ${all[0].number}`);
    // A fork's pull request stands in the repository the fork was made from.
    if (ask.repo === e.repo.path) return request(e, ask.repo, {...ask, step: "fork"});
    none(e, ask);
  },
  fork(e, ask, repo) {
    if (repo.fork && repo.parent) find(e, ask, repo.parent.full_name);
    else none(e, ask);
  },
  comments(e, ask, found) {
    const list = pages[ask.id];
    if (!list) return stop(ask, "the reading was interrupted; read the comments again");
    list.push(...found.map(c => ({root: c.in_reply_to_id || c.id, place: placeOf(c), path: c.path,
      note: {author: c.user?.login || "ghost", text: cut(c.body || ""), at: c.created_at}})));
    const more = /rel="next"/.test(e.headers.link || "");
    if (more && ask.page * ask.per < maxComments && ask.asked < maxPages) return read(e, {...ask, page: ask.page + 1});
    delete pages[ask.id];
    show(e, ask, list.reverse(), more);
  },
};

function none(e, ask) {
  if (ask.kept) { // it was closed or merged
    emit({do: "store.set", values: {[keyOf(e)]: null}});
    emit({do: "changes.threads", view: "branch", threads: []});
  }
  stop(ask, `GitHub has no open pull request from ${headOf(e)}; push the branch and open one, or, for the branch of somebody's fork, work in a clone of that fork`);
}

const cut = text => text.length > maxNote ? text.slice(0, maxNote).replace(/[\uD800-\uDBFF]$/, "") + "…" : text;

// The commented lines are the last ones of diff_hunk on the comment's side. A comment
// whose lines changed has no line any more, only its first one. A whole file has no place.
function placeOf(c) {
  const side = c.side === "LEFT" ? "old" : "new", end = c.line || c.original_line, start = c.line ? c.start_line : c.original_start_line;
  const startSide = c.line ? c.start_side : c.original_start_side;
  if (c.subject_type === "file" || !end) return;
  const code = (c.diff_hunk || "").split("\n").slice(1).filter(line => line[0] === " " || line[0] === (side === "old" ? "-" : "+")).map(line => line.slice(1));
  const lines = code.slice(-(start && start < end && (startSide || c.side) === c.side ? end - start + 1 : 1));
  if (!lines.length) return;
  const before = code.slice(0, -lines.length).slice(-3);
  // Nothing before them: only their text can find them, so they must be there once.
  return {file: c.path, side, start: end - lines.length + 1, end, lines, before, unique: !before.length};
}

function show(e, ask, list, more) {
  const groups = new Map(), threads = [];
  for (const c of list) groups.has(c.root) ? groups.get(c.root).push(c) : groups.set(c.root, [c]);
  let left = maxAll;
  for (const [root, [first, ...rest]] of [...groups].reverse()) {
    const notes = [first, ...rest.slice(1 - maxNotes)].map(c => c.note);
    if (!first.place) notes[0].author += " · " + first.path;
    const thread = {id: `${ask.repo}/pulls/${ask.number}/comments/${root}`, state: "open", reply: true, place: first.place, notes};
    left -= JSON.stringify(thread).length;
    more = more || rest.length >= maxNotes;
    if (left < 0 || threads.length === maxThreads) { more = true; break; }
    threads.unshift(thread);
  }
  emit({do: "store.set", values: {[keyOf(e)]: {branch: e.repo.branch, number: ask.number, login: e.signed_in}}});
  emit({do: "changes.threads", view: "branch", base: ask.base, count: threads.length, threads});
  if (looked.has(chatOf(e))) looked.set(chatOf(e), threads.filter(t => t.place).length);
  const count = threads.reduce((sum, t) => sum + t.notes.length, 0);
  let text = `${ask.said ? ask.said + " " : ""}${count} ${count === 1 ? "comment" : "comments"} of pull request ${ask.number}${more ? ", the newest; there are more on its page" : ""}`;
  // Only a window has Changes to show them in.
  if (!ask.said && (e.surface === "terminal" || e.surface === "shell")) text = [text, ...threads.map(written)].join("\n\n");
  emit(ask.quiet ? {do: "done"} : {do: "done", text});
}

const written = ({id, place, notes}) => [id + (place ? "  " + place.file + ":" + place.end : ""), ...notes.map(n => n.author + ": " + n.text)].join("\n");

// A thread's id is the path of its first comment, so an answer needs nothing else.
function answer(id, text, e) {
  if (!/^[\w.-]+\/[\w.-]+\/pulls\/\d+\/comments\/\d+$/.test(id)) return emit({do: "done", error: `there is no comment ${id}; /github-review refresh lists them with their ids in a terminal`});
  // Before 0.9.9 agenticc puts the token in wherever a body says ${secret.token}, and the text may quote
  // somebody who wrote that. Escaped, it is the same text to GitHub and no secret's name to agenticc.
  request(e, id + "/replies", {step: "sent", repo: id}, {method: "POST", body: JSON.stringify({body: text}).replaceAll("${", "\\u0024{")});
}
