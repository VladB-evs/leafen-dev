package app

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// A 2022-06-28 database's writes as 2025-09-03 makes them
// (notion_api_database_version.go): its properties are its data source's,
// made as the new database's initial_data_source and changed through the
// source; a relation names the database it relates to, which is that
// database's one data source.

// create makes the database with its properties as its first data source's,
// and answers it as its source.
func (door *notionDatabaseVersionDoor) create() error {
	fields, ok := door.body()
	if !ok {
		return door.pass()
	}
	properties, given := notionRawFieldValue(fields, "properties")
	if !given {
		// Notion's refuses a database without properties at this version
		// (seen 2026-11-29), once the token is known.
		if _, known, err := notionPublicAPIBearerFromRequest(door.event); err != nil || !known {
			return door.pass()
		}
		return notionValidationRefused(door.event, notionFaultsMessage("body", []notionFault{{
			path: []string{"body", "properties"}, expect: []string{"defined"}, shown: "undefined",
		}}))
	}
	properties, ok, err := door.relations(properties)
	if !ok {
		return err
	}
	fields = notionRawFieldsWithout(fields, "properties", "initial_data_source")
	if parent, given := notionRawFieldValue(fields, "parent"); given {
		fields = notionRawFieldsSet(fields, "parent", notionTypedParent(parent))
	}
	fields = append(fields, notionRawField{key: "initial_data_source", value: notionRawObjectBytes([]notionRawField{
		{key: "properties", value: properties},
	})})
	made := door.call(http.MethodPost, notionAPIDatabasesPath, "", notionRawObjectBytes(fields))
	value := made.value()
	if made.status != http.StatusOK || value == nil {
		return door.answer(made, notionDatabaseVersionWriteRefusal(value))
	}
	sources, _ := value["data_sources"].([]any)
	if len(sources) != 1 {
		return door.answer(made, nil)
	}
	first, _ := sources[0].(map[string]any)
	sourceID, _ := first["id"].(string)
	return door.source(sourceID)
}

// update changes the database's properties through its data source and the
// rest through the database, then answers it as its source. The properties go
// first, as their changes are the ones most often refused, so a refused
// change leaves the rest untouched as Notion's does (seen 2026-11-29: a
// title beside a refused property wasn't applied) — but a database taken
// out of the trash is taken out first, as its source takes no change before.
func (door *notionDatabaseVersionDoor) update(id string) error {
	fields, ok := door.body()
	if !ok {
		return door.pass()
	}
	sourceID, ok, err := door.database(id, door.event.Request.URL.RawQuery)
	if !ok {
		return err
	}
	properties, given := notionRawFieldValue(fields, "properties")
	rest := notionRawFieldsWithout(fields, "properties")
	changeProperties := func() (notionVersionAnswer, bool, error) {
		changed, ok, err := door.relations(properties)
		if !ok {
			return notionVersionAnswer{}, false, err
		}
		answer := door.call(http.MethodPatch, notionAPIDataSourcesPath+"/"+url.PathEscape(sourceID), "",
			notionRawObjectBytes([]notionRawField{{key: "properties", value: changed}}))
		if answer.status != http.StatusOK {
			return answer, false, door.answer(answer, notionDatabaseVersionWriteRefusal(answer.value()))
		}
		return answer, true, nil
	}
	changeRest := func() (bool, error) {
		answer := door.call(http.MethodPatch, notionAPIDatabasesPath+"/"+url.PathEscape(id), "", notionRawObjectBytes(rest))
		if answer.status != http.StatusOK {
			return false, door.answer(answer, notionDatabaseVersionWriteRefusal(answer.value()))
		}
		return true, nil
	}
	if !given {
		if ok, err := changeRest(); !ok {
			return err
		}
		return door.source(sourceID)
	}
	restoring := notionRawFieldsRestore(rest)
	if restoring {
		if ok, err := changeRest(); !ok {
			return err
		}
	}
	answer, ok, err := changeProperties()
	if !ok {
		return err
	}
	if len(rest) == 0 {
		return door.answer(answer, nil)
	}
	if !restoring {
		if ok, err := changeRest(); !ok {
			return err
		}
	}
	return door.source(sourceID)
}

// notionTypedParent names a parent's type by the key it gives, as Notion's
// takes a database's parent without its type at this version (seen
// 2026-11-29: {"page_id": …} made the database; at 2025-09-03 the type must
// be given).
func notionTypedParent(parent json.RawMessage) json.RawMessage {
	fields, ok := notionRawObject(parent)
	if !ok {
		return parent
	}
	if _, typed := notionRawFieldValue(fields, "type"); typed {
		return parent
	}
	for _, kind := range []string{"page_id", "database_id", "block_id", "workspace"} {
		if _, given := notionRawFieldValue(fields, kind); given {
			named, _ := json.Marshal(kind)
			return notionRawObjectBytes(append([]notionRawField{{key: "type", value: named}}, fields...))
		}
	}
	return parent
}

