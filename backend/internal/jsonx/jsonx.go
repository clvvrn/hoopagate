package jsonx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

type Map struct {
	keys   []string
	values map[string]any
}

func NewMap() *Map {
	return &Map{values: map[string]any{}}
}

func (m *Map) Set(key string, value any) {
	if _, ok := m.values[key]; !ok {
		m.keys = append(m.keys, key)
	}

	m.values[key] = value
}

func (m *Map) Get(key string) (any, bool) {
	value, ok := m.values[key]

	return value, ok
}

func (m *Map) Keys() []string {
	return m.keys
}

func (m *Map) Len() int {
	return len(m.keys)
}

func (m *Map) MarshalJSON() ([]byte, error) {
	var buf bytes.Buffer

	buf.WriteByte('{')

	for i, key := range m.keys {
		if i > 0 {
			buf.WriteByte(',')
		}

		name, err := Marshal(key)
		if err != nil {
			return nil, err
		}

		value, err := Marshal(m.values[key])
		if err != nil {
			return nil, err
		}

		buf.Write(name)
		buf.WriteByte(':')
		buf.Write(value)
	}

	buf.WriteByte('}')

	return buf.Bytes(), nil
}

func Marshal(v any) ([]byte, error) {
	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(v); err != nil {
		return nil, err
	}

	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}

func Decode(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	value, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}

	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("после значения есть лишние данные")
	}

	return value, nil
}

func decodeValue(dec *json.Decoder) (any, error) {
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}

	switch token {
	case json.Delim('{'):
		return decodeObject(dec)
	case json.Delim('['):
		return decodeArray(dec)
	}

	return token, nil
}

func decodeObject(dec *json.Decoder) (any, error) {
	object := NewMap()

	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}

		value, err := decodeValue(dec)
		if err != nil {
			return nil, err
		}

		object.Set(key.(string), value)
	}

	_, err := dec.Token()

	return object, err
}

func decodeArray(dec *json.Decoder) (any, error) {
	array := []any{}

	for dec.More() {
		value, err := decodeValue(dec)
		if err != nil {
			return nil, err
		}

		array = append(array, value)
	}

	_, err := dec.Token()

	return array, err
}
