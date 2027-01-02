// Type definitions for agenticc JavaScript plugins (API 2).
// Use via `/// <reference path="../../sdk/agenticc.d.ts" />` or a jsconfig.json.
// No build step is needed. The runtime has the JavaScript language, on, emit and console,
// in a script that speaks to an installed program also program (at the end of this file), and
// nothing of a browser or Node.js. An action and an element have only the fields listed
// here: agenticc refuses one with another field.

type Surface = "window" | "web" | "terminal" | "shell";

type Icon =
  | "activity" | "archive" | "branch" | "chat" | "check" | "clock" | "code" | "copy" | "diff" | "file"
  | "folder" | "info" | "key" | "microphone" | "monitor" | "moon" | "palette" | "pencil" | "phone" | "plug"
  | "refresh" | "search" | "settings" | "shield" | "sparkles" | "sun" | "terminal" | "warning";

type ButtonStyle = "plain" | "main" | "danger";
type DiffView = "workspace" | "chat" | "branch";
type DiffSide = "old" | "new";
type JSONValue = string | number | boolean | null | JSONValue[] | { [key: string]: JSONValue };

/** Git repository metadata (present when the plugin has the "changes" permission). */
interface Repo {
  host?: string;
  path?: string;
  branch?: string;
  head?: string;
  base?: string;
}

/** Chat message attached to a command triggered from a message button. */
interface Message {
  role: string;
  text: string;
}

/** One changed file reported by changes.updated. */
interface ChangedFile {
  path: string;
  status: "added" | "changed" | "deleted";
}

/** Location of a comment inside a diff. Keep and return as received. */
interface Place {
  file: string;
  side: DiffSide;
  start: number;
  end: number;
  lines: string[];
  before?: string[];
  after?: string[];
  unique?: boolean;
}

/** Updated location of a thread returned by changes.updated. */
interface FoundThread {
  id: string;
  place: Place;
  found: boolean;
}

/** Button inside a list item or a diff thread. */
interface Button {
  id: string;
  label: string;
  icon?: Icon;
  style?: ButtonStyle;
  off?: boolean;
}

/** One row of a list element in a panel. */
interface Item {
  id: string;
  label: string;
  detail?: string;
  buttons?: Button[];
}

/** One entry inside a diff thread. An entry with an id can be edited by the user. */
interface Note {
  id?: string;
  author?: string;
  text: string;
  /** RFC 3339 timestamp. */
  at?: string;
}

/** A discussion thread shown on a diff (or above it when place is omitted). */
interface Thread {
  id: string;
  state: "open" | "resolved";
  reply?: boolean;
  place?: Place;
  notes?: Note[];
  buttons?: Button[];
}

/** Markdown text without HTML or images. Only https links are clickable. */
interface TextElement {
  kind: "text";
  text: string;
}

/** Table with 1-12 columns and up to 500 rows. */
interface TableElement {
  kind: "table";
  columns: string[];
  rows?: string[][];
}

/** List of up to 500 items with optional buttons. */
interface ListElement {
  kind: "list";
  items?: Item[];
}

/** Text input field. Values arrive in the next click event. */
interface FieldElement {
  kind: "field";
  id: string;
  label?: string;
  placeholder?: string;
  value?: string;
  lines?: number;
}

/** Single-choice selector (1-500 options). Values arrive in the next click event. */
interface ChoiceElement {
  kind: "choice";
  id: string;
  label?: string;
  options: string[];
  value?: string;
}

/** Boolean toggle. Values arrive in the next click event. */
interface ToggleElement {
  kind: "toggle";
  id: string;
  label?: string;
  value?: boolean;
}

/** Progress indicator. Without share it shows only that something is going on. */
interface ProgressElement {
  kind: "progress";
  label?: string;
  /** How much is done, from 0 to 1. */
  share?: number;
}

/** PNG, JPEG, or WebP image in base64: up to 1 MiB of bytes, before base64. The body_base64 of http.done fits as it is. */
interface ImageElement {
  kind: "image";
  data: string;
  alt: string;
}

/** Button that emits a click event when pressed. */
interface ButtonElement {
  kind: "button";
  id: string;
  label: string;
  icon?: Icon;
  style?: ButtonStyle;
  off?: boolean;
}

type PanelElement =
  | TextElement
  | TableElement
  | ListElement
  | FieldElement
  | ChoiceElement
  | ToggleElement
  | ProgressElement
  | ImageElement
  | ButtonElement;