// notionRawFieldsRestore reports whether an update takes its database out
// of the trash.
func notionRawFieldsRestore(fields []notionRawField) bool {
	for _, field := range fields {
		if field.key == "in_trash" || field.key == "archived" {
			if string(field.value) == "false" {
				return true
			}
		}
	}
	return false
}

// relations names each relation's database by its one data source; a
// database not reached, or of more than one source, is answered (false).
func (door *notionDatabaseVersionDoor) relations(properties json.RawMessage) (json.RawMessage, bool, error) {
	fields, ok := notionRawObject(properties)
	if !ok {
		return properties, true, nil
	}
	changed := false
	for index, field := range fields {
		property := map[string]json.RawMessage{}
		relation := map[string]json.RawMessage{}
		databaseID := ""
		if json.Unmarshal(field.value, &property) != nil || json.Unmarshal(property["relation"], &relation) != nil ||
			json.Unmarshal(relation["database_id"], &databaseID) != nil || strings.TrimSpace(databaseID) == "" {
			continue
		}
		if _, named := relation["data_source_id"]; named {
			continue
		}
		sourceID, ok, err := door.database(databaseID, "")
		if !ok {
			return nil, false, err
		}
		delete(relation, "database_id")
		relation["data_source_id"], _ = json.Marshal(sourceID)
		property["relation"], _ = json.Marshal(relation)
		fields[index].value, _ = json.Marshal(property)
		changed = true
	}
	if !changed {
		return properties, true, nil
	}
	return notionRawObjectBytes(fields), true, nil
}

// notionDatabaseVersionWriteRefusal names a refusal's places as the request
// gave them: its properties where the request put them, and a relation's
// database where it names one.
func notionDatabaseVersionWriteRefusal(value map[string]any) map[string]any {
	if value == nil || value["object"] != "error" {
		return nil
	}
	message, _ := value["message"].(string)
	message = strings.ReplaceAll(message, "body.initial_data_source.properties", "body.properties")
	message = strings.ReplaceAll(message, "relation.data_source_id", "relation.database_id")
	value["message"] = message
	notionDatabaseVersionValue(value)
	return value
}

// search finds databases for the object filter "database" (or
// "data_source", as Notion's takes it at this version), each its one data
// source; a database of more than one is left out, as Notion's leaves it
// (seen 2026-11-29).
func (door *notionDatabaseVersionDoor) search() error {
	fields, ok := door.body()
	if !ok {
		return door.pass()
	}
	if raw, given := notionRawFieldValue(fields, "filter"); given {
		filter := map[string]json.RawMessage{}
		kind := ""
		if json.Unmarshal(raw, &filter) == nil && json.Unmarshal(filter["value"], &kind) == nil &&
			(kind == "database" || kind == "data_source") {
			filter["value"], _ = json.Marshal("data_source")
			encoded, _ := json.Marshal(filter)
			fields = notionRawFieldsSet(fields, "filter", encoded)
		}
	}
	answer := door.call(http.MethodPost, notionAPISearchPath, door.event.Request.URL.RawQuery, notionRawObjectBytes(fields))
	value := answer.value()
	if answer.status != http.StatusOK || value == nil {
		return door.answer(answer, nil)
	}
	results, _ := value["results"].([]any)
	kept := make([]any, 0, len(results))
	several := map[string]bool{}
	for _, result := range results {
		item, _ := result.(map[string]any)
		if item != nil && item["object"] == "data_source" {
			parent, _ := item["parent"].(map[string]any)
			databaseID, _ := parent["database_id"].(string)
			if _, seen := several[databaseID]; !seen {
				many, err := notionDatabaseOfSeveralSources(door.event.App, databaseID)
				if err != nil {
					return notionRequestNotCompleted(door.event, err)
				}
				several[databaseID] = many
			}
			if several[databaseID] {
				continue
			}
		}
		kept = append(kept, result)
	}
	value["results"] = kept
	notionDatabaseVersionValue(value)
	return door.answer(answer, value)
}

// notionDatabaseOfSeveralSources reports whether a database has more than
// one data source of its own (databaseOwnSourceCount).
func notionDatabaseOfSeveralSources(app core.App, databaseID string) (bool, error) {
	identity, err := resolveNotionObjectIdentity(app, notionObjectIdentityDatabase, databaseID)
	if errors.Is(err, errInvalidNotionObjectIdentity) || errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	count, err := databaseOwnSourceCount(app, identity.InternalID)
	return count > 1, err
}
