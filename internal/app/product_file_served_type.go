package app

import (
	"bytes"
	"io"
	"net/http"
	"strconv"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"
)

// How Leafen serves a stored file from its own origin, decided here alone for
// every way a file goes out (the app's file address, a public page's, an
// administrator's, an app endpoint's): the server names the type, never what
// the browser or agent that sent the file said it was. A type on the allow
// list (file-security-policy.json) is served as it is, a file stored with no
// type as its name's extension says when that type is on the list, and any
// other file — scripts, style sheets, XML and every type not on the list — as
// application/octet-stream, to save. Pictures, sounds, films, PDFs and plain
// text open in place as before; HTML is served only to save, with no origin
// and no scripts; an SVG drawing is served as the drawing cleaned of what
// could run or reach out (notion_import_svg.go). The file's own bytes and
// name are kept as they were sent, whatever it is served as.

const (
	storedHTMLPolicy = "sandbox; default-src 'none'"
	storedSVGPolicy  = "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:"
)

// servedFileContentTypes is the allow list, as a set.
var servedFileContentTypes = func() map[string]struct{} {
	set := make(map[string]struct{}, len(servedFileContentTypeList))
	for _, value := range servedFileContentTypeList {
		set[value] = struct{}{}
	}
	return set
}()

// storedFileServing is how a stored file goes out: its type, the policy it
// goes under ("" leaves the file store's sandbox), whether it is always saved
// rather than opened, and whether its cleaned drawing goes instead of its
// bytes.
type storedFileServing struct {
	contentType string
	policy      string
	attachment  bool
	cleanSVG    bool
}

// storedFileServingFor decides how a file stored under this name and type
// goes out; asked to save, an SVG goes as its own bytes, to save.
func storedFileServingFor(name, storedType string, save bool) storedFileServing {
	base, _, _ := strings.Cut(storedType, ";")
	base = strings.ToLower(strings.TrimSpace(base))
	switch base {
	case sandboxedHTMLContentType:
		return storedFileServing{contentType: sandboxedHTMLContentType, policy: storedHTMLPolicy, attachment: true}
	case cleanedSVGContentType:
		if save {
			return storedFileServing{contentType: defaultFileContentType, policy: storedHTMLPolicy, attachment: true}
		}
		return storedFileServing{contentType: cleanedSVGContentType, policy: storedSVGPolicy, attachment: true, cleanSVG: true}
	}
	if _, served := servedFileContentTypes[base]; served && base != defaultFileContentType {
		return storedFileServing{contentType: base}
	}
	if base == "" || base == defaultFileContentType {
		if byName, known := fileExtensionContentTypes[storedFileExtension(name)]; known {
			return storedFileServing{contentType: byName}
		}
	}
	return storedFileServing{contentType: defaultFileContentType, attachment: true}
}

// setStoredFileServing writes on a response how a stored file goes out, before
// anything else of it, and gives that decision to serveStoredFile.
func setStoredFileServing(header http.Header, request *http.Request, name, storedType string) storedFileServing {
	save, _ := strconv.ParseBool(request.URL.Query().Get("download"))
	serving := storedFileServingFor(name, storedType, save)
	header.Set("Content-Type", serving.contentType)
	header.Set("X-Content-Type-Options", "nosniff")
	if serving.policy != "" {
		header.Set("Content-Security-Policy", serving.policy)
	}
	if serving.attachment {
		header.Set("Content-Disposition", "attachment")
	}
	return serving
}

// serveStoredFile sends a stored file as setStoredFileServing decided, under
// the name given: its bytes from the file store, or its cleaned drawing. A
// drawing too large to clean, or not an SVG drawing after all, goes as its
// bytes, to save.
func serveStoredFile(
	fsys *filesystem.System,
	res http.ResponseWriter,
	req *http.Request,
	fileKey, name string,
	serving storedFileServing,
) error {
	if !serving.cleanSVG {
		return serveNamedFile(fsys, res, req, fileKey, name)
	}
	reader, err := fsys.GetReader(fileKey)
	if err != nil {
		return err
	}
	defer reader.Close()
	data, err := io.ReadAll(io.LimitReader(reader, maxCleanedSVGSize+1))
	if err != nil {
		return err
	}
	header := res.Header()
	var cleaned []byte
	if len(data) <= maxCleanedSVGSize {
		cleaned, err = cleanSVGDrawing(data)
	}
	if len(data) > maxCleanedSVGSize || err != nil {
		header.Set("Content-Type", defaultFileContentType)
		header.Set("Content-Security-Policy", storedHTMLPolicy)
		return serveNamedFile(fsys, res, req, fileKey, name)
	}
	header.Set("Content-Disposition", contentDisposition("attachment", name))
	if header.Get("Cache-Control") == "" {
		header.Set("Cache-Control", "max-age=2592000, stale-while-revalidate=86400")
	}
	http.ServeContent(res, req, name, reader.ModTime(), bytes.NewReader(cleaned))
	return nil
}

// serveStoredFileAsAnswer sends a stored file as an answer whose headers are
// set already, as an app endpoint's: a type the answer names is decided on as
// the record's would be, the answer's policy stays, and the file is always
// saved.
func serveStoredFileAsAnswer(event *core.RequestEvent, fsys *filesystem.System, record *core.Record) error {
	header := event.Response.Header()
	stated, policy := header.Get("Content-Type"), header.Get("Content-Security-Policy")
	if stated == "" {
		stated = record.GetString("content_type")
	}
	serving := setStoredFileServing(header, event.Request, record.GetString("original_name"), stated)
	if policy != "" {
		header.Set("Content-Security-Policy", policy)
	}
	header.Set("Content-Disposition", "attachment")
	return serveStoredFile(fsys, event.Response, event.Request, record.BaseFilesPath()+"/"+record.GetString("blob"),
		record.GetString("original_name"), serving)
}
