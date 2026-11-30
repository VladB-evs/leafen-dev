package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

// Notion's 2022-06-28 API version — the last before data sources, which the
// official SDKs before 2025 and many tools' Notion readers still send — knows
// a database as one table: the database holds its properties, is queried at
// /v1/databases/{id}/query, is a page's parent as database_id and is what
// search finds. Notion still takes it, so a request at it is served here
// through the 2025-09-03 requests that do the same, the database being its
// one data source (and each of those as the served version's,
// serveNotionAtSourceVersion), and the answer is put back in 2022-06-28's
// shapes (notion_api_database_version_shapes.go), as Notion's API answers
// them (seen 2026-11-29 on Notion, Notion-Version 2022-06-28):
//
//   - a database's object is its data source's with the database's ID and
//     parent: the properties, the source's title (an unnamed one's is []),
//     who made it and when; no data_sources, is_locked or
//     show_data_source_title;
//   - a query is the data source's, a list of type page_or_database;
//   - a page's parent in a database is {"type": "database_id"} alone;
//   - a database is made with properties beside its title (properties left
//     out are refused; its parent's type may be), changes them in the same
//     update as its title, and a relation names the database it relates to
//     by database_id;
//   - search's object filter "database" finds databases, and so does
//     "data_source";
//   - a database of more than one data source can't be shown: reading,
//     querying, changing it, putting a page in it or relating to it is
//     refused with its sources' IDs (notionSeveralSourcesRefused), and search
//     leaves it out;
//   - the data source endpoints are addresses it doesn't know.
//
// What changes nothing between the versions passes as it is, its answer
// renamed. The extra requests a database's take count as the one request
// they answer (notionVersionFollowUp).
const notionDatabaseAPIVersion = "2022-06-28"

// notionVersionFollowUpKey marks a request the door makes after the first
// one for the same request.
type notionVersionFollowUpKey struct{}

// notionVersionFollowUp reports whether a request is one the version door
// made for a request already counted.
func notionVersionFollowUp(request *http.Request) bool {
	followUp, _ := request.Context().Value(notionVersionFollowUpKey{}).(bool)
	return followUp
}

// notionDatabaseVersionDoor serves one request at 2022-06-28 through the
// 2025-09-03 requests it takes.
type notionDatabaseVersionDoor struct {
	event *core.RequestEvent
	// serve is the 2025-09-03 door.
	serve func() error
	calls int
}

// notionVersionAnswer is one recorded answer of the 2025-09-03 door.
type notionVersionAnswer struct {
	status int
	header http.Header
	body   []byte
	err    error
	wrote  bool
}

// value is the answer read as JSON, numbers as written.
func (answer notionVersionAnswer) value() map[string]any {
	decoder := json.NewDecoder(bytes.NewReader(answer.body))
	decoder.UseNumber()
	value := map[string]any{}
	if !notionJSONContent(answer.header.Get("Content-Type")) || decoder.Decode(&value) != nil {
		return nil
	}
	return value
}

func serveNotionAtDatabaseVersion(event *core.RequestEvent, serve func() error) error {
	// What answers in this version's own words knows it was asked at it,
	// the door's own requests too (notionAskedAtDatabaseVersion).
	event.Request = event.Request.WithContext(context.WithValue(event.Request.Context(), notionDatabaseVersionAskedKey{}, true))
	door := &notionDatabaseVersionDoor{event: event, serve: serve}
	path, method := event.Request.URL.Path, event.Request.Method
	if path == notionAPIDataSourcesPath || strings.HasPrefix(path, notionAPIDataSourcesPath+"/") {
		return notionCompatibilityError(event, http.StatusBadRequest, notionErrorInvalidRequestURL, notionInvalidRequestURLMessage)
	}
	if path == notionAPIDatabasesPath && method == http.MethodPost {
		return door.create()
	}
	if path == notionAPISearchPath && method == http.MethodPost {
		return door.search()
	}
	if rest, ok := strings.CutPrefix(path, notionAPIDatabasesPath+"/"); ok && rest != "" {
		if id, query := strings.CutSuffix(rest, "/query"); query && id != "" && !strings.Contains(id, "/") && method == http.MethodPost {
			return door.query(id)
		}
		if !strings.Contains(rest, "/") {
			switch method {
			case http.MethodGet:
				return door.retrieve(rest)
			case http.MethodPatch:
				return door.update(rest)
			}
		}
	}
	return door.pass()
}

// pass serves the request as it is at 2025-09-03, its answer renamed.
func (door *notionDatabaseVersionDoor) pass() error {
	door.event.Request.Header.Set("Notion-Version", notionPreviousAPIVersion)
	return door.answer(door.record(), nil)
}

// record runs the 2025-09-03 door on the event's request and keeps its
// answer.
func (door *notionDatabaseVersionDoor) record() notionVersionAnswer {
	original := door.event.Response
	recorder := &notionVersionRecorder{header: http.Header{}, status: http.StatusOK}
	door.event.Response = recorder
	err := door.serve()
	door.event.Response = original
	door.calls++
	return notionVersionAnswer{
		status: recorder.status, header: recorder.header, body: recorder.body.Bytes(), err: err, wrote: recorder.wrote,
	}
}

