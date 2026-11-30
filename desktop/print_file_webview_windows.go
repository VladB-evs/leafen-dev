//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

// Printing a window's document to a file with no print window: WebView2's
// ICoreWebView2_7::PrintToPdf, with print settings its environment makes
// (ICoreWebView2Environment6), which Wails keeps unexported and offers no
// way to.

// Places in the COM method tables of WebView2.h.
const (
	comQueryInterface                 = 0
	environmentCreatePrintSettings    = 14
	webViewPrintToPdf                 = 80
	printSettingsPutPageWidth         = 8
	printSettingsPutPageHeight        = 10
	printSettingsPutMarginTop         = 12
	printSettingsPutMarginBottom      = 14
	printSettingsPutMarginLeft        = 16
	printSettingsPutMarginRight       = 18
	printSettingsPutPrintBackgrounds  = 20
	printSettingsPutPrintHeaderFooter = 24
)

var (
	iidWebView2_7          = mustGUID("{79c24d83-09a3-45ae-9418-487f32a58740}")
	iidEnvironment6        = mustGUID("{e59ee362-acbd-4857-9a8e-d3644d9459a9}")
	iidPrintToPdfCompleted = mustGUID("{ccf1ef04-fd8e-4d5f-b2de-0983e41b8c36}")
)

// pdfInch is a sheet's margin all round, Notion's PDF export's, as the
// document's own @page margin.
const pdfInch = 1.0

func (object *comObject) queryInterface(iid *windows.GUID) *comObject {
	found := new(*comObject)
	if result := object.call(comQueryInterface, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(found))); uint32(result) != 0 {
		return nil
	}
	return *found
}

// startPrintToPdf prints the window's document to path on paper (in points),
// on the main thread; done hears how it went.
func startPrintToPdf(window *application.WebviewWindow, path string, paper [2]float64, done chan<- error) error {
	_, webView := webView2Of(window)
	_, environment := wailsChromiumPart(window, "environment", "*edge.ICoreWebView2Environment")
	if webView == nil || environment == nil {
		return errors.New("the window can't save a PDF")
	}
	printer := webView.queryInterface(&iidWebView2_7)
	maker := environment.queryInterface(&iidEnvironment6)
	if printer == nil || maker == nil {
		return errors.New("this WebView2 can't save a PDF: update Microsoft Edge WebView2")
	}
	defer comRelease(unsafe.Pointer(printer))
	defer comRelease(unsafe.Pointer(maker))
	made := new(*comObject)
	if result := maker.call(environmentCreatePrintSettings, uintptr(unsafe.Pointer(made))); uint32(result) != 0 || *made == nil {
		return fmt.Errorf("print settings: %#x", uint32(result))
	}
	settings := *made
	defer comRelease(unsafe.Pointer(settings))
	sizes := []struct {
		place int
		value float64
	}{
		{printSettingsPutPageWidth, paper[0] / 72}, {printSettingsPutPageHeight, paper[1] / 72},
		{printSettingsPutMarginTop, pdfInch}, {printSettingsPutMarginBottom, pdfInch},
		{printSettingsPutMarginLeft, pdfInch}, {printSettingsPutMarginRight, pdfInch},
	}
	for _, size := range sizes {
		if !putDouble(settings, size.place, size.value) {
			return errors.New("the print settings couldn't be set")
		}
	}
	// Colours and backgrounds print as shown; the sheets carry the
	// document's own feet, not the browser's header and footer.
	settings.call(printSettingsPutPrintBackgrounds, 1)
	settings.call(printSettingsPutPrintHeaderFooter, 0)
	target, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	answer := newPdfAnswer(done)
	result := printer.call(webViewPrintToPdf, uintptr(unsafe.Pointer(target)), uintptr(unsafe.Pointer(settings)), uintptr(unsafe.Pointer(answer)))
	runtime.KeepAlive(target)
	if uint32(result) != 0 {
		return fmt.Errorf("PrintToPdf: %#x", uint32(result))
	}
	return nil
}

// pdfAnswer is an ICoreWebView2PrintToPdfCompletedHandler, a COM object
// whose first word is its methods.
type pdfAnswer struct {
	methods *[4]uintptr
	done    chan<- error
}

var (
	pdfAnswerMethods [4]uintptr
	// pdfAnswers keeps each answer as long as the app, as WebView2 may hold
	// it past its call.
	pdfAnswers []*pdfAnswer
)

func init() {
	queryInterface := syscall.NewCallback(func(answer *pdfAnswer, iid *windows.GUID, object *unsafe.Pointer) uintptr {
		if *iid != iidUnknown && *iid != iidPrintToPdfCompleted {
			*object = nil
			return comNoInterface
		}
		*object = unsafe.Pointer(answer)
		return 0
	})
	held := syscall.NewCallback(func(*pdfAnswer) uintptr { return 1 })
	invoke := syscall.NewCallback(func(answer *pdfAnswer, result, succeeded uintptr) uintptr {
		var err error
		switch {
		case uint32(result) != 0:
			err = fmt.Errorf("the PDF couldn't be saved: %#x", uint32(result))
		case uint32(succeeded) == 0:
			err = errors.New("the PDF couldn't be saved")
		}
		select {
		case answer.done <- err:
		default:
		}
		return 0
	})
	pdfAnswerMethods = [4]uintptr{queryInterface, held, held, invoke}
}

// newPdfAnswer is made on the main thread, where PrintToPdf is called.
func newPdfAnswer(done chan<- error) *pdfAnswer {
	answer := &pdfAnswer{methods: &pdfAnswerMethods, done: done}
	pdfAnswers = append(pdfAnswers, answer)
	return answer
}
