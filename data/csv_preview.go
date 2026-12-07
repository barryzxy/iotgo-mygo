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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup).Label(label)
	recs, err := csv.NewReader(strings.NewReader(text)).ReadAll()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.NewSignal[string]("")
	if text != last.Peek() {
		last.Set(text)
		kit.Log("CSVPreview", "parsed", "rows", len(recs), "failed", err != nil)
	}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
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
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*header)
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		table := frame(label).Transition(fade)
		// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		list := ui.NewSignal(ui.ListState{})
		table.Children(func() {
			head(table, "CSVPreview", cols, nil, nil)
			body(table, list, len(rows), o.Height, func(i int) {
				line(hovered(false), cols, nil, func(col int) { ui.Text(rows[i][col]).Style(s.SingleLine(true)) })
			})
		})
	})
}
