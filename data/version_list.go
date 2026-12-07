package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Version is a named, dated save with a note.
type Version struct{ Name, When, Note string }

// VersionListOptions tune a VersionList.
type VersionListOptions struct {
	// Restore names the button; Current marks the live one.
	Restore, Current string
}

// VersionList lists versions; restoring makes one current.
func VersionList(label string, versions []Version, current *int, o VersionListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(versions) == 0 || current == nil || !valid(*current, len(versions)) {
		panic(fmt.Sprintf("data: VersionList %q needs versions and a current one", label))
	}
	var names []string
	for _, v := range versions {
		names = append(names, v.Name)
	}
	unique("VersionList", label, names)
	def(&o.Restore, "Restore")
	def(&o.Current, "Current")
	t := c.Theme()
	root := frame(label).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	shown := *current
	return root.Children(func() {
		for i, v := range versions {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(v.Name)
			on := i == shown
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetRow.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad()))
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.08 * unit(on)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Text(v.Name).Style(s.FontWeight(s.Bold))
						kit.Muted(v.When)
					})
					if v.Note != "" {
						kit.Muted(v.Note)
					}
				})
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if on {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Current).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
						Success.Alpha(0.12))).ContentTransition(ui.ContentTransition{})
					return
				}
				name := o.Restore + " " + v.Name
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Restore).Style(s.FontSize(t.Rem(0.85)))
				})
				// TODO(mygo 1.0): this handler changes *current, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*current = i
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("VersionList", "restored", "index", i)
				})
			})
		}
	})
}
