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
	t := ui.Untrack(c.Theme)
	ink := [4]s.Color{s.Palette.Warning, s.Palette.Success, s.Palette.Accent, s.Palette.Danger}[o.Tint]
	root := ui.Column().Style(s.Width(t.Space(56)), s.MinHeight(t.Space(44)), s.Gap(t.Space(3)), s.Padding(t.Space(5), t.Space(4), t.Space(4), t.Space(4)), s.Radius(t.Radius*0.5), s.Background(t.Background.Mix(ink, 0.22)), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 6, Spread: 0, Color: s.Palette.
		Text.Alpha(0.1)})).Style(s.Rotate(o.Tilt)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Scale: 0.9, Rotate: o.Tilt * 3}, 0)
	return root.Children(func() {
		ui.Box().Style(s.Width(t.Space(14)), s.Height(t.Space(3)), s.AlignSelf(s.Center), s.Margin(-t.Space(6.5), 0, 0, 0), s.Radius(t.Space(0.5)), s.Background(s.Palette.
			Background.Alpha(0.6)), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border.Alpha(0.4)))
		ui.Text(text).Style(s.FontSize(t.Rem(0.9)), s.LineHeight(1.5), s.TextColor(s.Palette.Text), s.Width(s.Fill), s.Grow(1))
		if o.Author != "" {
			ui.Text(o.Author).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text.Alpha(0.6)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.End), s.SingleLine(true))
		}
	})
}
