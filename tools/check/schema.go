package main

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

const schemaDepth = 64

var schemaTypes = []string{"null", "string", "boolean", "object", "array", "number", "integer"}

func isObjectSchema(raw jsontext.Value) bool {
	var root struct {
		Type jsontext.Value `json:"type"`
	}
	return json.Unmarshal(raw, &root) == nil && string(root.Type) == `"object"`
}

// checkSchema holds the parameters of a tool to the part of JSON Schema that agenticc
// checks a call with. A word it does not know is no error.
func checkSchema(raw jsontext.Value, depth int) error {
	kind := raw.Kind()
	switch {
	case depth > schemaDepth:
		return fmt.Errorf("it is nested deeper than %d", schemaDepth)
	case kind == jsontext.KindTrue || kind == jsontext.KindFalse:
		return nil
	case kind != jsontext.KindBeginObject:
		return errors.New("a schema is an object, true or false")
	}
	var fields map[string]jsontext.Value
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		if err := checkKeyword(name, fields[name], depth); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func checkKeyword(name string, value jsontext.Value, depth int) error {
	switch name {
	case "type", "required":
		list := []jsontext.Value{value}
		if name == "required" || value.Kind() != jsontext.KindString {
			if value.Kind() != jsontext.KindBeginArray || json.Unmarshal(value, &list) != nil {
				return errors.New("must be a list of texts")
			}
		}
		words := make([]string, len(list))
		for i, one := range list {
			if one.Kind() != jsontext.KindString || json.Unmarshal(one, &words[i]) != nil {
				return errors.New("must be a list of texts")
			}
		}
		if name == "type" && len(words) == 0 {
			return errors.New("must not be empty")
		}
		for i, word := range words {
			if name == "type" && !slices.Contains(schemaTypes, word) {
				return fmt.Errorf("%q is not one of %s", word, strings.Join(schemaTypes, ", "))
			}
			if slices.Contains(words[:i], word) {
				return fmt.Errorf("%q is there twice", word)
			}
		}
	case "minimum", "maximum", "exclusiveMinimum", "exclusiveMaximum":
		if value.Kind() != jsontext.KindNumber {
			return errors.New("must be a number")
		}
	case "minLength", "maxLength", "minItems", "maxItems":
		n, err := strconv.ParseFloat(string(value), 64)
		if value.Kind() != jsontext.KindNumber || err != nil || n < 0 || n != float64(int64(n)) {
			return errors.New("must be a whole number, 0 or more")
		}
	case "uniqueItems":
		if value.Kind() != jsontext.KindTrue && value.Kind() != jsontext.KindFalse {
			return errors.New("must be true or false")
		}
	case "$ref":
		var ref string
		if json.Unmarshal(value, &ref) != nil || ref != "" && ref[0] != '#' {
			return errors.New("must be a text that begins with #: a schema elsewhere is not read")
		}
	case "enum", "anyOf", "allOf", "oneOf":
		var list []jsontext.Value
		if value.Kind() != jsontext.KindBeginArray || json.Unmarshal(value, &list) != nil || len(list) == 0 {
			return errors.New("must be a list that is not empty")
		}
		for _, one := range list {
			if name == "enum" {
				break
			}
			if err := checkSchema(one, depth+1); err != nil {
				return err
			}
		}
	case "properties", "$defs", "definitions":
		var parts map[string]jsontext.Value
		if value.Kind() != jsontext.KindBeginObject || json.Unmarshal(value, &parts) != nil {
			return errors.New("must be an object")
		}
		for _, key := range slices.Sorted(maps.Keys(parts)) {
			if err := checkSchema(parts[key], depth+1); err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
		}
	case "items", "additionalProperties":
		if name == "items" && value.Kind() == jsontext.KindBeginArray {
			return nil
		}
		return checkSchema(value, depth+1)
	}
	return nil
}