/** Fields present on every event. */
interface BaseEvent {
  /** The version of agenticc, such as "0.9.7"; empty in a build that has none. */
  agenticc: string;
  surface: Surface;
  locale: string;
  /** Opaque id of the workspace folder; prefix store keys with it for per-project data. */
  workspace: string;
  /** Opaque id of the current chat (absent in the shell). */
  chat?: string;
  /** All non-secret settings with defaults filled in. */
  settings: Record<string, any>;
  /** Present when the plugin declares auth. */
  signed_in?: boolean;
  /** Present in a Git repository when the plugin has the "changes" permission. */
  repo?: Repo;
}

interface StartEvent extends BaseEvent {
  event: "start";
}

interface StopEvent extends BaseEvent {
  event: "stop";
}

interface OpenEvent extends BaseEvent {
  event: "open";
  panel: string;
}

interface ClickEvent extends BaseEvent {
  event: "click";
  id: string;
  panel?: string;
  item?: string;
  thread?: string;
  /** Panel field values by id; omitted on Changes thread button clicks. */
  values?: Record<string, any>;
}

interface CommandEvent extends BaseEvent {
  event: "command";
  action: string;
  args: Record<string, any>;
  message?: Message;
}

interface SettingsEvent extends BaseEvent {
  event: "settings";
  changed: string[];
}

interface StoreValueEvent extends BaseEvent {
  event: "store.value";
  values: Record<string, any>;
  with?: any;
}

/** The answer to http: a text in UTF-8, bytes that are no such text, or no answer. */
type HttpDoneEvent = BaseEvent & { event: "http.done"; with?: any } & (
  | { status: number; /** Names are in lower case. */ headers: Record<string, string>; body: string; body_base64?: undefined; error?: undefined }
  | { status: number; headers: Record<string, string>; body?: undefined; /** Uint8Array.fromBase64 decodes it. */ body_base64: string; error?: undefined }
  | { error: string; status?: undefined; headers?: undefined; body?: undefined; body_base64?: undefined }
);

interface LoginDoneEvent extends BaseEvent {
  event: "login.done";
  error?: string;
  with?: any;
}

/** Recording ready (WASM speech modules only). language is a code such as "en", or "auto". */
interface AudioEvent extends BaseEvent {
  event: "audio";
  file: string;
  seconds: number;
  language: string;
}

interface ChangesUpdatedEvent extends BaseEvent {
  event: "changes.updated";
  view: DiffView;
  files: ChangedFile[];
  threads: FoundThread[];
}

interface ChangesCommentEvent extends BaseEvent {
  event: "changes.comment";
  view: DiffView;
  place?: Place;
  thread?: string;
  note?: string;
  text: string;
}

interface EventMap {
  start: StartEvent;
  stop: StopEvent;
  open: OpenEvent;
  click: ClickEvent;
  command: CommandEvent;
  settings: SettingsEvent;
  "store.value": StoreValueEvent;
  "http.done": HttpDoneEvent;
  "login.done": LoginDoneEvent;
  audio: AudioEvent;
  "changes.updated": ChangesUpdatedEvent;
  "changes.comment": ChangesCommentEvent;
}

type AgenticcEvent = EventMap[keyof EventMap];

interface PanelAction {
  do: "panel";
  id: string;
  title?: string;
  elements?: PanelElement[];
}

interface ComposerInsertAction {
  do: "composer.insert";
  text: string;
}

interface NotifyAction {
  do: "notify";
  text: string;
  level?: "info" | "error";
}

interface ProgressAction {
  do: "progress";
  text?: string;
  /** How much is done, from 0 to 1. */
  share?: number;
}

type HttpAction = {
  do: "http";
  url: string;
  method?: string;
  headers?: Record<string, string>;
  with?: any;
} & (
  | {
      body?: string;
      /** The secrets to put into body, where ${secret.<key>} then stands exactly once. Without a name here it is text like any other (agenticc 0.9.9). */
      body_secrets?: string[];
      body_base64?: undefined;
    }
  | { body?: undefined; /** Bytes in place of body, never beside it. A secret is not put into them. */ body_base64: string }
);

interface LoginAction {
  do: "login";
  with?: any;
}

type StoreGetAction =
  | { do: "store.get"; keys: string[]; prefix?: string; with?: any }
  | { do: "store.get"; keys?: string[]; prefix: string; with?: any };

interface StoreSetAction {
  do: "store.set";
  /** Values to write (any JSON-serializable value). Use null to delete a key. */
  values: Record<string, any>;
}

interface ChangesThreadsAction {
  do: "changes.threads";
  view: DiffView;
  /** For the view "branch" only. */
  base?: string;
  threads?: Thread[];
  count?: number;
}

/** There is no answer: the message may wait in the chat's queue, and a person may remove it there. */
interface ChatSendAction {
  do: "chat.send";
  text: string;
}

