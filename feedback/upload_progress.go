package feedback

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Upload is a file name and progress, 0 to 1.
type Upload struct {
	Name     string
	Progress float64
}

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
var rowMotion = ui.ElementTransition{Animation: &ui.Snappy, Position: true, Exit: &ui.Motion{Collapse: true}}

// UploadProgress is file rows with bars that come and go.
func UploadProgress(uploads []Upload) ui.Element {
	c := ui.Current()
	names := make([]string, len(uploads))
	for i, u := range uploads {
		fraction("UploadProgress", u.Progress)
		if u.Name == "" || slices.Contains(names[:i], u.Name) {
			panic("feedback: UploadProgress needs distinct file names")
		}
		names[i] = u.Name
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	return root.Children(func() {
		for _, u := range uploads {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(u.Name)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, 0).Transition(rowMotion).Children(func() {
				glyph, tint := "file", s.Palette.TextMuted
				if u.Progress == 1 {
					glyph, tint = "circle-check", s.Palette.Success
				}
				ui.Icon(icon.Must(glyph)).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(tint)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
					ui.Row().Children(func() {
						ui.Text(u.Name).Style(s.Grow(1), s.MaxLines(1))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf("%.0f%%", u.Progress*100)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
					})
					Progress(u.Name, u.Progress)
				})
			})
		}
	})
}
