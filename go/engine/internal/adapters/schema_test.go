package adapters

import (
	"reflect"
	"testing"
)

// A structured reply is tidied before it is judged: a markdown fence and the
// words around the JSON object go; a reply with no object stays as it is.
func TestJSONObject(t *testing.T) {
	for in, want := range map[string]string{
		`{"a":"b"}`:                          `{"a":"b"}`,
		"  {\"a\":\"b\"}\n":                  `{"a":"b"}`,
		"```json\n{\"a\":\"b\"}\n```":        `{"a":"b"}`,
		"```\n{\"a\":{\"c\":\"d\"}}\n```":    `{"a":{"c":"d"}}`,
		"Sure! Here it is: {\"a\":\"b\"} :)": `{"a":"b"}`,
		"no object here":                     "no object here",
		"":                                   "",
	} {
		if got := JSONObject(in); got != want {
			t.Errorf("JSONObject(%q) = %q, want %q", in, got, want)
		}
	}
}

// A reply that says all the schema asks for is taken, whatever a provider
// without a strict mode did to it: what the schema does not have is left out,
// and a number or a boolean is its text. One that lacks something, or holds
// something else in its place, is refused.
func TestSchemaCheck(t *testing.T) {
	text := map[string]any{"type": "string"}
	object := func(properties map[string]any, required ...string) map[string]any {
		return map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false}
	}
	plain := Schema{Name: "outline", Body: object(map[string]any{"outline": text}, "outline")}
	status := Schema{Name: "outline", Body: object(map[string]any{
		"outline": text, "status": object(map[string]any{"Health": text}, "Health"),
	}, "outline", "status")}

	for name, tc := range map[string]struct {
		schema Schema
		reply  string
		want   map[string]any // nil: refused
	}{
		"a status the game does not have": {plain, `{"outline":"On.","status":{"Health":"100"}}`, map[string]any{"outline": "On."}},
		"an invented status field": {status, `{"outline":"On.","status":{"Health":"fine","Mood":"glad"}}`,
			map[string]any{"outline": "On.", "status": map[string]any{"Health": "fine"}}},
		"a number": {status, `{"outline":"On.","status":{"Health":90}}`,
			map[string]any{"outline": "On.", "status": map[string]any{"Health": "90"}}},
		"a boolean": {status, `{"outline":"On.","status":{"Health":true}}`,
			map[string]any{"outline": "On.", "status": map[string]any{"Health": "true"}}},
		"a missing field":          {status, `{"outline":"On.","status":{}}`, nil},
		"null":                     {status, `{"outline":"On.","status":{"Health":null}}`, nil},
		"a list for a text":        {plain, `{"outline":["On."]}`, nil},
		"a text for an object":     {status, `{"outline":"On.","status":"fine"}`, nil},
		"JSON cut short":           {plain, `{"outline":"O`, nil},
		"something after the JSON": {plain, `{"outline":"On."} {}`, nil},
		"nothing":                  {plain, "", nil},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := tc.schema.Check(tc.reply)
			if (err != nil) != (tc.want == nil) {
				t.Fatalf("got %v, %v", got, err)
			}
			if tc.want != nil && !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
