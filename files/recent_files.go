package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentFilesOptions word when a file was opened.
type RecentFilesOptions struct {
	FormatDate func(t time.Time) string
}

// RecentFiles lists files by when they were opened; cue Tap.
func RecentFiles(label string, list []FileItem, opened *int, o RecentFilesOptions) ui.Element {
	c := ui.Current()
	validFiles("RecentFiles", label, list)
	if opened == nil || *opened < -1 || *opened >= len(list) {
		panic(fmt.Sprintf("files: RecentFiles %q needs an open index or -1", label))
	}
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 15:04") }
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	root.Children(func() {
		seen := map[string]int{}
		for i, f := range list {
			key := fmt.Sprintf("%q %q", f.Path, f.Name)
			seen[key]++
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(fmt.Sprint(key, seen[key]))
			on := i == *opened
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
			kit.Stagger(root, row, i)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := row.AnimateTo("hover", unit(row.Hovered()), ui.Snappy)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on))
			}, ui.Snappy).Get))
			row.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					fileTile(f, t.Space(8))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						if f.Path != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(f.Path).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						}
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.FormatDate(f.Modified)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					arrow := ui.Icon(icon.Must("arrow-up-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
					arrow.Style(ui.LiveOpacity(hover)).Style(s.Translate(t.Space(1)*(1-hover), 0))
				})
			})
			// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			row.OnClick(func() {
				*opened = i
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("RecentFiles", "opened", "index", i)
			})
		}
	})
	return root
}
