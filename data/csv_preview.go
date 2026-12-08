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

// CSVPreview tables CSV text; a switch sets the header.
func CSVPreview(label, text string, header *bool, o CSVPreviewOptions) ui.Element {
	c := ui.Current()
	if label == "" || header == nil {
		panic("data: CSVPreview needs a label and a header switch")
	}
	def(&o.Header, "First row is a header")
	def(&o.Column, "Column %d")
	def(&o.Empty, "No rows")
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(label)
	recs, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	last := ui.NewSignal[string]("")
	if text != last.Peek() {
		last.Set(text)
		kit.Log("CSVPreview", "parsed", "rows", len(recs), "failed", err != nil)
	}
	fade := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return root.Children(func() {
		choice.Switch(o.Header, header).OnChange(func() {
			root.SetChanged()
			kit.Log("CSVPreview", "header", "on", *header)
		})
		switch {
		case err != nil:
			ui.Text(err.Error()).Style(s.TextColor(s.Palette.Danger))
			return
		case len(recs) == 0:
			kit.Muted(o.Empty)
			return
		}
		var cols []Column
		for i, name := range recs[0] {
			if !*header || name == "" {
				name = fmt.Sprintf(o.Column, i+1)
			}
			cols = append(cols, Column{Title: name})
		}
		rows := recs
		if *header {
			rows = recs[1:]
		}

		table := frame(label).Transition(fade)
		list := ui.NewSignal(ui.ListState{}).Key(*header)

		table.Children(func() {
			head(table, "CSVPreview", cols, nil, nil)
			body(table, list, len(rows), o.Height, func(i int) {
				line(hovered(false), cols, nil, func(col int) { ui.Text(rows[i][col]).Style(s.SingleLine(true)) })
			})
		})
	})
}