interface DoneAction {
  do: "done";
  text?: string;
  data?: any;
  /** agenticc shows it. A panel, notice, inserted text or message of the same answer is dropped. */
  error?: string;
}

/** What a script may emit. A module has "text" and "end" too; sdk/sdk.go has its types. */
type AgenticcAction =
  | PanelAction
  | ComposerInsertAction
  | NotifyAction
  | ProgressAction
  | HttpAction
  | LoginAction
  | StoreGetAction
  | StoreSetAction
  | ChangesThreadsAction
  | ChatSendAction
  | DoneAction;

/**
 * Register a handler for one named event. Returns a function that removes it.
 * An error the handler throws, or its promise is rejected with, ends the work.
 */
declare function on<K extends keyof EventMap>(event: K, handler: (e: EventMap[K]) => void | Promise<void>): () => void;
/** Register a handler for every event. Returns a function that removes it. */
declare function on(handler: (e: AgenticcEvent) => void | Promise<void>): () => void;

/**
 * Register a function of a script that speaks to an installed program ("programs" in plugin.json, docs/connections.md).
 * agenticc calls it by its name and awaits no promise. turn, line and cut are needed.
 */
declare function on<K extends keyof ProgramCalls>(name: K, handler: ProgramCalls[K]): () => void;

/** Send an action to agenticc. */
declare function emit(action: AgenticcAction): void;

/** All five write a line to agenticc's log. */
declare const console: {
  log(...args: any[]): void;
  debug(...args: any[]): void;
  info(...args: any[]): void;
  warn(...args: any[]): void;
  error(...args: any[]): void;
};

// --- A script that speaks to an installed program ("programs", docs/connections.md). ---
// Each text said to be JSON is read with JSON.parse and made with JSON.stringify.

/** What agenticc calls. A call may take 20 s and 256 MB. With host_tools in plugin.json only begin, turn and line are of use. */
interface ProgramCalls {
  /** A process is about to start. JSON of ProgramBegin. */
  begin: (begin: string) => void;
  /** One turn of a chat that goes on, JSON of ProgramTurn. Returns its lines of the transcript. */
  restore: (turn: string) => string;
  /** What the round brings: send it. JSON of ProgramStep. With host_tools it has only prompt; with per_message it comes before the program starts. */
  turn: (step: string) => void;
  /** One line of the program. */
  line: (text: string) => void;
  /** Nothing came in the time of program.within. */
  late: () => void;
  /** The reply broke off. Returns what there is of it: JSON of ProgramReply. */
  cut: () => string;
  /** Ask the program to end its turn. */
  stop: () => void;
  /** The round is over. Returns a note that begin gets when the chat starts again. */
  rest: () => string | null;
  /** Where a second process may resume the session. */
  resume_at: () => string;
  /** Whether this error says that a transcript was not read. */
  unreadable: (error: string) => boolean;
}

interface ProgramTool {
  name: string;
  description: string;
  /** JSON Schema, as JSON. */
  parameters: string;
}

interface ProgramBegin {
  model: string;
  /** The program's; empty without version_args. Not there with host_tools, as are work, marked, messages, note and list. */
  version: string;
  /** With host_tools the conversation that the program goes on with, "" for a new one. */
  session: string;
  /** The folder the program runs in, which is agenticc's. */
  work: string;
  /** Milliseconds since 1970. */
  now: number;
  tools: ProgramTool[];
  /** program.mark was called in an earlier process. */
  marked: boolean;
  /** How many messages the chat has. */
  messages: number;
  /** A side request, without tools. */
  side: boolean;
  /** What rest returned. */
  note?: string;
  /** Only the models are asked for: tell them in program.ready. */
  list?: boolean;
}

/** data is base64, or a name for it: pass it on whole. */
interface ProgramImage {
  type: string;
  data: string;
}

interface ProgramMessage {
  text: string;
  /** agenticc's own note, not the person's words. */
  host?: boolean;
  images?: ProgramImage[];
}

interface ProgramCall {
  id: string;
  tool: string;
  /** JSON, as the model wrote it. */
  args: string;
}

interface ProgramResult {
  id: string;
  tool?: string;
  args?: string;
  text: string;
}

interface ProgramStep {
  prompt?: ProgramMessage[];
  results?: ProgramResult[];
  notes?: string[];
  images?: ProgramImage[];
  /** After program.steers: a message of the person beside results. Send it before them. */
  words?: ProgramMessage[];
  /** After program.titles, once in a new chat: ask the program to name what text says. The line of its answer must carry id. */
  title?: {id: string; text: string};
}

