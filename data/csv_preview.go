package data

import (
	"encoding/csv"
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CSVPreviewOptions tune a CSVPreview.
type CSVPreviewOptions struct {
	// Header names the switch; Column takes the number.
	Header, Column, Empty string
	// Height scrolls the rows within it; zero shows them all.
	Height float32
}

// CSVPreview tables CSV text; a switch sets the header. The text is the
// host's, read again as it changes: a preview handed its text as a value
// would keep showing the first text in 1.0, where a view is built once.
func CSVPreview(label string, text *string, header *bool, o CSVPreviewOptions) ui.Element {
	c := ui.Current()
	if label == "" || text == nil || header == nil {
		panic("data: CSVPreview needs a label and a header switch")
	}
	def(&o.Header, "First row is a header")
	def(&o.Column, "Column %d")
	def(&o.Empty, "No rows")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(label)
	// heads and body read the switch and the text as they paint: the table is
	// made anew when the first row either names the columns or becomes a row,
	// and when the text itself changes.
	heads, bodySig := host(header), host(text)
	type preview struct {
		text  string
		named bool
	}
	return root.Children(func() {
		choice.Switch(o.Header, header).OnChange(func() {
			kit.Log("CSVPreview", "header", "on", *header)
		})
		ui.DynamicOn(func() preview { return preview{bodySig.Get(), heads.Get()} }, func(p preview) {
			recs, err := csv.NewReader(strings.NewReader(p.text)).ReadAll()
			kit.Log("CSVPreview", "parsed", "rows", len(recs), "failed", err != nil)
			if err != nil {
				ui.Text(err.Error()).Style(s.TextColor(s.Palette.Danger))
				return
			}
			if len(recs) == 0 {
				kit.Muted(o.Empty)
				return
			}
			var cols []Column
			for i, name := range recs[0] {
				if !p.named || name == "" {
					name = fmt.Sprintf(o.Column, i+1)
				}
				cols = append(cols, Column{Title: name})
			}
			rows := recs
			if p.named {
				rows = recs[1:]
			}
			table := frame(label).Style(kit.Enter)
			table.Children(func() {
				head(table, "CSVPreview", cols, nil, nil)
				bodyRows(table, len(rows), o.Height, rows, cols)
			})
		})
	})
}

// bodyRows lays the preview's rows out: the body of a table, its cells read
// from the parsed records.
func bodyRows(table ui.Element, n int, h float32, rows [][]string, cols []Column) {
	body(table, n, h, picks{}, func(i int) {
		line(hovered(nil), cols, nil, func(col int) { ui.Text(rows[i][col]).Style(s.SingleLine(true)) })
	})
}
