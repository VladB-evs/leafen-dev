package smoke

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"
	"time"
)

// What the walk through who may do what does as each person: make pages,
// write in them, keep a database and comments in them, share them, and
// put files in them.

// newPageAnswer asks to make a page in the realm's workspace, in a
// teamspace when one is named.
func (r *realm) newPageAnswer(t *testing.T, person accessPerson, title, teamspaceID string) accessAnswer {
	t.Helper()
	body := map[string]any{"requestId": accessRequestID("page"), "workspaceId": r.workspaceID, "title": title}
	if teamspaceID != "" {
		body["teamspaceId"] = teamspaceID
	}
	return r.site.call(t, person.token, http.MethodPost, "/pages", body)
}

// newPage makes a page and answers its id.
func (r *realm) newPage(t *testing.T, person accessPerson, title, teamspaceID string) string {
	t.Helper()
	var made pageAnswer
	r.newPageAnswer(t, person, title, teamspaceID).want(t, person.name+" making "+title, "", http.StatusCreated, http.StatusOK).into(t, &made)
	if made.Page.ID == "" || made.Page.Title != title {
		t.Fatalf("making %s answered %+v", title, made)
	}
	return made.Page.ID
}

// writeText asks to add a paragraph to a page.
func (r *realm) writeText(t *testing.T, person accessPerson, pageID, text string) accessAnswer {
	t.Helper()
	block := newID(t)
	return r.site.call(t, person.token, http.MethodPost, "/pages/"+pageID+"/content-graph/mutations", map[string]any{
		"mutationId": accessRequestID("text"),
		"operations": []any{map[string]any{"kind": "upsertBlock", "block": map[string]any{
			"id": block, "parentId": nil, "afterId": nil, "position": "a" + block[:8], "type": "paragraph", "content": map[string]any{},
		}}},
		"textUpdates": []any{map[string]any{"blockId": block, "spans": []any{map[string]any{"text": text}}}},
	})
}

// addDatabase puts a database with one row into a page, as the core path
// does, and answers its data source and title property.
func (r *realm) addDatabase(t *testing.T, person accessPerson, pageID, firstRow string) (string, string) {
	t.Helper()
	block, view, row, source, title := newID(t), newID(t), newID(t), newID(t), newID(t)
	r.site.call(t, person.token, http.MethodPost, "/pages/"+pageID+"/content-graph/mutations", map[string]any{
		"mutationId": accessRequestID("database"),
		"operations": []any{
			map[string]any{"kind": "upsertBlock", "block": map[string]any{
				"id": block, "parentId": nil, "afterId": nil, "position": "b0", "type": "inline_database",
				"content": map[string]any{"dataSourceId": source, "viewId": view},
			}},
			map[string]any{"kind": "upsertDataSource", "dataSource": map[string]any{"id": source, "title": "Shared tasks"}},
			map[string]any{"kind": "upsertView", "view": map[string]any{
				"id": view, "dataSourceId": source, "type": "table", "name": "Table", "position": "a0",
				"config": map[string]any{"rowOrder": []any{}},
			}},
			map[string]any{"kind": "upsertProperty", "property": map[string]any{
				"id": title, "dataSourceId": source, "type": "title", "name": "Name", "position": "a0", "config": map[string]any{},
			}},
			map[string]any{"kind": "upsertRow", "row": map[string]any{
				"id": row, "dataSourceId": source, "subitemParentId": nil, "position": "a0",
				"values": map[string]any{title: map[string]any{"type": "title", "value": firstRow}},
			}},
		},
	}).want(t, "adding the database", "", http.StatusCreated, http.StatusOK)
	return source, title
}

// addRow asks to add a row to the realm's database.
func (r *realm) addRow(t *testing.T, person accessPerson, pageID, title string) accessAnswer {
	t.Helper()
	row := newID(t)
	return r.site.call(t, person.token, http.MethodPost, "/pages/"+pageID+"/content-graph/mutations", map[string]any{
		"mutationId": accessRequestID("row"),
		"operations": []any{map[string]any{"kind": "upsertRow", "row": map[string]any{
			"id": row, "dataSourceId": r.sourceID, "subitemParentId": nil, "position": "a" + row[:8],
			"values": map[string]any{r.titleID: map[string]any{"type": "title", "value": title}},
		}}},
	})
}

// rowQuery asks for the realm's database's rows.
func (r *realm) rowQuery() map[string]any {
	return map[string]any{
		"dataSourceId": r.sourceID, "sorts": []any{}, "subitemScope": "all", "archiveScope": "active",
		"timeZone": "UTC", "limit": 50, "countOnly": false,
	}
}

// rowTitles answers the titles of the realm's database's rows as the
// person's query reads them.
func (r *realm) rowTitles(t *testing.T, person accessPerson, pageID string) []string {
	t.Helper()
	var query struct {
		Rows []struct {
			Values map[string]struct {
				Value any `json:"value"`
			} `json:"values"`
		} `json:"rows"`
	}
	r.site.call(t, person.token, http.MethodPost, "/pages/"+pageID+"/database-query", r.rowQuery()).
		want(t, person.name+" querying the database", "", http.StatusOK).into(t, &query)
	titles := []string{}
	for _, row := range query.Rows {
		titles = append(titles, fmt.Sprint(row.Values[r.titleID].Value))
	}
	return titles
}

// comment asks to comment on a page.
func (r *realm) comment(t *testing.T, person accessPerson, pageID, text string) accessAnswer {
	t.Helper()
	return r.site.call(t, person.token, http.MethodPost, "/pages/"+pageID+"/comments", map[string]any{
		"id": newID(t), "requestId": accessRequestID("comment"), "body": map[string]any{"rich": []any{map[string]any{"text": text}}},
	})
}

