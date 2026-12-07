package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WatchersOptions word the toggle; You joins the avatars while watching.
type WatchersOptions struct{ Watch, Watching, You, One, Many, None string }

// Watchers toggles watching and shows avatars; cue Toggle.
func Watchers(people []string, watching *bool, o WatchersOptions) ui.Element {
	c := ui.Current()
	if watching == nil {
		panic("project: Watchers needs watching state")
	}
	def(&o.Watch, "Watch")
	def(&o.Watching, "Watching")
	def(&o.You, "You")
	def(&o.One, "1 watcher")
	def(&o.Many, "%d watchers")
	def(&o.None, "No watchers yet")
	unique("Watchers", append([]string{o.You}, people...))
	t := c.Theme()
	names := people
	if *watching {
		names = append([]string{o.You}, people...)
	}
	count := o.None
	switch {
	case len(names) == 1:
		count = o.One
	case len(names) > 1:
		count = fmt.Sprintf(o.Many, len(names))
	}
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)))
	root.Children(func() {
		if len(names) > 0 {
			display.AvatarGroup(names, display.AvatarGroupOptions{Max: 4})
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(count).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		name, mark := o.Watch, "eye"
		if *watching {
			name, mark = o.Watching, "eye-off"
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("toggle")
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(name).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.NoShrink(true)).Checked(*watching))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.14), unit(*watching)), ui.Snappy))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, unit(*watching)), ui.Snappy))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.TextColor(b.AnimateColor("ink", t.Text.Mix(t.Accent, unit(*watching)), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				c.Key(*watching)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph(mark, 14), s.Transform{Scale: 0.6}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *watching, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*watching = !*watching
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Watchers", "toggled", "watching", *watching)
		})
	})
	return root
}
