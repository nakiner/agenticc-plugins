// Official search provider guest. Build for wasip1/wasm; the host mediates its
// one HTTP phase. No filesystem, direct sockets, credentials, KV or model calls.
package main

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type input struct {
	Tool string `json:"tool"`
	Args struct {
		Provider, Endpoint string
		Query              Query
	} `json:"args"`
	Phase struct {
		HTTP *struct {
			Status int    `json:"status"`
			Body   string `json:"body"`
		} `json:"http_response"`
	} `json:"phase"`
}

func main() {
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 2<<20))
	if err != nil {
		emit(map[string]any{"error": "read request"})
		return
	}
	var in input
	if json.Unmarshal(raw, &in) != nil || in.Tool != "search" {
		emit(map[string]any{"error": "invalid search request"})
		return
	}
	emit(run(in))
}
func emit(v any) {
	raw, err := json.Marshal(v)
	if err != nil {
		fmt.Print(`{"error":"encode response"}`)
		return
	}
	_, _ = os.Stdout.Write(raw)
}
func run(in input) map[string]any {
	q, err := in.Args.Query.Normalize()
	if err != nil {
		return map[string]any{"error": err.Error()}
	}
	if in.Phase.HTTP != nil {
		if in.Phase.HTTP.Status < 200 || in.Phase.HTTP.Status >= 300 {
			return map[string]any{"error": fmt.Sprintf("search provider returned HTTP %d", in.Phase.HTTP.Status)}
		}
		results, err := parse(in.Args.Provider, []byte(in.Phase.HTTP.Body), q.Limit)
		if err != nil {
			return map[string]any{"error": err.Error()}
		}
		raw, _ := json.Marshal(struct {
			Results []Result `json:"results"`
		}{results})
		return map[string]any{"result": string(raw)}
	}
	u, err := url.Parse(in.Args.Endpoint)
	if err != nil {
		return map[string]any{"error": "invalid configured search endpoint"}
	}
	method, body := "GET", ""
	switch in.Args.Provider {
	case "searxng":
		u.RawQuery = url.Values{"q": {q.Query}, "format": {"json"}}.Encode()
	case "brave":
		u.RawQuery = url.Values{"q": {q.Query}, "count": {strconv.Itoa(q.Limit)}}.Encode()
	case "exa":
		method = "POST"
		raw, _ := json.Marshal(map[string]any{"query": q.Query, "numResults": q.Limit, "type": "auto", "contents": map[string]bool{"highlights": true}})
		body = string(raw)
	default:
		return map[string]any{"error": "unsupported provider"}
	}
	return map[string]any{"need_http": map[string]string{"method": method, "url": u.String(), "body": body}}
}
func parse(provider string, raw []byte, limit int) ([]Result, error) {
	var data struct {
		Results []struct {
			Title      string   `json:"title"`
			URL        string   `json:"url"`
			Content    string   `json:"content"`
			Text       string   `json:"text"`
			Summary    string   `json:"summary"`
			Highlights []string `json:"highlights"`
		} `json:"results"`
		Web struct {
			Results []struct {
				Title       string `json:"title"`
				URL         string `json:"url"`
				Description string `json:"description"`
			} `json:"results"`
		} `json:"web"`
		Error jsontext.Value `json:"error"`
	}
	if json.Unmarshal(raw, &data) != nil {
		return nil, fmt.Errorf("search provider returned invalid JSON")
	}
	if len(data.Error) > 0 && string(data.Error) != "null" && string(data.Error) != `""` {
		return nil, fmt.Errorf("search provider returned an error")
	}
	out := []Result{}
	if provider == "brave" {
		for _, r := range data.Web.Results {
			if len(out) >= limit {
				break
			}
			out = append(out, Result{Title: r.Title, URL: r.URL, Snippet: r.Description})
		}
		return out, nil
	}
	for _, r := range data.Results {
		if len(out) >= limit {
			break
		}
		snippet := r.Content
		if provider == "exa" {
			snippet = strings.Join(r.Highlights, " ")
			if snippet == "" {
				snippet = r.Text
			}
			if snippet == "" {
				snippet = r.Summary
			}
		}
		out = append(out, Result{Title: r.Title, URL: r.URL, Snippet: snippet})
	}
	return out, nil
}
