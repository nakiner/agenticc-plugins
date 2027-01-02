// Package sdk is what a Go module of a plugin needs to talk to agenticc: the events,
// actions and tool calls as types, and the loop that reads and writes them.
//
//	func main() {
//		sdk.Module{Event: func(e sdk.Event) []sdk.Action {
//			return []sdk.Action{{Do: "done", Text: "Hello"}}
//		}}.Main()
//	}
//
// docs/events-and-actions.md and docs/tools-and-wasm.md say what each field means. An
// action has only the fields of its kind: agenticc refuses one with another field, so
// leave empty what docs/events-and-actions.md does not name for it.
package sdk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"runtime/debug"
)

// Module is the code of a plugin. Event answers the events, and is nil if there are none
// or a script gets them. Tool answers the calls of the model, one step at a time.
type Module struct {
	Event func(Event) []Action
	Tool  func(Call) Reply
}

// Main answers what comes from stdin until it ends: one request for most modules, one
// after another for a module with speech, which stays loaded.
func (m Module) Main() {
	if err := m.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Serve is Main with other streams, for a test.
func (m Module) Serve(in io.Reader, out io.Writer) error {
	requests := json.NewDecoder(in)
	for {
		var raw json.RawMessage
		if err := requests.Decode(&raw); errors.Is(err, io.EOF) {
			return nil
		} else if err != nil {
			return fmt.Errorf("the request is not JSON: %w", err)
		}
		answer, err := m.answer(raw)
		if err != nil {
			return err
		}
		if _, err := out.Write(answer); err != nil {
			return err
		}
	}
}

func (m Module) answer(raw []byte) ([]byte, error) {
	var head struct{ Event, Tool *string }
	if err := json.Unmarshal(raw, &head); err != nil {
		return nil, fmt.Errorf("the request is not an object of agenticc: %w", err)
	}
	switch {
	case head.Event != nil:
		return lines(m.event(raw)), nil
	case head.Tool != nil:
		line, err := encode(m.tool(raw))
		if err != nil {
			line, err = encode(Reply{Error: "the answer cannot be written: " + err.Error()})
		}
		return line, err
	}
	return nil, errors.New(`the request has neither "event" nor "tool"`)
}

// event has an answer to every event, also to one it cannot read and one the plugin's
// code panics at: without an answer the person would not read what went wrong.
func (m Module) event(raw []byte) (actions []Action) {
	defer onPanic(func(text string) { actions = Fail(text) })
	var event Event
	if err := json.Unmarshal(raw, &event); err != nil {
		return Fail("the event cannot be read: " + err.Error())
	}
	if m.Event == nil {
		return nil
	}
	return m.Event(event)
}

// tool is event for a tool call.
func (m Module) tool(raw []byte) (reply Reply) {
	defer onPanic(func(text string) { reply = Reply{Error: text} })
	var call Call
	if err := json.Unmarshal(raw, &call); err != nil {
		return Reply{Error: "the call cannot be read: " + err.Error()}
	}
	if m.Tool == nil {
		return Reply{Error: "this module has no tools"}
	}
	return m.Tool(call)
}

// onPanic is deferred. Where the panic was goes to stderr.
func onPanic(answer func(string)) {
	if p := recover(); p != nil {
		debug.PrintStack()
		answer(fmt.Sprint("panic: ", p))
	}
}

// lines writes the answer to one event: a line for each action, then the one that ends it.
func lines(actions []Action) []byte {
	var out bytes.Buffer
	for _, action := range actions {
		if action.Do == "end" { // agenticc takes one, and only as the last line
			if !reflect.DeepEqual(action, Action{Do: "end"}) {
				return lines(Fail("end: has no fields; a text or an error goes into done"))
			}
			continue
		}
		line, err := encode(action)
		if err != nil { // a value of the plugin's own that is no JSON
			return lines(Fail(action.Do + ": " + err.Error()))
		}
		out.Write(line)
	}
	out.WriteString(`{"do":"end"}` + "\n")
	return out.Bytes()
}

func encode(value any) ([]byte, error) {
	var line bytes.Buffer
	to := json.NewEncoder(&line)
	to.SetEscapeHTML(false)
	err := to.Encode(value)
	return line.Bytes(), err
}

// Fail ends the work with an error, which the person sees after the plugin's name. It is a
// whole answer: agenticc drops a panel, a notice or a message beside an error.
func Fail(text string) []Action { return []Action{{Do: "done", Error: text}} }

// Event is what agenticc tells a plugin. Only the fields of its kind are set.
type Event struct {
	Event string `json:"event"`

	// Every event.
	Agenticc  string                     `json:"agenticc"`  // its version, "" in a build that has none
	Surface   string                     `json:"surface"`   // window, web, terminal or shell
	Locale    string                     `json:"locale"`    // en
	Workspace string                     `json:"workspace"` // an opaque id of the folder
	Chat      string                     `json:"chat"`      // an opaque id, "" in the shell
	Settings  map[string]any             `json:"settings"`  // all but the secrets; a number is a float64
	SignedIn  bool                       `json:"signed_in"` // with auth
	Repo      *Repo                      `json:"repo"`      // with the changes permission, in a Git repository
	KV        map[string]json.RawMessage `json:"kv"`        // everything stored, with the kv permission

	Panel   string         `json:"panel"`   // open, click
	ID      string         `json:"id"`      // click: the button
	Item    string         `json:"item"`    // click: the item of a list it stands in
	Values  map[string]any `json:"values"`  // click: the fields of the panel by id
	Action  string         `json:"action"`  // command
	Args    map[string]any `json:"args"`    // command: a text, a float64 for an integer, or an object; Arg reads one
	Message *Message       `json:"message"` // command, from a button under a message

	// http.done and login.done.
	With     json.RawMessage   `json:"with"` // what the action carried
	Status   int               `json:"status"`
	Headers  map[string]string `json:"headers"`     // names in lower case
	Body     string            `json:"body"`        // a text in UTF-8
	BodyData []byte            `json:"body_base64"` // in place of Body: an answer that is no such text
	Error    string            `json:"error"`       // there was no answer

	// audio.
	File     string  `json:"file"` // where to read the recording
	Seconds  float64 `json:"seconds"`
	Language string  `json:"language"` // en, or auto

	// changes.updated and changes.comment.
	View    string        `json:"view"` // workspace, chat or branch
	Files   []ChangedFile `json:"files"`
	Threads []FoundThread `json:"threads"`
	Place   *Place        `json:"place"`  // a new comment
	Thread  string        `json:"thread"` // an answer in this thread, or the thread of a click
	Note    string        `json:"note"`   // the note a person edited
	Text    string        `json:"text"`
}

// Arg reads an argument of kind file or place, or any other, into to, such as a *File.
func (e Event) Arg(name string, to any) error {
	value, ok := e.Args[name]
	if !ok {
		return fmt.Errorf("%s is missing", name)
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, to)
}

// File is an argument of kind file; the module may read Path.
type File struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Path string `json:"path"`
}

