package app

import (
	"fmt"
	"path"
	"strings"
)

// The name an agent's file is kept under, by the one rule for a sent name
// (file_sent_name.go): the filename its tool call gave when that reads; one
// that doesn't goes by a stand-in that keeps its extension, said in the
// answer — never refused. An upload address keeps its file under the
// filename the upload was made with; when that one was a stand-in, under the
// file part's own name if that one reads with the same extension. A file
// part's name that doesn't read leaves the filename the upload was made
// with, and the upload's answer says so.

// mcpSentFileName is the filename a tool call gave, read, or a stand-in when
// it doesn't read; read says which. An empty one is left as it is, for the
// tool to ask for one.
func mcpSentFileName(sent, contentType string) (name string, read bool) {
	if strings.TrimSpace(sent) == "" {
		return sent, true
	}
	if name, ok := readSentJSONFileName(sent); ok {
		return name, true
	}
	return fileNameStandInFor(sent, contentType), false
}

// mcpFileUploadNameNote is what notion-create-file-upload's answer says of a
// filename that didn't read.
func mcpFileUploadNameNote(kept string) string {
	return fmt.Sprintf("filename %s, so the upload keeps the file as %q, or by the file part's own name if that one reads with the same extension.",
		fileNameUnread, kept)
}

// mcpAttachmentNameNote is what notion-create-attachment's answer says of a
// filename that didn't read.
func mcpAttachmentNameNote(kept string) string {
	return fmt.Sprintf("filename %s, so the file was kept as %q.", fileNameUnread, kept)
}

// mcpUploadedFileName is the name an upload address keeps its file under,
// given the file part's name, and what its answer says when a name sent
// didn't read.
func mcpUploadedFileName(payload mcpFileUploadCapabilityPayload, part string) (string, string) {
	name, read := readFileName(part)
	switch {
	case payload.NameStandIn && read && strings.EqualFold(path.Ext(name), path.Ext(payload.Filename)):
		return name, ""
	case payload.NameStandIn:
		return payload.Filename, fmt.Sprintf("The filename this upload was made with %s, and the file part's name gives none that reads with the same extension, so the file was kept as %q.",
			fileNameUnread, payload.Filename)
	case !read && strings.TrimSpace(part) != "":
		return payload.Filename, fmt.Sprintf("The file part's name %s, so the file was kept as %q, the filename this upload was made with.",
			fileNameUnread, payload.Filename)
	}
	return payload.Filename, ""
}