// shareSettings is a page's sharing as its manager reads it.
type shareSettings struct {
	Revision          int  `json:"revision"`
	WebSharingEnabled bool `json:"webSharingEnabled"`
	ShareLink         *struct {
		Token   string `json:"token"`
		Enabled bool   `json:"enabled"`
	} `json:"shareLink"`
	Permissions []struct {
		ID          string `json:"id"`
		PrincipalID string `json:"principalId"`
		UserID      string `json:"principalUserId"`
		Role        string `json:"role"`
		Guest       bool   `json:"guest"`
	} `json:"permissions"`
}

// shareState reads a page's sharing.
func (r *realm) shareState(t *testing.T, person accessPerson, pageID string) shareSettings {
	t.Helper()
	var answer struct {
		State shareSettings `json:"state"`
	}
	r.site.call(t, person.token, http.MethodGet, "/pages/"+pageID+"/public-mutations", nil).
		want(t, "reading the page's sharing", "", http.StatusOK).into(t, &answer)
	return answer.State
}

// shareAnswer asks for one change to a page's sharing, at the revision the
// person last read.
func (r *realm) shareAnswer(t *testing.T, person accessPerson, pageID string, change map[string]any) accessAnswer {
	t.Helper()
	revision := 0
	if read := r.site.call(t, person.token, http.MethodGet, "/pages/"+pageID+"/public-mutations", nil); read.ok() {
		var answer struct {
			State shareSettings `json:"state"`
		}
		read.into(t, &answer)
		revision = answer.State.Revision
	}
	body := map[string]any{"requestId": accessRequestID("share"), "expectedRevision": revision}
	for name, value := range change {
		body[name] = value
	}
	return r.site.call(t, person.token, http.MethodPost, "/pages/"+pageID+"/public-mutations", body)
}

// share changes a page's sharing and waits until the change is carried
// out, answering the sharing after it.
func (r *realm) share(t *testing.T, person accessPerson, pageID string, change map[string]any) shareSettings {
	t.Helper()
	var answer struct {
		State     shareSettings `json:"state"`
		Operation struct {
			ID     string `json:"id"`
			Status string `json:"status"`
		} `json:"operation"`
	}
	r.shareAnswer(t, person, pageID, change).want(t, fmt.Sprintf("the sharing change %v", change["action"]), "",
		http.StatusOK, http.StatusAccepted).into(t, &answer)
	deadline := time.Now().Add(requestWait)
	for answer.Operation.Status == "pending" {
		if time.Now().After(deadline) {
			t.Fatalf("the sharing change %v was still pending after %s", change["action"], requestWait)
		}
		time.Sleep(100 * time.Millisecond)
		r.site.call(t, person.token, http.MethodGet, "/pages/"+pageID+"/public-mutations/"+answer.Operation.ID, nil).
			want(t, "reading the sharing change", "", http.StatusOK).into(t, &answer)
	}
	if answer.Operation.Status != "completed" {
		t.Fatalf("the sharing change %v ended %q", change["action"], answer.Operation.Status)
	}
	return r.shareState(t, person, pageID)
}

// changeRole changes the role of the share with one person.
func (r *realm) changeRole(t *testing.T, pageID, userID, role string) {
	t.Helper()
	for _, each := range r.shareState(t, r.owner, pageID).Permissions {
		if each.PrincipalID == userID {
			r.share(t, r.owner, pageID, map[string]any{"action": "update_permission", "permissionId": each.ID, "role": role})
			return
		}
	}
	t.Fatalf("the page %s isn't shared with %s", pageID, userID)
}

// uploadFile uploads a file into a page's workspace, for the page.
func (r *realm) uploadFile(t *testing.T, person accessPerson, pageID, name, content string) string {
	t.Helper()
	var form bytes.Buffer
	writer := multipart.NewWriter(&form)
	for field, value := range map[string]string{"requestId": accessRequestID("file"), "workspaceId": r.workspaceID, "pageId": pageID} {
		if err := writer.WriteField(field, value); err != nil {
			t.Fatal(err)
		}
	}
	header := textproto.MIMEHeader{}
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename=%q`, name))
	header.Set("Content-Type", "text/plain")
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(part, content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), requestWait)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.site.origin+apiPath+"/files", &form)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+person.token)
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	raw, _ := io.ReadAll(response.Body)
	var file struct {
		ID string `json:"id"`
	}
	accessAnswer{status: response.StatusCode, code: accessErrorCode(raw), raw: raw}.
		want(t, "uploading the file", "", http.StatusCreated).into(t, &file)
	return file.ID
}

// placeFile puts an uploaded file into a page as a file block.
func (r *realm) placeFile(t *testing.T, person accessPerson, pageID, fileID string) {
	t.Helper()
	r.site.call(t, person.token, http.MethodPost, "/pages/"+pageID+"/content-graph/mutations", map[string]any{
		"mutationId": accessRequestID("file-block"),
		"operations": []any{map[string]any{"kind": "upsertBlock", "block": map[string]any{
			"id": newID(t), "parentId": nil, "afterId": nil, "position": "c0", "type": "file", "content": map[string]any{"fileId": fileID},
		}}},
	}).want(t, "placing the file", "", http.StatusCreated, http.StatusOK)
}

// readFile reads a file's bytes as the person (signed out when its token is "").
func (r *realm) readFile(t *testing.T, person accessPerson, fileID string) accessAnswer {
	t.Helper()
	return r.site.call(t, person.token, http.MethodGet, "/files/"+fileID, nil)
}
