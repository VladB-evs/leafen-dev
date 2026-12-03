package app

import (
	"bytes"
	"encoding/json"
	"io"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"golang.org/x/text/unicode/norm"
)

// Text is stored composed (Unicode NFC): Hangul as its syllables, not as the
// letters spelled one by one (NFD) that macOS file names and some Notion pages
// hold, an accented letter as one character. The two read the same, yet a
// search or a database's SQL comparing them finds nothing, so what comes in is
// composed before it is kept, whichever way it comes: a page's title however
// the page is made, named or brought in (registerComposedTextHooks), an
// import's file names and words (composedWorkspaceImportAdmission), an
// uploaded file's name (normalizeProductFileUploadInput, notionFileUploadName),
// a Notion import's every answer, a change's text and values, a comment's
// words (storedCommentBody) — and what reads the same is stored the same.

// composedText is value composed, as it is when it already is.
func composedText(value string) string {
	if norm.NFC.IsNormalString(value) {
		return value
	}
	return norm.NFC.String(value)
}

// composedJSON is encoded JSON with its text composed: what composition
// changes are letters and marks, never the quotes, brackets or escapes
// between them, so the JSON reads as before but for its words.
func composedJSON(encoded []byte) []byte {
	if norm.NFC.IsNormal(encoded) {
		return encoded
	}
	return norm.NFC.Bytes(encoded)
}

// composedReader reads JSON (or any text) composed as it streams.
func composedReader(source io.Reader) io.Reader {
	return norm.NFC.Reader(source)
}

// storedCommentBody is a comment's body as it is stored, its words — the
// text of its "rich" runs — composed, however it was written: in the app, by
// the API, an agent or Notion's API, made or edited (insertCommentRow,
// updateCommentRecordForTarget). A body sent as JSON may spell its letters
// as escapes ("\u1100"), which the bytes alone don't show, so the runs are
// read; the rest — the quoted words, the page's own and matched against it,
// and the body's other parts — is kept as it came, and a body whose words are
// composed already is kept byte for byte.
func storedCommentBody(body json.RawMessage) string {
	if norm.NFC.IsNormal(body) && !bytes.Contains(body, []byte(`\u`)) {
		return string(body)
	}
	parts := map[string]json.RawMessage{}
	spans := []map[string]json.RawMessage{}
	if json.Unmarshal(body, &parts) != nil || json.Unmarshal(parts["rich"], &spans) != nil {
		return string(body)
	}
	changed := false
	for _, span := range spans {
		text := ""
		if json.Unmarshal(span["text"], &text) != nil || composedText(text) == text {
			continue
		}
		if encoded, err := json.Marshal(composedText(text)); err == nil {
			span["text"], changed = encoded, true
		}
	}
	if !changed {
		return string(body)
	}
	rich, err := json.Marshal(spans)
	if err != nil {
		return string(body)
	}
	parts["rich"] = rich
	encoded, err := json.Marshal(parts)
	if err != nil {
		return string(body)
	}
	return string(encoded)
}

// composedTitle is a page's title and the spans written with it, composed.
func composedTitle(title string, spans *[]graphTextSpan) (string, *[]graphTextSpan) {
	title = composedText(title)
	if spans == nil {
		return title, nil
	}
	composed := make([]graphTextSpan, len(*spans))
	for index, span := range *spans {
		span.Text = composedText(span.Text)
		composed[index] = span
	}
	return title, &composed
}

// registerComposedTextHooks keeps a page's title, and the spans that spell
// it, composed as the page is saved, whichever way it was written: made by
// the app or an agent, named after a file it was imported from, copied,
// restored or renamed.
func registerComposedTextHooks(app core.App) {
	compose := func(event *core.RecordEvent) error {
		page := event.Record
		if title := page.GetString("title"); composedText(title) != title {
			page.Set("title", composedText(title))
		}
		if spans := page.GetString("title_spans"); spans != "" {
			if composed := string(composedJSON([]byte(spans))); composed != spans {
				page.Set("title_spans", composed)
			}
		}
		return event.Next()
	}
	app.OnRecordCreateExecute(pagesCollection).BindFunc(compose)
	app.OnRecordUpdateExecute(pagesCollection).BindFunc(compose)
}
