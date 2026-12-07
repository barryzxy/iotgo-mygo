package content

import (
	"fmt"
	"math"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickyNoteOptions dress a note; zero Tilt leans -2 degrees.
type StickyNoteOptions struct {
	Author string
	Tint   int
	Tilt   float32
}

// StickyNote is a tinted paper note set at a tilt.
func StickyNote(text string, o StickyNoteOptions) ui.Element {
	c := ui.Current()
	if o.Tilt == 0 {
		o.Tilt = -2
	}
	if strings.TrimSpace(text) == "" || o.Tint < 0 || o.Tint > 3 || math.IsNaN(float64(o.Tilt)) || o.Tilt < -8 || o.Tilt > 8 {
		panic(fmt.Sprintf("content: StickyNote %q needs text, tint 0 to 3 and tilt -8 to 8", text))
	}
	t := c.Theme()
	ink := [4]s.Color{s.Palette.Warning, s.Palette.Success, s.Palette.Accent, s.Palette.Danger}[o.Tint]
	// TODO(mygo 1.0): .Width(t.Space(56)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinHeight(t.Space(44)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(t.Background.Mix(ink, 0.22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
	root := ui.Column().Style(s.Width(t.Space(56)), s.MinHeight(t.Space(44)), s.Gap(t.Space(3)), s.Padding(t.Space(5), t.Space(4), t.Space(4), t.Space(4)), s.Radius(t.Radius*0.5), s.Background(t.Background.Mix(ink, 0.22)), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: s.Palette.
		Text.Alpha(0.1)})).Style(s.Rotate(o.Tilt)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.9, Rotate: o.Tilt * 3}, 0)
	return root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Height(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Margin(-t.Space(6.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(s.Palette.Border.Alpha(0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(3)), s.AlignSelf(s.Center), s.Margin(-t.Space(6.5), 0, 0, 0), s.Radius(t.Space(0.5)), s.Background(s.Palette.
			Background.Alpha(0.6)), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border.Alpha(0.4)))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.9)), s.LineHeight(1.5), s.TextColor(s.Palette.Text), s.Width(s.Fill), s.Grow(1))
		if o.Author != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(s.Palette.Text.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Author).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text.Alpha(0.6)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true))
		}
	})
}
