package main

import (
	json "encoding/json/v2"
	"strings"
	"testing"
)

func TestOfficialProviderFixturesAndBoundedSearchProtocol(t *testing.T) {
	fixtures := map[string]string{"searxng": `{"results":[{"title":"Searx result","url":"https://example.org/searx","content":"searx snippet"}]}`, "brave": `{"web":{"results":[{"title":"Brave result","url":"https://example.org/brave","description":"brave snippet"}]}}`, "exa": `{"results":[{"title":"Exa result","url":"https://example.org/exa","highlights":["exa snippet"]}]}`}
	for provider, raw := range fixtures {
		t.Run(provider, func(t *testing.T) {
			results, err := parse(provider, []byte(raw), 1)
			if err != nil || len(results) != 1 || results[0].Title == "" || results[0].Snippet == "" {
				t.Fatalf("parser %+v %v", results, err)
			}
			var in input
			in.Tool = "search"
			in.Args.Provider = provider
			in.Args.Endpoint = "https://search.example/search"
			in.Args.Query = Query{Query: "facts", Limit: 2}
			first := run(in)
			if first["need_http"] == nil {
				t.Fatalf("missing HTTP phase %+v", first)
			}
			phase, _ := json.Marshal(map[string]any{"http_response": map[string]any{"status": 200, "body": raw}})
			if err := json.Unmarshal(phase, &in.Phase); err != nil {
				t.Fatal(err)
			}
			var final struct {
				Results []map[string]string `json:"results"`
			}
			text, _ := run(in)["result"].(string)
			if err := json.Unmarshal([]byte(text), &final); err != nil || len(final.Results) != 1 || len(final.Results[0]) != 3 || final.Results[0]["snippet"] == "" {
				t.Fatalf("a result has title, url and snippet, not %s", text)
			}
		})
	}
	if _, err := parse("brave", []byte(`{"error":"secret error text"}`), 5); err == nil || strings.Contains(err.Error(), "secret") {
		t.Fatal("raw provider error exposed")
	}
	if _, err := parse("exa", []byte(`not-json`), 5); err == nil {
		t.Fatal("invalid provider reply succeeded")
	}
}