// Repo is the Git repository of the workspace. Any field may be empty.
type Repo struct {
	Host   string `json:"host"`
	Path   string `json:"path"`
	Branch string `json:"branch"`
	Head   string `json:"head"`
	Base   string `json:"base"`
}

// Message is the chat message whose button was pressed.
type Message struct {
	Role string `json:"role"`
	Text string `json:"text"`
}

// ChangedFile is one file of changes.updated; Status is added, changed or deleted.
type ChangedFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

// FoundThread is the present place of a shown thread.
type FoundThread struct {
	ID    string `json:"id"`
	Place Place  `json:"place"`
	Found bool   `json:"found"`
}

// Place is where a comment belongs. Keep it and give it back whole.
type Place struct {
	File   string   `json:"file"`
	Side   string   `json:"side"` // old or new
	Start  int      `json:"start"`
	End    int      `json:"end"`
	Lines  []string `json:"lines"`
	Before []string `json:"before,omitempty"`
	After  []string `json:"after,omitempty"`
	Unique bool     `json:"unique,omitempty"`
}

// Action is what a plugin wants done: Do names it, and the comments say whose field each
// one is. The line that ends an answer is written by Module; an "end" of yours is left out.
type Action struct {
	Do string `json:"do"`

	ID       string    `json:"id,omitempty"`       // panel
	Title    string    `json:"title,omitempty"`    // panel
	Elements []Element `json:"elements,omitempty"` // panel
	Text     string    `json:"text,omitempty"`     // composer.insert, notify, progress, chat.send, done, and text, which only answers audio
	Level    string    `json:"level,omitempty"`    // notify: info or error
	Share    *float64  `json:"share,omitempty"`    // progress: from 0 to 1, such as new(0.4)

	Method   string            `json:"method,omitempty"` // http, and so are the next five
	URL      string            `json:"url,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Body     string            `json:"body,omitempty"`
	BodyData []byte            `json:"body_base64,omitempty"` // in place of Body, never beside it
	// BodySecrets are the secrets to put into Body, where ${secret.<key>} then stands exactly once.
	// Without a name here it is text like any other (agenticc 0.9.9).
	BodySecrets []string       `json:"body_secrets,omitempty"`
	With        any            `json:"with,omitempty"`   // http, login: comes back with the answer
	Values      map[string]any `json:"values,omitempty"` // store.set: nil deletes a key

	View    string   `json:"view,omitempty"` // changes.threads, and so are the next three
	Base    string   `json:"base,omitempty"` // for the view branch only
	Threads []Thread `json:"threads,omitempty"`
	Count   int      `json:"count,omitempty"`

	Data  any    `json:"data,omitempty"`  // done
	Error string `json:"error,omitempty"` // done: what the same answer shows, inserts or sends is dropped
}

// Element is one part of a panel; Kind says which of the fields it has (docs/panels.md).
type Element struct {
	Kind string `json:"kind"`           // text, table, list, field, choice, toggle, progress, image or button
	Text string `json:"text,omitempty"` // text: Markdown

	Columns []string   `json:"columns,omitempty"` // table
	Rows    [][]string `json:"rows,omitempty"`    // table
	Items   []Item     `json:"items,omitempty"`   // list

	ID          string   `json:"id,omitempty"`          // field, choice, toggle, button
	Label       string   `json:"label,omitempty"`       // these and progress
	Value       any      `json:"value,omitempty"`       // a text for field and choice, true or false for toggle
	Placeholder string   `json:"placeholder,omitempty"` // field
	Lines       int      `json:"lines,omitempty"`       // field: its height
	Options     []string `json:"options,omitempty"`     // choice

	Share *float64 `json:"share,omitempty"` // progress: from 0 to 1
	Data  []byte   `json:"data,omitempty"`  // image: a PNG, JPEG or WebP of up to 1 MiB
	Alt   string   `json:"alt,omitempty"`   // image: required

	Icon  string `json:"icon,omitempty"`  // button
	Style string `json:"style,omitempty"` // button: plain, main or danger
	Off   bool   `json:"off,omitempty"`   // button: greyed out
}

// Item is one row of a list.
type Item struct {
	ID      string   `json:"id"`
	Label   string   `json:"label"`
	Detail  string   `json:"detail,omitempty"`
	Buttons []Button `json:"buttons,omitempty"`
}

// Button is a button of a list item or a thread.
type Button struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Icon  string `json:"icon,omitempty"`
	Style string `json:"style,omitempty"`
	Off   bool   `json:"off,omitempty"`
}

// Thread is a discussion on lines of a diff; without a Place it stands above it.
type Thread struct {
	ID      string   `json:"id"`
	State   string   `json:"state"` // open or resolved
	Reply   bool     `json:"reply,omitempty"`
	Place   *Place   `json:"place,omitempty"`
	Notes   []Note   `json:"notes,omitempty"`
	Buttons []Button `json:"buttons,omitempty"`
}

// Note is one entry of a thread. A person can edit one with an ID.
type Note struct {
	ID     string `json:"id,omitempty"`
	Author string `json:"author,omitempty"`
	Text   string `json:"text"`
	At     string `json:"at,omitempty"` // RFC 3339
}

// Call is one step of a tool call. The first has an empty Phase, each later one what the
// step before it asked for; nothing else is kept between two steps.
type Call struct {
	Tool  string                     `json:"tool"`
	Args  json.RawMessage            `json:"args"`
	KV    map[string]json.RawMessage `json:"kv"`
	Phase struct {
		HTTP *HTTPResponse `json:"http_response"`
		LLM  *string       `json:"llm_response"`
	} `json:"phase"`
}

// HTTPResponse is the answer to NeedHTTP.
type HTTPResponse struct {
	Status int    `json:"status"`
	Body   string `json:"body"` // cut at 1 MiB
}

// Reply is the answer to one step: Result or Error ends the call, NeedHTTP or NeedLLM
// asks for one more step. KVSet, Log and Notify go with any of them.
type Reply struct {
	Result   string         `json:"result"`
	Images   []Image        `json:"images,omitempty"`
	Error    string         `json:"error,omitempty"`
	NeedHTTP *HTTPRequest   `json:"need_http,omitempty"`
	NeedLLM  *LLMRequest    `json:"need_llm,omitempty"`
	KVSet    map[string]any `json:"kv_set,omitempty"`
	Log      []string       `json:"log,omitempty"`
	Notify   string         `json:"notify,omitempty"`
}

// Image is a picture for the model: PNG, JPEG, GIF or WebP.
type Image struct {
	Name string `json:"name,omitempty"`
	Data []byte `json:"data"`
}

// HTTPRequest is a request of a tool. It has no headers and no secrets.
type HTTPRequest struct {
	Method string `json:"method"` // GET, if empty
	URL    string `json:"url"`
	Body   string `json:"body,omitempty"`
}

// LLMRequest is a question to the helper model.
type LLMRequest struct {
	Prompt string `json:"prompt"`
}
