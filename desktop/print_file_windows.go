//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/w32"
)

// PdfFile saves a page's PDF export straight to a file in the Windows app,
// as the Mac app does and as Notion's app does, asking only where: the page
// asks (Choose), hands over the printable export as its print frame holds
// it, in pieces (Add), and has it printed there (Print). WebView2's
// PrintToPdf prints a web view's own document, never a frame's, so the app
// serves the document once to a window that never shows and runs no script,
// and prints that (print_file_webview_windows.go). Its margin boxes draw the
// sheets' feet and its tables break as in Chrome's print, which the export
// is made for. The path chosen stays in the app.
type PdfFile struct {
	mu     sync.Mutex
	chosen map[uint]string
	pieces map[uint]*strings.Builder
}

const (
	// pdfDocumentMaxBytes is the most a printable export, its equations
	// drawn, may hold; the page reads no more than 96 MiB of it.
	pdfDocumentMaxBytes = 256 << 20
	// pdfLoadWait is how long a document's pictures are waited for, as the
	// page waits on its own print frame (printExportDocument.ts).
	pdfLoadWait = 30 * time.Second
	// pdfPrintWait is how long WebView2 has to write the file.
	pdfPrintWait = 10 * time.Minute
)

// Choose asks where to save the PDF named name, over the window the asking
// page shows in, and says whether a place was chosen.
func (f *PdfFile) Choose(ctx context.Context, name string) (bool, error) {
	window, err := callingWindow(ctx)
	if err != nil {
		return false, err
	}
	// A tab's page is in a window of its own that never shows; the dialog
	// goes over the window holding the tab.
	over := window
	application.InvokeSync(func() {
		if frame, _ := desktopTabs.frameOf(window); frame != nil && frame.window != nil {
			over = frame.window
		}
	})
	path, err := chosenPath(application.Get().Dialog.SaveFile().
		SetFilename(savedFileName(name)).
		AddFilter("PDF (*.pdf)", "*.pdf").
		CanCreateDirectories(true).
		AttachToWindow(over).
		PromptForSingleSelection())
	if err != nil {
		return false, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.chosen == nil {
		f.chosen, f.pieces = map[uint]string{}, map[uint]*strings.Builder{}
	}
	delete(f.pieces, window.ID())
	if path == "" {
		delete(f.chosen, window.ID())
		return false, nil
	}
	f.chosen[window.ID()] = path
	return true, nil
}

// Add takes the next piece of the printable document for the place chosen.
func (f *PdfFile) Add(ctx context.Context, piece string) error {
	window, err := callingWindow(ctx)
	if err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.chosen[window.ID()] == "" {
		return errors.New("no place was chosen")
	}
	document := f.pieces[window.ID()]
	if document == nil {
		document = &strings.Builder{}
		f.pieces[window.ID()] = document
	}
	if document.Len()+len(piece) > pdfDocumentMaxBytes {
		delete(f.pieces, window.ID())
		return errors.New("the export is too large to print")
	}
	document.WriteString(piece)
	return nil
}

// Print prints the document handed over on paper to the place chosen.
func (f *PdfFile) Print(ctx context.Context, paper string) error {
	window, err := callingWindow(ctx)
	if err != nil {
		return err
	}
	f.mu.Lock()
	path, document := f.chosen[window.ID()], f.pieces[window.ID()]
	delete(f.chosen, window.ID())
	delete(f.pieces, window.ID())
	f.mu.Unlock()
	if path == "" || document == nil {
		return errors.New("there is no document to print")
	}
	return printToPdfFile(ctx, window, document.String(), path, pdfPaper(paper))
}

// printToPdfFile serves the document once to a window that never shows and
// prints it there to path. The keys stay with the page that asked.
func printToPdfFile(ctx context.Context, asking application.Window, document, path string, paper [2]float64) error {
	random := make([]byte, 16)
	_, _ = rand.Read(random)
	token := hex.EncodeToString(random)
	pdfDocuments.Store(token, document)
	defer pdfDocuments.Delete(token)
	loaded := make(chan struct{}, 1)
	var printing *application.WebviewWindow
	inFront := false
	application.InvokeSync(func() {
		if frame, _ := desktopTabs.frameOf(asking); frame != nil {
			inFront = hwndOf(frame.window) == w32.GetForegroundWindow()
		}
		printing = application.Get().Window.NewWithOptions(pdfWindowOptions(pdfPrintPath + token))
		printing.RegisterHook(events.Windows.WebViewNavigationCompleted, func(*application.WindowEvent) {
			select {
			case loaded <- struct{}{}:
			default:
			}
		})
		// Making a WebView2 gives it the keys, hidden or not.
		if inFront {
			giveKeysBack(asking, printing)
		}
	})
	defer func() {
		application.InvokeSync(func() {
			if inFront {
				giveKeysBack(asking, printing)
			}
		})
		printing.Close()
	}()
	// A picture that never arrives doesn't hold printing past the wait.
	select {
	case <-loaded:
	case <-time.After(pdfLoadWait):
	case <-ctx.Done():
		return ctx.Err()
	}
	done := make(chan error, 1)
	var err error
	application.InvokeSync(func() { err = startPrintToPdf(printing, path, paper, done) })
	if err != nil {
		return err
	}
	select {
	case err = <-done:
		return err
	case <-time.After(pdfPrintWait):
		return errors.New("the PDF wasn't made in time")
	case <-ctx.Done():
		return ctx.Err()
	}
}

// pdfWindowOptions are the window a document is printed from: never shown,
// nor in the taskbar, and white behind it, as paper is — WebView2 prints its
// own background into the sheets' margins, where the app's is the window's.
func pdfWindowOptions(path string) application.WebviewWindowOptions {
	options := appWindowOptions(path)
	options.Hidden = true
	options.Windows.HiddenOnTaskbar = true
	options.BackgroundColour = application.NewRGB(255, 255, 255)
	return options
}

// giveKeysBack puts the keys back in the asking page's web view while its
// tab is still the one shown in front; another window or tab chosen
// meanwhile keeps them.
func giveKeysBack(asking application.Window, printing *application.WebviewWindow) {
	frame, tab := desktopTabs.frameOf(asking)
	if frame == nil || tab == nil || frame.active != tab {
		return
	}
	if front := w32.GetForegroundWindow(); front == hwndOf(frame.window) || front == hwndOf(printing) {
		focusTabView(frame, tab)
	}
}

// pdfPrintPath is where the app serves a document to print, under a one-use
// name.
const pdfPrintPath = "/leafen-print/"

// pdfDocuments are the documents being printed, by their names.
var pdfDocuments sync.Map

// pdfPrintPages serves a document being printed to the window that prints
// it, which runs none of its scripts, as the page's print frame runs none.
func pdfPrintPages() http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		document, ok := pdfDocuments.Load(strings.TrimPrefix(request.URL.Path, pdfPrintPath))
		if !ok {
			http.NotFound(response, request)
			return
		}
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
		response.Header().Set("Content-Security-Policy", "sandbox allow-same-origin")
		response.Header().Set("Cache-Control", "no-store")
		_, _ = response.Write([]byte(document.(string)))
	})
}
