package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QueryResultOptions word the grid; Row and Rows take a count.
type QueryResultOptions struct {
	Title, Row, Rows, Empty, Null string
	Height                        float32
}

// QueryResult is a result grid with count and time.
func QueryResult(columns []string, rows [][]string, elapsed time.Duration, o QueryResultOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Result")
	if len(columns) == 0 || elapsed < 0 || o.Height < 0 {
		panic(fmt.Sprintf("devtools: QueryResult %q needs columns and a non-negative time", o.Title))
	}
	for i, r := range rows {
		if len(r) != len(columns) {
			panic(fmt.Sprintf("devtools: QueryResult %q row %d has %d cells for %d columns", o.Title, i, len(r), len(columns)))
		}
	}
	def(&o.Row, "%s row")
	def(&o.Rows, "%s rows")
	def(&o.Empty, "No rows")
	def(&o.Null, "NULL")
	t := c.Theme()
	if o.Height == 0 {
		o.Height = t.Space(60)
	}
	cell, gap := t.Space(20), t.Space(3)
	// A column is numeric when every non-null cell parses.
	numeric := make([]bool, len(columns))
	for j := range columns {
		numeric[j] = len(rows) > 0
		for _, r := range rows {
			if _, err := strconv.ParseFloat(r[j], 64); err != nil && r[j] != o.Null {
				numeric[j] = false
			}
		}
	}
	root := card().Role(ui.RoleTable)
	root.Children(func() {
		kit.CardHead("table", o.Title, func() {
			format := o.Rows
			if len(rows) == 1 {
				format = o.Row
			}
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				glyph("timer", 12).Style(s.TextColor(s.Palette.TextMuted))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(took(elapsed)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true))
			})
			kit.Chip(fmt.Sprintf(format, number(len(rows))), s.Palette.Accent)
		})
		view := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill))
		seen := view.LayoutBounds().W
		kit.Settle(view, []float32{seen}, func() []float32 { return []float32{view.LayoutBounds().W} })
		view.Children(func() {
			w := max(seen, float32(len(columns))*(cell+gap)-gap+t.Space(6))
			// TODO(mygo 1.0): .Width(w) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(w)).Children(func() {
				line := func(cells []string, head bool) {
					// TODO(mygo 1.0): .Gap(gap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Padding(t.Space(1.5), t.Space(3))).Children(func() {
						for j, v := range cells {
							resultCell(v, cell, head, numeric[j], o.Null)
						}
					})
				}
				// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Background(s.Palette.SurfaceHover.Alpha(0.6)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).
					Children(func() { line(columns, true) })
				if len(rows) == 0 {
					empty("table", o.Empty)
					return
				}
				// TODO(mygo 1.0): .MaxHeight(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				body := ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(o.Height))
				body.Children(func() {
					list := ui.Column().Style(s.Width(s.Fill))
					list.Children(func() {
						for i, r := range rows {
							// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
							c.Key(i)
							stripe := ui.Column().Style(s.Width(s.Fill))
							if i%2 == 1 {
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								stripe.Background(s.Palette.SurfaceHover.Alpha(0.35))
							}
							kit.Stagger(list, stripe, i).Children(func() { line(r, false) })
						}
					})
				})
			})
		})
	})
	return root
}

// resultCell is one grid cell; numeric columns align right.
func resultCell(v string, w float32, head, numeric bool, null string) {
	c := ui.Current()
	t := c.Theme()
	at := s.Start
	if numeric {
		at = s.End
	}
	ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(w), s.Justify(at)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		text := ui.Text(v).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.MinWidth(0), s.SingleLine(true))
		switch {
		case head:
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
			text.Bold().TextColor(s.Palette.TextMuted)
		case v == null:
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			text.TextColor(s.Palette.TextMuted.Alpha(0.7))
		case numeric:
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			text.TextColor(s.Palette.Accent)
		}
	})
}
