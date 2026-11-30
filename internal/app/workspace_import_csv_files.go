package app

import (
	"encoding/json"
	"regexp"
	"strings"
)

// An export's CSV brought back names a files property's files as the web
// wrote them once uploaded (csvExportFiles.ts): [name](leafen-file:<file ID>)
// for each, a linked file its address, ", " between. A column of a CSV in a
// ZIP whose filled values all read so, at least one naming an uploaded file,
// is a files property again (inferWorkspaceImportCSVType).
var workspaceImportCSVFilePattern = regexp.MustCompile(
	`^(?:\[((?:\\.|[^\]\\])*)\]\(` + workspaceImportFileReference + `([A-Za-z0-9_-]{1,64})\)|((?i:https?://|mailto:|tel:).+?))(?:, |$)`)

// workspaceImportCSVFileItems reads such a value into a files value's items,
// telling whether one of them is an uploaded file; ok is false for any other
// value. An uploaded file's name, size and type are the file's own, which
// the graph write fills in (validateAndCanonicalizeGraphFileReferences).
func workspaceImportCSVFileItems(value string) (items []graphFileValueItem, uploaded, ok bool) {
	for rest := strings.TrimSpace(value); rest != ""; {
		match := workspaceImportCSVFilePattern.FindStringSubmatch(rest)
		if match == nil {
			return nil, false, false
		}
		rest = rest[len(match[0]):]
		if address := match[3]; address != "" {
			if !validGraphStoredFileAddress(address) {
				return nil, false, false
			}
			items = append(items, graphFileValueItem{
				Source: graphExternalFileSource, URL: address, Name: graphTextWithin(address, maxGraphExternalFileNameRunes),
			})
			continue
		}
		name := workspaceImportCSVEscapePattern.ReplaceAllString(match[1], "$1")
		uploaded = true
		items = append(items, graphFileValueItem{
			FileID: match[2], Name: graphTextWithin(firstNonempty(strings.TrimSpace(name), "file"), maxGraphExternalFileNameRunes),
			ContentType: "application/octet-stream", SHA256: strings.Repeat("0", 64),
		})
	}
	return items, uploaded, len(items) > 0
}

// workspaceImportCSVFilesColumn is whether a column's filled values are a
// files property's.
func workspaceImportCSVFilesColumn(values []string) bool {
	held := false
	for _, value := range values {
		_, uploaded, ok := workspaceImportCSVFileItems(value)
		if !ok {
			return false
		}
		held = held || uploaded
	}
	return held
}

// workspaceImportCSVFilesValue is a files column's cell as its row holds it.
func workspaceImportCSVFilesValue(value string) (json.RawMessage, bool) {
	items, _, ok := workspaceImportCSVFileItems(value)
	if !ok {
		return nil, false
	}
	encoded, err := json.Marshal(items)
	return encoded, err == nil
}
