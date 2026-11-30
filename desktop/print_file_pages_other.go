//go:build !windows

package main

import "net/http"

// pdfPrintPath and pdfPrintPages serve the Windows app's PDF export alone
// (print_file_windows.go).
const pdfPrintPath = "/leafen-print/"

func pdfPrintPages() http.Handler { return nil }