// call makes a 2025-09-03 request in the request's place — with its token,
// what it carries and its writer's name (the event's request as the last
// call left it) — and keeps its answer.
func (door *notionDatabaseVersionDoor) call(method, path, rawQuery string, body []byte) notionVersionAnswer {
	base := door.event.Request
	ctx := base.Context()
	if door.calls > 0 {
		ctx = context.WithValue(ctx, notionVersionFollowUpKey{}, true)
	}
	request := base.Clone(ctx)
	request.Method = method
	address := *base.URL
	address.Path, address.RawPath, address.RawQuery = path, "", rawQuery
	request.URL = &address
	request.RequestURI = address.RequestURI()
	request.Header.Set("Notion-Version", notionPreviousAPIVersion)
	if body == nil {
		request.Body, request.ContentLength = http.NoBody, 0
		request.Header.Del("Content-Length")
		request.Header.Del("Content-Type")
	} else {
		request.Body, request.ContentLength = io.NopCloser(bytes.NewReader(body)), int64(len(body))
		request.Header.Set("Content-Length", strconv.Itoa(len(body)))
		request.Header.Set("Content-Type", "application/json")
	}
	// What an earlier request noted of its own body and asked object isn't
	// this one's.
	door.event.Set(notionBodyTakesOtherKeys, false)
	door.event.Set(notionRequestBodyKey, nil)
	door.event.Set(notionAskedObjectKey, notionAskedObject{})
	door.event.Request = request
	return door.record()
}

// answer writes a recorded answer in 2022-06-28's shapes; a JSON answer
// already put so is given as value.
func (door *notionDatabaseVersionDoor) answer(answer notionVersionAnswer, value map[string]any) error {
	if !answer.wrote {
		return answer.err
	}
	body := answer.body
	if value != nil {
		if encoded, ok := notionEncodeAnswer(value); ok {
			body = encoded
		}
	} else if notionJSONContent(answer.header.Get("Content-Type")) {
		body = notionDatabaseVersionAnswerBody(body)
	}
	response := door.event.Response
	for key, values := range answer.header {
		response.Header()[key] = values
	}
	response.Header().Set("Content-Length", strconv.Itoa(len(body)))
	response.WriteHeader(answer.status)
	_, _ = response.Write(body)
	return answer.err
}

// body reads the request's JSON object, its keys in order; false when it
// isn't one (or is too large to read here), and the request then passes as
// it is.
func (door *notionDatabaseVersionDoor) body() ([]notionRawField, bool) {
	request := door.event.Request
	if request.Body == nil || request.Body == http.NoBody {
		return []notionRawField{}, true
	}
	if kind := request.Header.Get("Content-Type"); kind != "" && !notionJSONContent(kind) {
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(request.Body, notionPreviousVersionBodyLimit+1))
	if err != nil || len(raw) > notionPreviousVersionBodyLimit {
		request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(raw), request.Body))
		return nil, false
	}
	request.Body = io.NopCloser(bytes.NewReader(raw))
	if len(bytes.TrimSpace(raw)) == 0 {
		return []notionRawField{}, true
	}
	return notionRawObject(raw)
}

// database reads the database a request names at 2025-09-03 (with the
// request's own query for a request to the database itself) and gives its
// one data source's ID; a database not reached, or one that can't be shown
// at 2022-06-28, is answered here (false).
func (door *notionDatabaseVersionDoor) database(id, rawQuery string) (string, bool, error) {
	answer := door.call(http.MethodGet, notionAPIDatabasesPath+"/"+url.PathEscape(id), rawQuery, nil)
	value := answer.value()
	if answer.status != http.StatusOK || value == nil {
		return "", false, door.answer(answer, nil)
	}
	sources, _ := value["data_sources"].([]any)
	ids := make([]string, 0, len(sources))
	for _, source := range sources {
		if item, ok := source.(map[string]any); ok {
			if sourceID, ok := item["id"].(string); ok {
				ids = append(ids, sourceID)
			}
		}
	}
	databaseID, _ := value["id"].(string)
	switch {
	case len(ids) > 1:
		return "", false, notionSeveralSourcesRefused(door.event, databaseID, ids)
	case len(ids) == 0:
		return "", false, notionValidationRefused(door.event, notionLinkedDatabaseAtDatabaseVersion)
	}
	return ids[0], true, nil
}

// notionLinkedDatabaseAtDatabaseVersion refuses a linked database, which
// shows another database's data source and has none of its own to be at
// 2022-06-28.
const notionLinkedDatabaseAtDatabaseVersion = "This database shows another database's data source and has no properties " +
	"of its own at this API version: read the database it shows, or use Notion-Version " + notionPreviousAPIVersion + "."

// source reads a data source and answers it as its database.
func (door *notionDatabaseVersionDoor) source(sourceID string) error {
	return door.answer(door.call(http.MethodGet, notionAPIDataSourcesPath+"/"+url.PathEscape(sourceID), "", nil), nil)
}

func (door *notionDatabaseVersionDoor) retrieve(id string) error {
	sourceID, ok, err := door.database(id, door.event.Request.URL.RawQuery)
	if !ok {
		return err
	}
	return door.source(sourceID)
}

// query queries the database's data source, with the request's own body and
// its filter_properties.
func (door *notionDatabaseVersionDoor) query(id string) error {
	raw, ok := door.rawBody()
	if !ok {
		return door.pass()
	}
	rawQuery := door.event.Request.URL.RawQuery
	sourceID, ok, err := door.database(id, "")
	if !ok {
		return err
	}
	path := notionAPIDataSourcesPath + "/" + url.PathEscape(sourceID) + "/query"
	return door.answer(door.call(http.MethodPost, path, rawQuery, raw), nil)
}

// rawBody reads the request's body as it is, for a request that carries it
// on unchanged.
func (door *notionDatabaseVersionDoor) rawBody() ([]byte, bool) {
	request := door.event.Request
	if request.Body == nil || request.Body == http.NoBody {
		return []byte{}, true
	}
	raw, err := io.ReadAll(io.LimitReader(request.Body, notionPreviousVersionBodyLimit+1))
	if err != nil || len(raw) > notionPreviousVersionBodyLimit {
		request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(raw), request.Body))
		return nil, false
	}
	request.Body = io.NopCloser(bytes.NewReader(raw))
	return raw, true
}
