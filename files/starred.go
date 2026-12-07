package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarredOptions name the star toggles.
type StarredOptions struct{ Star, Unstar string }

// Starred lists files with popping star toggles; cue Toggle.
func Starred(label string, list []FileItem, starred *[]bool, o StarredOptions) ui.Element {
	c := ui.Current()
	validFiles("Starred", label, list)
	unique("Starred", label, list)
	if starred == nil || len(*starred) != len(list) {
		panic(fmt.Sprintf("files: Starred %q needs one flag per file", label))
	}
	def(&o.Star, "Star")
	def(&o.Unstar, "Unstar")
	t := c.Theme()
	count := 0
	for _, s := range *starred {
		if s {
			count++
		}
	}
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("star", label, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(strconv.Itoa(count)).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.Warning), style.FontWeight(style.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1))).Children(func() {
			for i, f := range list {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fileKey(f))
				on := (*starred)[i]
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(2)), style.Radius(t.Radius))
				kit.Stagger(root, row, i).Children(func() {
					fileTile(f, t.Space(7))
					ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(f.Name).Style(style.FontSize(t.Rem(0.85)), style.Width(style.Fill), style.SingleLine(true))
						if f.Path != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(f.Path).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.SingleLine(true))
						}
					})
					name := o.Star + " " + f.Name
					if on {
						name = o.Unstar + " " + f.Name
					}
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return style.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(style.Palette.Warning.Alpha(0.14), unit(on))
					}, ui.Snappy).Get))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Warning, unit(on)) }, ui.Snappy).Get))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					pop := b.AnimateTo("pop", unit(on), ui.Bouncy)
					b.Children(func() {
						star := ui.Icon(icon.Must("star")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						star.Style(style.ScaleX(1+0.15*pop*(1-pop)*4), style.ScaleY(1+0.15*pop*(1-pop)*4))
					})
					// TODO(mygo 1.0): this handler changes (*starred)[i], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						(*starred)[i] = !on
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Starred", "toggled", "index", i, "starred", !on)
					})
				})
			}
		})
	})
	return root
}
