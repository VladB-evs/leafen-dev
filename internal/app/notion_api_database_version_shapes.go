package app

import (
	"bytes"
	"encoding/json"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// 2022-06-28's shapes of a 2025-09-03 answer (notion_api_database_version.go):
// a data source is its database — the database's ID, the database's parent,
// no database_parent — a page in one has the database for its parent, and a
// list of pages and data sources is one of pages and databases.

// notionDatabaseVersionAnswerBody puts a JSON answer in 2022-06-28's shapes.
func notionDatabaseVersionAnswerBody(body []byte) []byte {
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil || !notionDatabaseVersionValue(value) {
		return body
	}
	if encoded, ok := notionEncodeAnswer(value); ok {
		return encoded
	}
	return body
}

// notionDatabaseVersionValue puts a value read from an answer in
// 2022-06-28's shapes, and reports whether it changed.
func notionDatabaseVersionValue(value any) bool {
	changed := false
	switch typed := value.(type) {
	case map[string]any:
		for _, child := range typed {
			if notionDatabaseVersionValue(child) {
				changed = true
			}
		}
		if typed["object"] == "data_source" {
			parent, _ := typed["parent"].(map[string]any)
			if databaseID, ok := parent["database_id"].(string); ok {
				typed["object"], typed["id"] = "database", databaseID
				typed["parent"] = typed["database_parent"]
				delete(typed, "database_parent")
				changed = true
			}
		}
		if parent, ok := typed["parent"].(map[string]any); ok && parent["type"] == "data_source_id" {
			if databaseID, ok := parent["database_id"].(string); ok {
				typed["parent"] = map[string]any{"type": "database_id", "database_id": databaseID}
				changed = true
			}
		}
		if typed["object"] == "list" && typed["type"] == "page_or_data_source" {
			typed["type"] = "page_or_database"
			typed["page_or_database"] = typed["page_or_data_source"]
			delete(typed, "page_or_data_source")
			changed = true
		}
	case []any:
		for _, child := range typed {
			if notionDatabaseVersionValue(child) {
				changed = true
			}
		}
	}
	return changed
}

// notionEncodeAnswer writes a value as an answer's JSON.
func notionEncodeAnswer(value any) ([]byte, bool) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	if encoder.Encode(value) != nil {
		return nil, false
	}
	return bytes.TrimRight(out.Bytes(), "\n"), true
}

// notionSeveralSourcesWords refuses a database of more than one data source
// at a version that knows a database as one (2022-06-28, and a page given
// such a database as its parent at any version).
const notionSeveralSourcesWords = "This API version can't work with a database of more than one data source."

// notionSeveralSourcesRefused refuses a database of more than one data
// source with the IDs of its sources and the first version that reads them,
// as Notion's does (seen 2026-11-29, Notion-Version 2022-06-28, 2025-09-03
// and 2026-03-11 alike).
func notionSeveralSourcesRefused(event *core.RequestEvent, databaseID string, sourceIDs []string) error {
	return notionCompatibilityErrorWithData(event, http.StatusBadRequest, notionErrorValidation, notionSeveralSourcesWords,
		map[string]any{
			"error_type":            "multiple_data_sources_for_database",
			"database_id":           databaseID,
			"child_data_source_ids": sourceIDs,
			"minimum_api_version":   notionPreviousAPIVersion,
		}, nil)
}

// notionRawField is one key of a JSON object and its value as written.
type notionRawField struct {
	key   string
	value json.RawMessage
}

// notionRawObject reads a JSON object's keys and values in the order they
// are written; false for anything else.
func notionRawObject(raw []byte) ([]notionRawField, bool) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, false
	}
	fields := []notionRawField{}
	for decoder.More() {
		token, err := decoder.Token()
		key, isKey := token.(string)
		if err != nil || !isKey {
			return nil, false
		}
		var value json.RawMessage
		if decoder.Decode(&value) != nil {
			return nil, false
		}
		fields = append(fields, notionRawField{key: key, value: value})
	}
	if token, err := decoder.Token(); err != nil || token != json.Delim('}') {
		return nil, false
	}
	if _, err := decoder.Token(); err == nil {
		return nil, false
	}
	return fields, true
}

// notionRawObjectBytes writes an object's fields in their order.
func notionRawObjectBytes(fields []notionRawField) []byte {
	var out bytes.Buffer
	out.WriteByte('{')
	for index, field := range fields {
		if index > 0 {
			out.WriteByte(',')
		}
		key, _ := json.Marshal(field.key)
		out.Write(key)
		out.WriteByte(':')
		out.Write(field.value)
	}
	out.WriteByte('}')
	return out.Bytes()
}

// notionRawFieldValue is a field's value, the last written of its key.
func notionRawFieldValue(fields []notionRawField, key string) (json.RawMessage, bool) {
	for index := len(fields) - 1; index >= 0; index-- {
		if fields[index].key == key {
			return fields[index].value, true
		}
	}
	return nil, false
}

// notionRawFieldsWithout is the fields but those of the keys.
func notionRawFieldsWithout(fields []notionRawField, keys ...string) []notionRawField {
	kept := make([]notionRawField, 0, len(fields))
	for _, field := range fields {
		if !containsString(keys, field.key) {
			kept = append(kept, field)
		}
	}
	return kept
}

// notionRawFieldsSet gives a key a value where it is written.
func notionRawFieldsSet(fields []notionRawField, key string, value json.RawMessage) []notionRawField {
	for index := range fields {
		if fields[index].key == key {
			fields[index].value = value
		}
	}
	return fields
}
