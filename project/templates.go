package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Template is one project template; Icon is optional.
type Template struct {
	Title, Description, Icon string
}

// Templates shows template cards; cue Select.
func Templates(templates []Template, selected *int) ui.Element {
	c := ui.Current()
	if len(templates) == 0 || selected == nil || *selected < -1 || *selected >= len(templates) {
		panic("project: Templates needs templates and a selection in range")
	}
	titles := make([]string, len(templates))
	for i, template := range templates {
		if template.Description == "" {
			panic(fmt.Sprintf("project: Templates %q needs a description", template.Title))
		}
		titles[i] = template.Title
	}
	unique("Templates", titles)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(2, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, template := range templates {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(template.Title)
			on := i == *selected
			mark := template.Icon
			if mark == "" {
				mark = "layout-template"
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(template.Title).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius)).Checked(on))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, 0.5*unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.08), unit(on))
			}, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					tile(mark, s.Palette.Accent)
					ui.Box().Style(s.Grow(1))
					c.Key(on)
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if on {
						badge := ui.Box().Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(badge, s.Transform{Scale: 0.4}, 0).Children(func() {
							glyph("check", 12)
						})
					}
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(template.Title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(template.Description).Style(s.FontSize(t.Rem(0.72)), s.Wrap(true), s.Width(s.Fill))
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if !on {
					*selected = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Templates", "selected", "index", i)
				}
			})
		}
	})
	return root
}
