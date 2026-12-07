package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Table is one database table; Size is in bytes.
type Table struct {
	Name       string
	Rows, Size int64
}

// TablesOptions word the panel; Row and Rows take a count.
type TablesOptions struct{ Title, Empty, Row, Rows string }

// Tables lists database tables with rows and size; cue Select.
func Tables(tables []Table, selected *string, o TablesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Tables")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Tables %q needs a selection", o.Title))
	}
	names := make([]string, len(tables))
	var largest int64
	for i, tb := range tables {
		if tb.Rows < 0 || tb.Size < 0 {
			panic(fmt.Sprintf("devtools: Tables %q needs non-negative rows and size", tb.Name))
		}
		names[i] = tb.Name
		largest = max(largest, tb.Size)
	}
	if len(tables) > 0 {
		unique("Tables", names)
	}
	def(&o.Empty, "No tables")
	def(&o.Row, "%s row")
	def(&o.Rows, "%s rows")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("database", o.Title, func() { kit.Chip(fmt.Sprint(len(tables)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(tables) == 0 {
				empty("database", o.Empty)
			}
			for i, tb := range tables {
				on := *selected == tb.Name
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(tb.Name)
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(tb.Name).Style(s.Width(s.Fill), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on))
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.08), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						ink := s.Palette.TextMuted
						if on {
							ink = s.Palette.Accent
						}
						tile("table-2", ink, t.Space(8))
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(tb.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							format := o.Rows
							if tb.Rows == 1 {
								format = o.Row
							}
							kit.Muted(fmt.Sprintf(format, number(tb.Rows))).FontSize(t.Rem(0.7)).FillWidth().MinWidth(0).SingleLine()
						})
						// TODO(mygo 1.0): .Width(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(t.Space(18)), s.NoShrink(true), s.Gap(t.Space(0.75)), s.Align(s.End)).Children(func() {
							typography.Bytes(tb.Size).FontSize(t.Rem(0.72)).Shrink(0)
							share := float32(0)
							if largest > 0 {
								share = float32(float64(tb.Size) / float64(largest))
							}
							// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							meter(share, ink).Style(s.Height(t.Space(1)))
						})
					})
				})
				if b.Clicked() && !on {
					*selected = tb.Name
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Tables", "selected", "index", i)
				}
			}
		})
	})
	return root
}
