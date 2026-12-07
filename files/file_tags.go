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

// FileTags toggles colored file tags, checked when on; cue Toggle.
func FileTags(label string, tags []string, selected *[]bool) ui.Element {
	c := ui.Current()
	if label == "" || len(tags) == 0 || selected == nil || len(*selected) != len(tags) {
		panic(fmt.Sprintf("files: FileTags %q needs tags and one flag each", label))
	}
	seen := map[string]bool{}
	for _, tag := range tags {
		if tag == "" || seen[tag] {
			panic(fmt.Sprintf("files: FileTags %q needs unique tags", label))
		}
		seen[tag] = true
	}
	t := c.Theme()
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger, s.Palette.TextMuted}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, tag := range tags {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(tag)
			ink := inks[i%len(inks)]
			on := (*selected)[i]
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(tag).Tooltip(tag).Style(s.Padding(t.Space(1), t.Space(2.5), t.Space(1), t.Space(2)), s.Radius(999)).Checked(on))
			kit.Stagger(root, b, i)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.14), unit(on))
			}, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(on)) }, ui.Snappy).Get))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			k := b.AnimateTo("on", unit(on), ui.Bouncy)
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(t.Space(3.5)), s.Height(t.Space(3.5))).Children(func() {
						// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						dot := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(999), s.Background(ink)).Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5)))
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						dot.Style(s.ScaleX(1-k), s.ScaleY(1-k))
						// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Opacity(min(1, k)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Icon(icon.Must("check")).Style(s.ColumnStart(1), s.RowStart(1), s.TextColor(ink), s.Opacity(min(1, k))).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.ScaleX(k), s.ScaleY(k))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(tag).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				})
			})
			// TODO(mygo 1.0): this handler changes (*selected)[i], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				(*selected)[i] = !on
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("FileTags", "toggled", "index", i, "selected", !on)
			})
		}
	})
	return root
}
