package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FolderCardOptions word the item count, "%d" taking it.
type FolderCardOptions struct{ Item, Items string }

// FolderCard opens a folder showing its item count; cue Open.
func FolderCard(name string, count int, opened *bool, o FolderCardOptions) ui.Element {
	c := ui.Current()
	if name == "" || count < 0 || opened == nil {
		panic(fmt.Sprintf("files: FolderCard %q needs a name, count and state", name))
	}
	def(&o.Item, "%d item")
	def(&o.Items, "%d items")
	format := o.Items
	if count == 1 {
		format = o.Item
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Lift(kit.Press(ui.ButtonBase().Label(name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(3)), s.Radius(t.Radius)).Checked(*opened)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(root.Hovered())) }, ui.Snappy).Get))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Warning, unit(*opened)) }, ui.Snappy).Get))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			glyph := "folder"
			if *opened {
				glyph = "folder-open"
			}
			// TODO(mygo 1.0): .Background(s.Palette.Warning.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Warning.Alpha(0.14)), s.TextColor(s.Palette.Warning)).
				Children(func() {
					ui.Icon(icon.Must(glyph)).Style(s.Width(22), s.Height(22)).ContentTransition(ui.ContentTransition{})
				})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				ui.Text(name).Style(s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(format, count)).Style(s.FontSize(t.Rem(0.8)))
			})
			ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			ch.Style(s.Translate(ch.AnimateTo("nudge", t.Space(1)*unit(root.Hovered()), ui.Snappy), 0))
		})
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	root.OnClick(func() {
		if !*opened {
			*opened = true
			root.SetChanged()
			sound.Play(sound.Open)
			kit.Log("FolderCard", "opened", "items", count)
		}
	})
	return root
}
