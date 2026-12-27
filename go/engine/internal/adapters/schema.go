package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Schema is the shape a structured reply takes: a JSON Schema in the
// providers' strict mode, every property required and none other allowed.
type Schema struct {
	// Name labels the format for the provider.
	Name string
	Body map[string]any
}

// ErrBadReply is a reply the provider finished but that cannot be used: a
// refusal, one cut short, or one that does not parse against its schema. It
// is never kept, so the same turn may be made again.
var ErrBadReply = errors.New("the reply cannot be used")

// The bad replies a provider reports itself.
var (
	ErrRefused   = fmt.Errorf("the model refused: %w", ErrBadReply)
	ErrTruncated = fmt.Errorf("the reply was cut short: %w", ErrBadReply)
)

// BadReply marks why a reply cannot be used.
func BadReply(call, why string) error {
	return fmt.Errorf("%s: %s: %w", call, why, ErrBadReply)
}

// JSONObject tidies a reply that should be a JSON object: a markdown fence
// around it and any text before or after it go. A reply with no object comes
// back as it is, for the schema to refuse.
func JSONObject(reply string) string {
	text := strings.TrimSpace(reply)
	if fenced, ok := strings.CutPrefix(text, "```"); ok {
		// The opening fence's line, such as ```json, goes with it.
		if _, rest, found := strings.Cut(fenced, "\n"); found {
			text = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest), "```"))
		}
	}
	first, last := strings.Index(text, "{"), strings.LastIndex(text, "}")
	if first < 0 || last < first {
		return text
	}
	return text[first : last+1]
}

// Has reports whether the schema's object has a property of this name.
func (s Schema) Has(name string) bool {
	properties, _ := s.Body["properties"].(map[string]any)
	_, has := properties[name]
	return has
}

// Check reads a reply against the schema and returns its fields; an error
// says where it does not fit. It knows the strict subset of JSON Schema the
// engine asks for: strings and objects, required properties, and none other
// allowed.
//
// A provider without a strict mode, as the Realtime API is, adds a property
// or writes a number where a string belongs, though the reply says all it
// should. Neither costs the reply: a property the schema does not allow is
// left out of the fields, and a number or a boolean is taken as its text.
func (s Schema) Check(reply string) (map[string]any, error) {
	// Checked whole first: a decoder would take a reply with more after it.
	if !json.Valid([]byte(reply)) {
		return nil, fmt.Errorf("not JSON: %w", json.Unmarshal([]byte(reply), new(any)))
	}
	decoder := json.NewDecoder(strings.NewReader(reply))
	// A number keeps the digits it was written with.
	decoder.UseNumber()
	var v any
	if err := decoder.Decode(&v); err != nil {
		return nil, fmt.Errorf("not JSON: %w", err)
	}
	fitted, err := conform(s.Body, v, "reply")
	if err != nil {
		return nil, err
	}
	fields, _ := fitted.(map[string]any)
	return fields, nil
}

// conform fits a value to its schema, and says where it cannot.
func conform(schema map[string]any, v any, at string) (any, error) {
	switch schema["type"] {
	case "string":
		switch value := v.(type) {
		case string:
			return value, nil
		case json.Number:
			return value.String(), nil
		case bool:
			return strconv.FormatBool(value), nil
		}
		return nil, fmt.Errorf("%s: want a string", at)
	case "object":
		object, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("%s: want an object", at)
		}
		properties, _ := schema["properties"].(map[string]any)
		for _, name := range names(schema["required"]) {
			if _, has := object[name]; !has {
				return nil, fmt.Errorf("%s: %s is missing", at, name)
			}
		}
		fitted := make(map[string]any, len(object))
		for name, value := range object {
			property, known := properties[name].(map[string]any)
			if !known {
				if schema["additionalProperties"] != false {
					fitted[name] = value
				}
				continue
			}
			field, err := conform(property, value, at+"."+name)
			if err != nil {
				return nil, err
			}
			fitted[name] = field
		}
		return fitted, nil
	}
	return v, nil
}

// names reads a schema's list of names, built in Go or read from JSON.
func names(v any) []string {
	switch list := v.(type) {
	case []string:
		return list
	case []any:
		out := make([]string, 0, len(list))
		for _, item := range list {
			if s, ok := item.(string); ok {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}
