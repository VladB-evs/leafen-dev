package app

import (
	"mime"
	"strings"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
	"golang.org/x/text/encoding/korean"
)

// A file is never refused, nor its upload failed, over its name, whichever
// road it comes by (an agent on Windows sent a Korean name in the Windows
// code page and its file failed to save, told only "Couldn't save the
// file."). A name is read as UTF-8, kept composed (composed_text.go); bytes
// that aren't UTF-8 are read as Windows' Korean code page (CP949, the bytes a
// Windows command line sends a Korean name in) when they read as that
// throughout. A name that reads as neither — or one a JSON reader already
// read with U+FFFD in place of bytes it couldn't (readSentJSONFileName) — goes
// by the name the same file was sent with before, or else by a stand-in that
// keeps its extension ("file.png"), and an agent's answer says which name
// the file was kept under (fileNameUnread). The stored blob keeps the name
// the file is kept under, cut between letters (fileBlobName), and a part
// sent with no file name at all is the file (sentFormFiles).

// fileNameStandIn is the name a file goes by when the one it was sent with
// didn't read, before its extension.
const fileNameStandIn = "file"

// fileBlobNameBytes is how much of a file's name its stored blob's metadata
// keeps: the storage keeps 255 bytes of it and refuses a value that isn't
// UTF-8.
const fileBlobNameBytes = 255

// readFileName is a name as sent in bytes — a multipart part's file name, or
// one already read — as text, and whether it read: UTF-8 composed, else the
// bytes read as CP949 when they all do. An empty name didn't read.
func readFileName(sent string) (string, bool) {
	sent = strings.TrimSpace(sent)
	if !utf8.ValidString(sent) {
		decoded, err := korean.EUCKR.NewDecoder().String(sent)
		if err != nil || strings.ContainsRune(decoded, utf8.RuneError) {
			return "", false
		}
		sent = strings.TrimSpace(decoded)
	}
	if sent == "" {
		return "", false
	}
	return composedText(sent), true
}

// readSentJSONFileName is a name an agent sent in JSON, as text, and whether
// it read: a JSON reader has already put U+FFFD in place of bytes that
// weren't UTF-8, so a name holding one didn't read.
func readSentJSONFileName(sent string) (string, bool) {
	if strings.ContainsRune(sent, utf8.RuneError) {
		return "", false
	}
	return readFileName(sent)
}

// fileNameStandInFor is the stand-in for a name that didn't read: "file"
// with the sent name's extension when that is plain ASCII letters and
// digits, else the extension of contentType when it names a type, else none.
func fileNameStandInFor(sent, contentType string) string {
	if index := strings.LastIndexByte(sent, '.'); index >= 0 {
		extension := sent[index+1:]
		plain := extension != "" && len(extension) <= 16
		for _, current := range []byte(extension) {
			plain = plain && (current >= 'a' && current <= 'z' || current >= 'A' && current <= 'Z' || current >= '0' && current <= '9')
		}
		if plain {
			return fileNameStandIn + "." + extension
		}
	}
	if mediaType, _, err := mime.ParseMediaType(contentType); err == nil && mediaType != defaultFileContentType {
		if extension := notionFileUploadTypeExtension(mediaType); extension != "" {
			return fileNameStandIn + "." + extension
		}
	}
	return fileNameStandIn
}

// settledFileName is the name a file is kept under: the one it was sent
// with when that reads, else the one the same file was sent with before
// when that reads, else a stand-in; read is whether the one sent read.
func settledFileName(sent, before, contentType string) (name string, read bool) {
	if name, ok := readFileName(sent); ok {
		return name, true
	}
	if name, ok := readFileName(before); ok {
		return name, false
	}
	return fileNameStandInFor(sent, contentType), false
}

// fileBlobName is a stored file's name as its blob's metadata keeps it: cut,
// between letters, to the bytes the storage keeps. The storage cut a longer
// name at its 255th byte, inside a letter of a long Korean name, and then
// refused what was left as not UTF-8: the file failed to save, as one named
// in another code page did.
func fileBlobName(name string) string {
	name = strings.ToValidUTF8(name, "")
	if len(name) <= fileBlobNameBytes {
		return name
	}
	cut := fileBlobNameBytes
	for cut > 0 && !utf8.RuneStart(name[cut]) {
		cut--
	}
	return name[:cut]
}

// fileNameUnread is what an agent's answer says of a name that didn't read,
// before the name the file was kept under.
const fileNameUnread = "isn't readable text (neither UTF-8 nor the Windows Korean code page)"

// sentFormFiles is the files a multipart body sends in field: its file
// parts, or — when it has none — the one part it sends there with no file
// name (as curl -F 'file=<path' sends one), taken as the file it is rather
// than refused for the name it lacks; that one's name is empty.
func sentFormFiles(event *core.RequestEvent, field string) ([]*filesystem.File, error) {
	files, err := event.FindUploadedFiles(field)
	form := event.Request.MultipartForm
	if err == nil || form == nil || len(form.File[field]) != 0 || len(form.Value[field]) != 1 {
		return files, err
	}
	file, made := filesystem.NewFileFromBytes([]byte(form.Value[field][0]), "")
	if made != nil {
		return nil, err
	}
	return []*filesystem.File{file}, nil
}
