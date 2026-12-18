package models

import "encoding/json"

// This file is the one place tool input schemas are built. Callers used to
// spell the same object schema out by hand in two dialects: struct literals
// (Type: "object", a Properties map of SchemaProperty literals, a Required
// slice) for MCP tool definitions, and hand-written raw JSON strings for
// LLM tool definitions. The two dialects had to agree by eye, and the raw
// copies could drift from the struct ones (or from each other) without any
// compiler noticing.

// Property returns a schema property of the given JSON Schema type.
func Property(propertyType, description string) SchemaProperty {
	return SchemaProperty{Type: propertyType, Description: description}
}

// StringProperty returns a string schema property.
func StringProperty(description string) SchemaProperty {
	return Property("string", description)
}

// IntegerProperty returns an integer schema property.
func IntegerProperty(description string) SchemaProperty {
	return Property("integer", description)
}

// NewInputSchema returns an input schema of the given type. A nil required
// slice stays nil, so schemas without required properties marshal exactly
// as the hand-written literals did.
func NewInputSchema(schemaType string, properties map[string]SchemaProperty, required []string) InputSchema {
	return InputSchema{Type: schemaType, Properties: properties, Required: required}
}

// ObjectSchema returns an object input schema with the given properties and
// required property names. With no required names, Required stays nil.
func ObjectSchema(properties map[string]SchemaProperty, required ...string) InputSchema {
	return NewInputSchema("object", properties, required)
}

// Raw returns the schema as raw JSON, for LLM tool definitions that carry
// their input schema as a json.RawMessage. Unlike marshaling InputSchema
// directly, the properties object is always present, even when empty, so a
// no-argument tool still sends "properties":{} exactly as the hand-written
// raw schemas did; required is omitted when empty, also as before. Map keys
// marshal in sorted order, which is the same JSON document the hand-written
// strings spelled out.
func (s InputSchema) Raw() json.RawMessage {
	properties := s.Properties
	if properties == nil {
		properties = map[string]SchemaProperty{}
	}
	data, err := json.Marshal(struct {
		Type       string                    `json:"type"`
		Properties map[string]SchemaProperty `json:"properties"`
		Required   []string                  `json:"required,omitempty"`
	}{Type: s.Type, Properties: properties, Required: s.Required})
	if err != nil {
		// SchemaProperty and InputSchema hold only strings, maps and
		// slices of strings, so marshaling cannot fail.
		return nil
	}
	return data
}