interface ProgramTurn {
  role: "user" | "assistant" | "results";
  /** The number of the message it begins with. */
  at: number;
  messages?: ProgramMessage[];
  text?: string;
  calls?: ProgramCall[];
  /** What keep of the reply was. */
  kept?: string;
  /** A keep of another model. */
  foreign?: string;
  results?: ProgramResult[];
  notes?: ProgramMessage[];
  /** The call whose result the notes follow. */
  notes_for?: string;
  /** The results that the next turn(step) brings. */
  open?: boolean;
}

interface ProgramReply {
  text?: string;
  thinking?: string;
  calls?: ProgramCall[];
  usage?: { input?: number; output?: number; read?: number; write?: number; write_long?: number; reasoning?: number };
  partial?: boolean;
  /** JSON of blocks that come back as kept. */
  keep?: string;
  /** Of a skipped message: why there is another request. */
  cause?: string;
}

interface ProgramFailure {
  /** Another kind is an error like "plain". With host_tools: ended (tried again in a new conversation), limit, login or plain. */
  kind: "turn" | "limit" | "login" | "ended" | "stream" | "restart" | "output_limit" | "model_refused" | "paused" | "call" | "plain";
  message: string;
  /** What is kept of the reply: what cut returns, or only what was used. */
  shown?: "partial" | "billed" | "";
  status?: number;
  /** Seconds since 1970. */
  resets_at?: number;
  retry?: boolean;
  never_sent?: boolean;
  reason?: string;
  tokens?: number;
  tool?: string;
  arguments?: string;
  unmetered?: string;
}

/** Only in a script that agenticc runs for one of programs. */
declare const program: {
  /** One line to the program, JSON. says in plugin.json holds what it may be. With per_message and without says: the message as plain text, only in turn. */
  send(line: string): void;
  /** The program is ready. JSON: {} or, for list, {"models": [{"id", "name", "about", "efforts", "thinking_off"}], "plan"}. */
  ready(answer: string): void;
  text(piece: string): void;
  /** With whole, for host_tools: all that the model thought in one step. */
  thinking(piece: string, whole?: boolean): void;
  /** More of the arguments of a call. */
  input(key: string, tool: string, piece: string): void;
  input_text(key: string): string;
  /** The reply is whole, JSON of ProgramReply. With more, end has to follow. With host_tools "{}": the turn is over, and its text is what text said. */
  reply(reply: string, more?: boolean): void;
  /** A message that held nothing for the chat, JSON of ProgramReply: only its use counts. */
  skipped(reply: string): void;
  /** JSON: {} or {"unmetered", "priced": {"input", "output", "read", "write", "write_long", "usd"}}. */
  end(extra: string): void;
  /** JSON of ProgramFailure. */
  fail(failure: string): void;
  /** JSON: {"status", "resetsAt", "rateLimitType", "utilization"}. */
  limit(limit: string): void;
  window(model: string, window: number, maxOutput: number): void;
  /** late is called if no line comes in this time, which begins anew with each line; 0 ends it. */
  within(ms: number): void;
  /** The id of the program's session file. With host_tools the conversation, 8 to 64 letters, digits and "-": before ready, or with per_message before reply. */
  own(id: string): void;
  /** Opens that file; next reads its lines. */
  file(): boolean;
  next(): string | null;
  /** A member (a path with dots) of the line being read, or of text, as it was written. */
  raw(path: string, text?: string): string | null;
  /** Whether a text is one JSON object. */
  object(text: string): boolean;
  uuid(): string;
  mark(): void;
  /** So many kept blocks of another model were left out. */
  dropped(blocks: number): void;
  /** Nothing may go on in this process. */
  broken(): void;
  trace(note: string): void;
  /** The program takes a message while it waits for results, and the model reads it behind them: turn may bring words. agenticc 0.9.9 or later. */
  steers?(): void;
  /** The program can name a chat beside its turn: turn may bring title. agenticc 0.9.9 or later. */
  titles?(): void;
  /** The name it gave, "" for none. */
  title?(name: string): void;
  /** What that cost, once it is known. JSON: {"input", "output", "read", "write", "usd"}. */
  title_used?(use: string): void;

  // Only with host_tools:

  /** The program began the turn of the message. Only then a stop keeps the conversation. */
  taken(): void;
  /** A request to the model ended. JSON: {"input", "output", "read", "write", "reasoning", "requests"}; input is without read, requests says of how many this is the sum. */
  used(use: string): void;
  /** It is about to run a tool, or that is over. name is as the program writes it. */
  tool(id: string, name: string, over: boolean): void;
  /** The next line of home.journal, each once: null for none yet, false where there is no such file. */
  added(): string | null | false;
  /** The end of what the program wrote to stderr, without credentials. */
  errors(): string;
  /** Waits, 50 ms at most. */
  pause(ms: number): void;
};
