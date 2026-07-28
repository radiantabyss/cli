package support

import (
	"encoding/json"
	"fmt"
	"strings"
)

// OrderedMap is a string map that preserves insertion order, used for the
// lang/{lang}.json files so key order (and diffs) stay stable like PHP's
// associative arrays.
type OrderedMap struct {
	keys   []string
	values map[string]string
}

func NewOrderedMap() *OrderedMap {
	return &OrderedMap{values: map[string]string{}}
}

func (o *OrderedMap) Has(key string) bool {
	_, ok := o.values[key]
	return ok
}

func (o *OrderedMap) Get(key string) string {
	return o.values[key]
}

func (o *OrderedMap) Set(key, value string) {
	if !o.Has(key) {
		o.keys = append(o.keys, key)
	}

	o.values[key] = value
}

func (o *OrderedMap) Keys() []string {
	return o.keys
}

func (o *OrderedMap) Len() int {
	return len(o.keys)
}

// ParseOrderedJSON parses a flat JSON object of strings, preserving key
// order. Returns an empty map on any failure (like json_decode returning null).
func ParseOrderedJSON(str string) *OrderedMap {
	o := NewOrderedMap()

	dec := json.NewDecoder(strings.NewReader(str))

	t, err := dec.Token()
	if err != nil || t != json.Delim('{') {
		return NewOrderedMap()
	}

	for dec.More() {
		keyToken, err := dec.Token()
		if err != nil {
			return NewOrderedMap()
		}

		key, ok := keyToken.(string)
		if !ok {
			return NewOrderedMap()
		}

		var value string
		if err := dec.Decode(&value); err != nil {
			return NewOrderedMap()
		}

		o.Set(key, value)
	}

	return o
}

// PrettyJSON mirrors json_encode($x, JSON_PRETTY_PRINT|JSON_UNESCAPED_UNICODE):
// 4-space indent, forward slashes escaped, unicode left as-is, and "[]" for an
// empty map (PHP encodes an empty array, not an empty object).
func (o *OrderedMap) PrettyJSON() string {
	if o.Len() == 0 {
		return "[]"
	}

	var b strings.Builder
	b.WriteString("{\n")

	for i, key := range o.keys {
		b.WriteString("    ")
		b.WriteString(jsonString(key))
		b.WriteString(": ")
		b.WriteString(jsonString(o.values[key]))

		if i < len(o.keys)-1 {
			b.WriteString(",")
		}

		b.WriteString("\n")
	}

	b.WriteString("}")
	return b.String()
}

func jsonString(s string) string {
	var b strings.Builder
	b.WriteByte('"')

	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '/':
			b.WriteString(`\/`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				b.WriteString(fmt.Sprintf(`\u%04x`, r))
			} else {
				b.WriteRune(r)
			}
		}
	}

	b.WriteByte('"')
	return b.String()
}
