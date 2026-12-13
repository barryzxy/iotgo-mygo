package notebook

import (
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/barryzxy/iotgo-mygo/overlay"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// exportNotePDF opens the page-format dialog, then writes the PDF.
func (nw *Window) exportNotePDF() {
	if _, ok := nw.a.noteLib.NoteByID(nw.view.Selected); !ok {
		return
	}
	f := nw.view.pdfFormat()
	nw.pdfPaper = f.Paper
	nw.pdfLandscape = f.Landscape
	nw.pdfMarginMM = f.MarginMM
	nw.pdfFontSize = f.FontSize
	nw.pdfAsk = true
	nw.a.redraw()
}

func (nw *Window) pdfExportDialog() {
	if !nw.pdfAsk {
		return
	}
	a := nw.a
	overlay.Modal(a.tr("Export PDF"), &nw.pdfAsk,
		overlay.ModalOptions{
			Close:  a.tr("Cancel"),
			Closed: a.bumpLater,
			Width:  420,
			Footer: func() {
				ui.Row().Style(style.Gap(6), style.Justify(style.End), style.Width(style.Fill)).Children(func() {
					textBtn(a.tr("Cancel"), button.ButtonSoft).OnClick(func() {
						nw.pdfAsk = false
						a.redraw()
					})
					textBtn(a.tr("Export"), button.ButtonSolid).OnClick(func() {
						nw.commitPDFExport()
					})
				})
			},
		}, func() {
			typography.Text(a.tr("Choose the page size and margins before saving."),
				typography.TextOptions{Color: style.Palette.TextMuted}).Style(style.Width(style.Fill), style.Margin(0, 0, 8, 0))

			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill)).Children(func() {
				typography.Text(a.tr("Paper"), typography.TextOptions{}).Style(style.Width(80))
				papers := notes.PDFPapers()
				labels := make([]string, len(papers))
				sel := 0
				for i, p := range papers {
					labels[i] = a.tr(notes.PDFPaperLabel(p))
					if p == nw.pdfPaper {
						sel = i
					}
				}
				noteSegmented("pdf-paper", &sel, func() {
					nw.pdfPaper = papers[sel]
					a.redraw()
				}, labels...)
			})

			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill), style.Margin(8, 0, 0, 0)).Children(func() {
				typography.Text(a.tr("Orientation"), typography.TextOptions{}).Style(style.Width(80))
				ori := 0
				if nw.pdfLandscape {
					ori = 1
				}
				noteSegmented("pdf-ori", &ori, func() {
					nw.pdfLandscape = ori == 1
					a.redraw()
				}, a.tr("Portrait"), a.tr("Landscape"))
			})

			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill), style.Margin(8, 0, 0, 0)).Children(func() {
				typography.Text(a.tr("Margin"), typography.TextOptions{}).Style(style.Width(80))
				margins := []float64{12, 18, 25}
				sel := 1
				for i, m := range margins {
					if m == nw.pdfMarginMM {
						sel = i
					}
				}
				labels := make([]string, len(margins))
				for i, m := range margins {
					labels[i] = a.trf("%s mm", strconv.FormatFloat(m, 'f', 0, 64))
				}
				noteSegmented("pdf-margin", &sel, func() {
					nw.pdfMarginMM = margins[sel]
					a.redraw()
				}, labels...)
			})

			ui.Row().Style(style.Gap(8), style.Align(style.Center), style.Width(style.Fill), style.Margin(8, 0, 0, 0)).Children(func() {
				typography.Text(a.tr("Font Size"), typography.TextOptions{}).Style(style.Width(80))
				sizes := []float64{9, 11, 14, 18}
				sel := 1
				for i, s := range sizes {
					if s == nw.pdfFontSize {
						sel = i
					}
				}
				labels := make([]string, len(sizes))
				for i, s := range sizes {
					labels[i] = a.trf("%s pt", strconv.FormatFloat(s, 'f', 0, 64))
				}
				noteSegmented("pdf-font", &sel, func() {
					nw.pdfFontSize = sizes[sel]
					a.redraw()
				}, labels...)
			})
		})
}

func (nw *Window) commitPDFExport() {
	a := nw.a
	id := nw.view.Selected
	n, ok := a.noteScreenLibrary().NoteByID(id)
	if !ok {
		nw.pdfAsk = false
		return
	}
	nw.view.PDFPaper = nw.pdfPaper
	nw.view.PDFLandscape = nw.pdfLandscape
	nw.view.PDFMarginMM = nw.pdfMarginMM
	nw.view.PDFFontSize = nw.pdfFontSize
	nw.viewChanged()
	nw.pdfAsk = false

	base := notes.ExportFilename(n.Title)
	base = strings.TrimSuffix(base, ".md") + ".pdf"
	path, err := a.saveDialog(a.tr("Export PDF"), base, a.tr("PDF File"), ".pdf")
	if err != nil || path == "" {
		return
	}
	md := notes.NoteContent(a.noteStoreRoot(), n)
	data, err := notes.NotePDFWith(n.Title, md, nw.view.pdfFormat())
	if err != nil {
		nw.say(err.Error())
		return
	}
	nw.noteWriteFile(path, data, 1)
}
