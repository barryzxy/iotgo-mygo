package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spaces are workspace dots; the current one widens; cue Select.
func Spaces(names []string, current *int) ui.Element {
	c := ui.Current()
	unique("Spaces", names)
	if len(names) == 0 || current == nil || *current < 0 || *current >= len(names) {
		panic(fmt.Sprintf("desktop: Spaces needs workspaces and a current one, got %d", len(names)))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999), s.Background(s.Palette.
		SurfaceHover), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleTabList)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.9}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			for i, name := range names {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(name))
				on := i == *current
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.ButtonBase().Label(name).Role(ui.RoleTab).Checked(on).Style(s.Padding(t.Space(1), 0), s.Align(s.Center), s.Justify(s.Center))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				w := b.AnimateTo("width", t.Space(2.5)+t.Space(5.5)*unit(on), ui.Snappy)
				b.Children(func() {
					d := ui.Box().Size(w, t.Space(2.5)).Style(s.Radius(999))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					d.Background(d.AnimateColor("dot", s.Palette.TextMuted.Alpha(0.4+0.4*unit(b.Hovered())).Mix(t.Accent, unit(on)), ui.Snappy))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*current = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Spaces", "current", "index", i)
				}
			}
		})
		c.Key(strconv.Quote(names[*current]))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(ui.Text(names[*current]).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true)), s.Transform{X: t.Space(1)}, 0)
	})
}
