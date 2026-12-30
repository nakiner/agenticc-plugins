package main

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Query and Result are what agenticc's web_search tool sends and expects.
type Query struct {
	Query string `json:"query"`
	Limit int    `json:"limit,omitempty"`
}

type Result struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Host    string `json:"host"`
	Snippet string `json:"snippet"`
}

func (q Query) Normalize() (Query, error) {
	q.Query = strings.TrimSpace(q.Query)
	if q.Limit == 0 {
		q.Limit = 5
	}
	if q.Query == "" || !utf8.ValidString(q.Query) || utf8.RuneCountInString(q.Query) > 600 ||
		len(strings.Fields(q.Query)) > 75 || strings.ContainsRune(q.Query, 0) || q.Limit < 1 || q.Limit > 10 {
		return q, errors.New("web_search: query must be 1..600 characters/75 words; limit 1..10")
	}
	return q, nil
}
