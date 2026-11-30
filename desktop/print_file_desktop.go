//go:build (darwin && !ios) || windows

package main

import (
	"context"
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// pdfPapers are the export's papers in points, as macOS sizes them.
var pdfPapers = map[string][2]float64{
	"A4": {595.28, 841.89}, "A3": {841.89, 1190.55}, "Letter": {612, 792}, "Legal": {612, 1008}, "Tabloid": {792, 1224},
}

// pdfPaper is the paper named in points, A4 for one the app doesn't know.
func pdfPaper(name string) [2]float64 {
	if paper, known := pdfPapers[name]; known {
		return paper
	}
	return pdfPapers["A4"]
}

var desktopPdfFile = &PdfFile{}

// pdfFileServices are what a page's PDF export asks of the app.
func pdfFileServices() []application.Service {
	return []application.Service{application.NewService(desktopPdfFile)}
}

func callingWindow(ctx context.Context) (application.Window, error) {
	window, _ := ctx.Value(application.WindowKey).(application.Window)
	if window == nil {
		return nil, errors.New("no window asked")
	}
	return window, nil
}
