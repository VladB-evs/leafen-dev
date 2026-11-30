package app

import (
	"bytes"
	"compress/gzip"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"
	"sync"
)

// The files a frame with no origin loads — an app's screen, the document
// preview — go gzipped to a browser that takes it: Chrome keeps none of such
// a frame's files in its cache, so every opening fetches them all again, and
// a NAS's 20 Mbps took 42 s for a 71 MB editor (2026-11-29). Scripts,
// styles, WebAssembly, fonts and data shrink three to five times. What is
// packed already (pictures, sound, video, web fonts, archives, an app's own
// .gz files it unpacks itself) goes as it is, with no encoding on it, and so
// does a part of a file (Range).

// frameGzipDirName is where an app's larger files are kept gzipped, made
// again from the app's files when next asked for, so left out of backups.
const frameGzipDirName = ".leafen-frame-gzip"

var framePackedExtensions = map[string]bool{
	".gz": true, ".tgz": true, ".br": true, ".zst": true, ".zip": true, ".xz": true, ".bz2": true, ".7z": true, ".rar": true,
	".lz4": true, ".jar": true, ".docx": true, ".xlsx": true, ".pptx": true, ".odt": true, ".ods": true, ".odp": true, ".epub": true,
	".pdf": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".avif": true, ".heic": true,
	".woff": true, ".woff2": true, ".mp3": true, ".mp4": true, ".m4a": true, ".aac": true, ".ogg": true, ".opus": true,
	".webm": true, ".mov": true, ".wav": true, ".flac": true,
}

// frameFileCompressible says a frame file of this type and name is worth
// gzipping.
func frameFileCompressible(contentType, name string) bool {
	if framePackedExtensions[strings.ToLower(path.Ext(name))] {
		return false
	}
	media, _, _ := mime.ParseMediaType(contentType)
	switch {
	case strings.HasPrefix(media, "image/"):
		return media == "image/svg+xml" || media == "image/x-icon" || media == "image/bmp"
	case strings.HasPrefix(media, "audio/"), strings.HasPrefix(media, "video/"), media == "font/woff", media == "font/woff2",
		media == "application/zip", media == "application/gzip", media == "application/pdf":
		return false
	}
	return true
}

// frameGzipWanted says this request takes a gzipped answer of a file of this
// kind, and marks a file that may go either way as varying with what the
// browser takes.
func frameGzipWanted(w http.ResponseWriter, request *http.Request, contentType, name string) bool {
	if !frameFileCompressible(contentType, name) {
		return false
	}
	w.Header().Add("Vary", "Accept-Encoding")
	return acceptsGzip(request) && request.Header.Get("Range") == ""
}

// gzipSmaller is data gzipped, or nil when that wouldn't make it a tenth
// smaller.
func gzipSmaller(data []byte, level int) []byte {
	var buffer bytes.Buffer
	writer, _ := gzip.NewWriterLevel(&buffer, level)
	_, _ = writer.Write(data)
	_ = writer.Close()
	if buffer.Len() >= len(data)*9/10 {
		return nil
	}
	return buffer.Bytes()
}

// gzipNow gzips a page or a small file as it goes out, as fast as gzip goes.
func gzipNow(data []byte) func() []byte {
	return func() []byte { return gzipSmaller(data, gzip.BestSpeed) }
}

// writeFrameBody sends a frame file held in memory with its status line:
// gzipped when the browser takes it and gzipped gives its bytes (nil when
// gzip isn't worth it), else as it is.
func writeFrameBody(w http.ResponseWriter, request *http.Request, contentType, name string, data []byte, gzipped func() []byte) error {
	if len(data) >= responseCompressionMinBytes && frameGzipWanted(w, request, contentType, name) {
		if compressed := gzipped(); compressed != nil {
			data = compressed
			w.Header().Set("Content-Encoding", "gzip")
		}
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.WriteHeader(http.StatusOK)
	if request.Method == http.MethodHead {
		return nil
	}
	_, err := w.Write(data)
	return err
}

// keptFrameGzips holds unchanging files gzipped by their tag, made the first
// time each is asked for (nil when gzip wouldn't make it smaller).
var keptFrameGzips sync.Map

func keptFrameGzip(tag string, data []byte) func() []byte {
	return func() []byte {
		if kept, ok := keptFrameGzips.Load(tag); ok {
			compressed, _ := kept.([]byte)
			return compressed
		}
		compressed := gzipSmaller(data, gzip.DefaultCompression)
		keptFrameGzips.Store(tag, compressed)
		return compressed
	}
}
