// Type definitions for agenticc JavaScript plugins (API 2).
// Use via `/// <reference path="../../sdk/agenticc.d.ts" />` or a jsconfig.json.
// No build step is needed. Only console.log is provided in the runtime.

type Surface = "window" | "web" | "terminal" | "shell";

type Icon =
  | "activity"
  | "archive"
  | "branch"
  | "chat"
  | "check"
  | "clock"
  | "code"
  | "copy"
  | "diff"
  | "file"
  | "folder"
  | "info"
  | "key"
  | "microphone"
  | "monitor"
  | "moon"
  | "palette"
  | "pencil"
  | "phone"
  | "plug"
  | "refresh"
  | "search"
  | "settings"
  | "shield"
  | "sparkles"
  | "sun"
  | "terminal"
  | "warning";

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

/** Progress indicator. Omit done for an indeterminate spinner. */
interface ProgressElement {
  kind: "progress";
  label?: string;
  /** Value from 0 to 1. */
  done?: number;
}

/** Base64-encoded PNG, JPEG, or WebP image (up to 1 MiB). */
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

interface HttpDoneSuccessEvent extends BaseEvent {
  event: "http.done";
  status: number;
  headers: Record<string, string>;
  body: string;
  error?: undefined;
  with?: any;
}

interface HttpDoneErrorEvent extends BaseEvent {
  event: "http.done";
  error: string;
  status?: undefined;
  headers?: undefined;
  body?: undefined;
  with?: any;
}

type HttpDoneEvent = HttpDoneSuccessEvent | HttpDoneErrorEvent;

interface LoginDoneEvent extends BaseEvent {
  event: "login.done";
  error?: string;
  with?: any;
}

/** Recording ready (WASM speech modules only). */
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
  body: PanelElement[];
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
  /** Value from 0 to 1. */
  done?: number;
}

interface HttpAction {
  do: "http";
  url: string;
  method?: string;
  headers?: Record<string, string>;
  body?: string;
  with?: any;
}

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

/** Recognised speech text (WASM speech modules only). */
interface TextAction {
  do: "text";
  text: string;
}

interface DiffThreadsAction {
  do: "diff.threads";
  view: DiffView;
  base?: string;
  threads: Thread[];
  count?: number;
}

interface ChatSendAction {
  do: "chat.send";
  text: string;
}

interface DoneAction {
  do: "done";
  text?: string;
  data?: any;
  error?: string;
}

type AgenticcAction =
  | PanelAction
  | ComposerInsertAction
  | NotifyAction
  | ProgressAction
  | HttpAction
  | LoginAction
  | StoreGetAction
  | StoreSetAction
  | TextAction
  | DiffThreadsAction
  | ChatSendAction
  | DoneAction;

/** Register a handler for one named event. Returns a function that removes it. */
declare function on<K extends keyof EventMap>(event: K, handler: (e: EventMap[K]) => void): () => void;
/** Register a handler for every event. Returns a function that removes it. */
declare function on(handler: (e: AgenticcEvent) => void): () => void;

/** Send an action to agenticc. */
declare function emit(action: AgenticcAction): void;

/** Minimal console provided by the plugin runtime. */
declare const console: {
  log(...args: any[]): void;
};
