package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThumbsOptions name the zoom slider.
type ThumbsOptions struct{ Zoom string }

// Thumbs shows tiles sized by a zoom slider; cue Tick.
func Thumbs(label string, list []FileItem, zoom *float64, selected *int, o ThumbsOptions) ui.Element {
	c := ui.Current()
	validFiles("Thumbs", label, list)
	unique("Thumbs", label, list)
	if zoom == nil || selected == nil || !(*zoom >= 0.5 && *zoom <= 2) || math.IsInf(*zoom, 0) || *selected < -1 || *selected >= len(list) {
		panic(fmt.Sprintf("files: Thumbs %q needs zoom in [0.5,2] and a selection or -1", label))
	}
	def(&o.Zoom, "Zoom")
	t := c.Theme()
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("images", label, func() {
			// TODO(mygo 1.0): .Width(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(t.Space(40)), style.NoShrink(true), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
				ui.Icon(icon.Must("zoom-out")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
				s := ui.Slider(zoom, 0.5, 2).Label(o.Zoom).Style(style.Grow(1))
				kit.Change(s, sound.Tick, func() {
					root.SetChanged()
					kit.Log("Thumbs", "zoom", "value", *zoom)
				})
				ui.Icon(icon.Must("zoom-in")).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
			})
		})
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		side := root.AnimateTo("side", t.Space(24)*float32(*zoom), ui.Snappy)
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(2)), style.Padding(t.Space(3))).Children(func() {
			for i, f := range list {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fileKey(f))
				on := i == *selected
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(side) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				tile := kit.Press(ui.ButtonBase().Label(f.Name).Style(style.Direction(style.Vertical), style.Gap(t.Space(1.5)), style.Align(style.Center), style.Width(side), style.Padding(t.Space(2)), style.Radius(t.Radius)).Checked(on))
				kit.Stagger(root, tile, i)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				tile.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.Background.Mix(t.SurfaceHover, unit(tile.Hovered())).Mix(style.Palette.Accent.Alpha(0.1), unit(on))
				}, ui.Snappy).Get))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				tile.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
				tile.Children(func() {
					fileTile(f, side*0.55)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(f.Name).Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextAlign(style.Center), style.Width(style.Fill), style.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				tile.OnClick(func() {
					if !on {
						*selected = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Thumbs", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}
