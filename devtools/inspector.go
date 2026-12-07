package devtools

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Node is one element in an inspected tree.
type Node struct {
	ID, Tag  string
	Props    []Attr
	Children []Node
}

// InspectorOptions word the panel; Label takes tag and ID.
type InspectorOptions struct{ Title, Label, Props, Pick, None string }

// Inspector shows an element tree and props; cue Select.
func Inspector(root Node, selected *string, o InspectorOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Inspector")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Inspector %q needs a selection", o.Title))
	}
	type row struct {
		n     Node
		depth int
	}
	var rows []row
	var walk func(n Node, depth int)
	walk = func(n Node, depth int) {
		if strings.TrimSpace(n.Tag) == "" {
			panic(fmt.Sprintf("devtools: Inspector %q node %q needs a tag", o.Title, n.ID))
		}
		rows = append(rows, row{n, depth})
		for _, k := range n.Children {
			walk(k, depth+1)
		}
	}
	walk(root, 0)
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.n.ID
	}
	unique("Inspector", ids)
	def(&o.Label, "%s %s")
	def(&o.Props, "Props")
	def(&o.Pick, "Pick an element to see its props")
	def(&o.None, "No props")
	t := c.Theme()
	box := card().Role(ui.RoleTree)
	box.Children(func() {
		kit.CardHead("code-xml", o.Title, func() { kit.Chip(fmt.Sprint(len(rows)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, r := range rows {
				on := *selected == r.n.ID
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(r.n.ID)
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, r.n.Tag, r.n.ID)).Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(1), t.Space(2)+t.Space(4)*float32(r.depth)), s.Radius(t.Radius)).Checked(on))
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.RichText(func() {
							ui.Text("<").Style(s.TextColor(s.Palette.TextMuted))
							ui.Text(r.n.Tag).Style(s.TextColor(s.Palette.Accent), s.FontWeight(700))
							ui.Text(">").Style(s.TextColor(s.Palette.TextMuted))
						}).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
						if len(r.n.Props) > 0 {
							p := r.n.Props[0]
							kit.Muted(p.Key + "=" + p.Value).Font("monospace").FontSize(t.Rem(0.7)).Grow(1).MinWidth(0).SingleLine()
						}
					})
				})
				if b.Clicked() && !on {
					*selected = r.n.ID
					box.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Inspector", "selected", "index", i, "depth", r.depth)
				}
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			kit.Muted(o.Props).FontSize(t.Rem(0.7)).Bold()
			picked := -1
			for i, r := range rows {
				if r.n.ID == *selected {
					picked = i
				}
			}
			if picked < 0 {
				kit.Muted(o.Pick).FontSize(t.Rem(0.75)).Wrap()
				return
			}
			n := rows[picked].n
			c.Key(n.ID)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			panel := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Y: t.Space(1)}, 0).Children(func() {
				if len(n.Props) == 0 {
					kit.Muted(o.None).FontSize(t.Rem(0.75))
				}
				for _, p := range n.Props {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
						kit.Muted(p.Key).Font("monospace").FontSize(t.Rem(0.72)).Width(t.Space(24)).Shrink(0).SingleLine()
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(valueInk(t, p.Value)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.TextColor(valueInk(t, p.Value)), s.Grow(1), s.MinWidth(0))
					})
				}
			})
		})
	})
	return box
}
