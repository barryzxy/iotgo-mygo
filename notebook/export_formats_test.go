package notebook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo"
)

func TestExportHTMLPDFDOCX(t *testing.T) {
	now := time.Now()
	a := newTestApp(t)
	lib, one := notes.NewNote(notes.Library{Version: notes.Version}, "", now)
	lib = notes.SetTitle(lib, one.ID, "导出格式", now)
	lib = noteTestBody(lib, one.ID, "一段给导出的字\n")
	openNoteStore(t, a, lib)

	dir := t.TempDir()
	paths := map[string]string{}
	old := pickNoteExportFile
	pickNoteExportFile = func(opts mygo.SaveDialogOptions) (string, error) {
		ext := ".bin"
		if len(opts.Filters) > 0 && len(opts.Filters[0].Extensions) > 0 {
			ext = opts.Filters[0].Extensions[0]
		}
		p := filepath.Join(dir, "out"+ext)
		paths[ext] = p
		return p, nil
	}
	t.Cleanup(func() { pickNoteExportFile = old })

	nw := newNoteWindow(a, View{Selected: one.ID})
	nw.exportNoteHTML()
	nw.exportNoteDOCX()
	nw.pdfPaper = notes.PDFPaperA4
	nw.pdfMarginMM = 18
	nw.pdfFontSize = 11
	nw.commitPDFExport()

	html, err := os.ReadFile(paths[".html"])
	if err != nil || !strings.Contains(string(html), "一段给导出的字") {
		t.Fatalf("html export: err=%v body=%q", err, html)
	}
	pdf, err := os.ReadFile(paths[".pdf"])
	if err != nil || !strings.HasPrefix(string(pdf), "%PDF") {
		t.Fatalf("pdf export: err=%v", err)
	}
	docx, err := os.ReadFile(paths[".docx"])
	if err != nil || !strings.HasPrefix(string(docx), "PK") {
		t.Fatalf("docx export: err=%v", err)
	}
}
