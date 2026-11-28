package app

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// A file a document uses that the browser couldn't upload — its upload
// refused, or the server away — keeps its place on the page: the web writes
// it as ![words](leafen-file-missing:<its name>) or
// [words](leafen-file-missing:<its name>), which the import reads into an
// empty image or file block holding only the file's name. Its row there says
// the file didn't come in, and the file is added again into it, by hand or by
// the import's "send them again". The web also names each such file in its
// document's details, one a line, which the import's log page counts and
// lists with the page it was on.

const workspaceImportMissingFileReference = "leafen-file-missing:"

var workspaceImportMissingFileLinePattern = regexp.MustCompile(`^\[([^\]]*)\]\(\s*leafen-file-missing:(\S+?)\s*\)$`)

// workspaceImportMissingFile reads a missing file's reference into its empty
// block: an image's when image, else a file's. Any other address is no
// missing file.
func workspaceImportMissingFile(destination, words string, image bool) (string, json.RawMessage, bool) {
	encoded, missing := strings.CutPrefix(strings.TrimSpace(destination), workspaceImportMissingFileReference)
	if !missing {
		return "", nil, false
	}
	name, err := url.PathUnescape(encoded)
	if name = strings.TrimSpace(name); err != nil || name == "" || len([]rune(name)) > maxGraphTitleRunes {
		return "", nil, false
	}
	caption := []graphTextSpan(nil)
	if words = strings.TrimSpace(words); image && words != "" && words != name {
		caption = []graphTextSpan{{Text: words}}
	}
	if image {
		return graphBlockTypeImage, missingFileBlockContent(name, caption), true
	}
	return graphBlockTypeFile, missingFileBlockContent(name, caption), true
}

// missingFileBlockContent is the content of the empty place of a file an
// import couldn't bring in: its name, and its caption when it has one. The
// Notion import leaves the same place for a file it couldn't copy
// (notion_import_file_place.go).
func missingFileBlockContent(name string, caption []graphTextSpan) json.RawMessage {
	content := map[string]any{"name": name}
	if len(caption) > 0 {
		content["caption"] = caption
	}
	encoded, _ := json.Marshal(content)
	return encoded
}

// workspaceImportImageOrMissing is an image line's block: a missing file's
// empty place, else the picture at its web address.
func workspaceImportImageOrMissing(destination, words string) (string, json.RawMessage, bool) {
	if blockType, content, missing := workspaceImportMissingFile(destination, words, true); missing {
		return blockType, content, true
	}
	content, image := workspaceImportImageLine(destination)
	return graphBlockTypeImage, content, image
}

// workspaceImportMissingFileLine reads a line holding only a missing file's
// link into its empty file block.
func workspaceImportMissingFileLine(line string) (string, json.RawMessage, bool) {
	match := workspaceImportMissingFileLinePattern.FindStringSubmatch(line)
	if match == nil {
		return "", nil, false
	}
	return workspaceImportMissingFile(workspaceImportMissingFileReference+match[2], match[1], false)
}

// workspaceImportMissingEntry is a file a document of the batch used that
// didn't come in, and the page it was on.
type workspaceImportMissingEntry struct {
	name, pageID, title string
}

// workspaceImportMissingFiles are the files the batch's documents used that
// didn't come in, as the web named them in each document's details.
func workspaceImportMissingFiles(items []workspaceImportBatchLogItem) []workspaceImportMissingEntry {
	missing := []workspaceImportMissingEntry{}
	for _, item := range items {
		if item.Kind == workspaceImportBatchItemKindFolder || item.Kind == workspaceImportBatchItemKindSkipped ||
			item.State != workspaceImportBatchItemImported || item.PageID == "" {
			continue
		}
		for _, name := range strings.Split(item.Details, "\n") {
			if name = strings.TrimSpace(name); name != "" {
				missing = append(missing, workspaceImportMissingEntry{name: name, pageID: item.PageID, title: item.Title})
			}
		}
	}
	return missing
}

// workspaceImportMissingFilesList is the log's lines naming each file that
// didn't come in and its page, a tab in, as a box holds them.
func workspaceImportMissingFilesList(text map[string]string, missing []workspaceImportMissingEntry) string {
	if len(missing) == 0 {
		return ""
	}
	var lines strings.Builder
	lines.WriteString("\t" + fmt.Sprintf(text["filesMissing"], len(missing)) + "\n")
	for _, file := range missing {
		lines.WriteString(fmt.Sprintf("\t- %s · <mention-page url=\"%s\">%s</mention-page>\n",
			workspaceImportBatchLogEscape(file.name), file.pageID, notionMarkdownEscaped.Replace(file.title)))
	}
	return lines.String()
}
