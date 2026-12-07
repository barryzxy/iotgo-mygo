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
	root := kit.Card().FillWidth().Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("star", label, func() {
			kit.Numeric(strconv.Itoa(count)).FontSize(t.Rem(0.75)).TextColor(style.Palette.Warning).Bold().ContentTransition(ui.ContentTransition{Numeric: true})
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
							kit.Muted(f.Path).FontSize(t.Rem(0.7)).FillWidth().SingleLine()
						}
					})
					name := o.Star + " " + f.Name
					if on {
						name = o.Unstar + " " + f.Name
					}
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Size(t.Space(8), t.Space(8)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)).Checked(on))
					b.Background(b.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(b.Hovered())).Mix(style.Palette.Warning.Alpha(0.14), unit(on)), ui.Snappy))
					b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Warning, unit(on)), ui.Snappy))
					pop := b.AnimateTo("pop", unit(on), ui.Bouncy)
					b.Children(func() {
						star := ui.Icon(icon.Must("star")).Size(theme.IconSizePx, theme.IconSizePx)
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						star.Scale(1+0.15*pop*(1-pop)*4, 1+0.15*pop*(1-pop)*4)
					})
					if b.Clicked() {
						(*starred)[i] = !on
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Starred", "toggled", "index", i, "starred", !on)
					}
				})
			}
		})
	})
	return root
}
