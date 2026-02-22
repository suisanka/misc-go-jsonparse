package json

import (
	"fmt"
	"sort"
	"strings"
)

type JSONType uint8

const (
	JSONTypeObject JSONType = iota
	JSONTypeArray
	JSONTypeString
	JSONTypeNumber
	JSONTypeBoolean
	JSONTypeNull
)

type JSONValue interface {
	TypeOf() JSONType
	String() string
}

type JSONObject map[string]JSONValue

func (o *JSONObject) TypeOf() JSONType {
	return JSONTypeObject
}
func (o *JSONObject) String() string {
	var sb strings.Builder
	sb.WriteString("{")

	keys := make([]string, 0, len(*o))
	for k := range *o {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for i, k := range keys {
		if i > 0 {
			sb.WriteString(", ")
		}
		v := (*o)[k]
		sb.WriteString(fmt.Sprintf("%q: %s", k, v.String()))
	}
	sb.WriteString("}")
	return sb.String()
}

type JSONArray []JSONValue

func (a *JSONArray) TypeOf() JSONType {
	return JSONTypeArray
}
func (a *JSONArray) String() string {
	var sb strings.Builder
	sb.WriteString("[")
	for i, v := range *a {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(v.String())
	}
	sb.WriteString("]")
	return sb.String()
}

type JSONString string

func (s *JSONString) TypeOf() JSONType {
	return JSONTypeString
}
func (s *JSONString) String() string {
	return fmt.Sprintf("%q", string(*s))
}

type JSONNumber float64

func (n *JSONNumber) TypeOf() JSONType {
	return JSONTypeNumber
}
func (n *JSONNumber) String() string {
	return fmt.Sprintf("%g", float64(*n))
}

type JSONBoolean bool

func (b *JSONBoolean) TypeOf() JSONType {
	return JSONTypeBoolean
}
func (b *JSONBoolean) String() string {
	return fmt.Sprintf("%t", bool(*b))
}

type JSONNull struct{}

func (n *JSONNull) TypeOf() JSONType {
	return JSONTypeNull
}
func (n *JSONNull) String() string {
	return "null"
}
