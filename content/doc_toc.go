package content

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Heading is an outline entry; Depth is 0 to 2.
type Heading struct {
	Title string
	Depth int
}

// DocTOCOptions word the outline.
type DocTOCOptions struct{ Title string }

// DocTOC is a page outline; cue Select.
func DocTOC(items []Heading, active *int, o DocTOCOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "On this page")
	titles := make([]string, len(items))
	for i, h := range items {
		if h.Depth < 0 || h.Depth > 2 {
			panic(fmt.Sprintf("content: DocTOC heading %q needs depth 0 to 2", h.Title))
		}
		titles[i] = h.Title
	}
	unique("DocTOC", titles)
	if len(items) == 0 || active == nil || *active < 0 || *active >= len(items) {
		panic(fmt.Sprintf("content: DocTOC %q needs headings and an active one", o.Title))
	}
	t := c.Theme()
	row := t.Space(7)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		list := ui.Column().Style(s.Width(s.Fill))
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		at := list.AnimateTo("marker", float32(*active), ui.Snappy)
		list.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1, H: r.H}, s.Palette.Border, 0)
			p.Fill(ui.Rect{X: r.X, Y: r.Y + at*row + row*0.2, W: t.Space(0.5), H: row * 0.6}, s.Palette.Accent, t.Space(0.25))
		}))
		list.Children(func() {
			for i, h := range items {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(h.Title))
				on := i == *active
				// TODO(mygo 1.0): .Height(row) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.ButtonBase().Label(h.Title).Style(s.Width(s.Fill), s.Height(row), s.Padding(0, t.Space(2), 0, t.Space(3)+float32(h.Depth)*t.Space(3)), s.Align(s.Center), s.Justify(s.Start)).Checked(on)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				ink := t.TextMuted.Mix(t.Text, unit(b.Hovered())).Mix(t.Accent, unit(on))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(b.AnimateColor("ink", ink, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					ui.Text(h.Title).Style(s.FontSize(t.Rem(0.8)), s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				b.OnClick(func() {
					if !on {
						*active = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("DocTOC", "active", "index", i)
					}
				})
			}
		})
	})
	return root
}
