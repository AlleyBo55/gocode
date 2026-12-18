package models

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestPropertyHelpers(t *testing.T) {
	if got, want := StringProperty("City name"), (SchemaProperty{Type: "string", Description: "City name"}); got != want {
		t.Errorf("StringProperty = %+v, want %+v", got, want)
	}
	if got, want := IntegerProperty("Max matches"), (SchemaProperty{Type: "integer", Description: "Max matches"}); got != want {
		t.Errorf("IntegerProperty = %+v, want %+v", got, want)
	}
	if got, want := Property("boolean", "Flag"), (SchemaProperty{Type: "boolean", Description: "Flag"}); got != want {
		t.Errorf("Property = %+v, want %+v", got, want)
	}
}

func TestObjectSchemaWithRequired(t *testing.T) {
	got := ObjectSchema(map[string]SchemaProperty{
		"city": StringProperty("City name"),
	}, "city")
	want := InputSchema{
		Type:       "object",
		Properties: map[string]SchemaProperty{"city": {Type: "string", Description: "City name"}},
		Required:   []string{"city"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ObjectSchema = %+v, want %+v", got, want)
	}
}

func TestObjectSchemaWithoutRequiredKeepsNil(t *testing.T) {
	got := ObjectSchema(map[string]SchemaProperty{
		"path": StringProperty("Root path to scan"),
	})
	if got.Type != "object" {
		t.Errorf("Type = %q, want object", got.Type)
	}
	if got.Required != nil {
		t.Errorf("Required = %v, want nil so it marshals as omitted", got.Required)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"object","properties":{"path":{"type":"string","description":"Root path to scan"}}}`
	if string(data) != want {
		t.Errorf("marshaled = %s, want %s", data, want)
	}
}

func TestNewInputSchemaPreservesType(t *testing.T) {
	got := NewInputSchema("array", nil, []string{"items"})
	if got.Type != "array" || got.Properties != nil || !reflect.DeepEqual(got.Required, []string{"items"}) {
		t.Errorf("NewInputSchema = %+v, want type array, nil properties, required [items]", got)
	}
}

// The raw form must be the same JSON document as the hand-written strings it
// replaces, including the empty-properties object for no-argument tools.
func TestRawMatchesHandWrittenSchemas(t *testing.T) {
	cases := []struct {
		name   string
		schema InputSchema
		raw    string
	}{
		{
			name:   "weather",
			schema: ObjectSchema(map[string]SchemaProperty{"city": StringProperty("City name")}, "city"),
			raw:    `{"type":"object","properties":{"city":{"type":"string","description":"City name"}},"required":["city"]}`,
		},
		{
			name: "send message",
			schema: ObjectSchema(map[string]SchemaProperty{
				"to":      StringProperty("Name of the target agent"),
				"message": StringProperty("The message"),
			}, "to", "message"),
			raw: `{"type":"object","properties":{"to":{"type":"string","description":"Name of the target agent"},"message":{"type":"string","description":"The message"}},"required":["to","message"]}`,
		},
		{
			name:   "no arguments",
			schema: ObjectSchema(map[string]SchemaProperty{}),
			raw:    `{"type":"object","properties":{}}`,
		},
		{
			name:   "nil properties",
			schema: ObjectSchema(nil),
			raw:    `{"type":"object","properties":{}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var got, want interface{}
			if err := json.Unmarshal(tc.schema.Raw(), &got); err != nil {
				t.Fatalf("Raw() is not valid JSON: %v", err)
			}
			if err := json.Unmarshal([]byte(tc.raw), &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Raw() = %s, want same document as %s", tc.schema.Raw(), tc.raw)
			}
		})
	}
}

func TestRawExactBytes(t *testing.T) {
	if got, want := string(ObjectSchema(map[string]SchemaProperty{}).Raw()), `{"type":"object","properties":{}}`; got != want {
		t.Errorf("empty Raw() = %s, want %s", got, want)
	}
	got := string(ObjectSchema(map[string]SchemaProperty{
		"city": StringProperty("City name"),
	}, "city").Raw())
	want := `{"type":"object","properties":{"city":{"type":"string","description":"City name"}},"required":["city"]}`
	if got != want {
		t.Errorf("Raw() = %s, want %s", got, want)
	}
}
