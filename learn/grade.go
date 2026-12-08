package learn

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GradeOptions word the badge; Letters run A to F.
type GradeOptions struct {
	Label, Score string
	Letters      [5]string
}

// Grade shows a letter grade for a 0–100 score.
func Grade(score float64, o GradeOptions) ui.Element {
	if !(score >= 0 && score <= 100) {
		panic(fmt.Sprintf("learn: Grade %q needs a score of 0 to 100, got %v", o.Label, score))
	}
	def(&o.Score, "%s%%")
	for i, l := range [...]string{"A", "B", "C", "D", "F"} {
		def(&o.Letters[i], l)
	}
	t := ui.Untrack(ui.Current().Theme)
	band := 4
	for i, floor := range []float64{90, 80, 70, 60} {
		if score >= floor {
			band = i
			break
		}
	}
	ink := [...]s.Color{s.Palette.Success, s.Palette.Accent, s.Palette.Warning, t.Warning.Mix(t.Danger, 0.5), s.Palette.Danger}[band]
	shown := math.Floor(score*10) / 10
	text := fmt.Sprintf(o.Score, fmt.Sprint(shown))
	root := ui.Row().Style(s.Gap(t.Space(3)), s.Align(s.Center)).Role(ui.RoleStatus).Label(o.Letters[band])
	root.Children(func() {
		badge := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(16))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*1.5), s.Background(ink.Alpha(0.14)), s.BorderWidth(t.Space(0.5)), s.BorderColor(ink.Alpha(0.5)), s.TextColor(ink)).Key(band)
		kit.Arrive(badge, s.Transform{Scale: 0.5, Rotate: -12}, 0).Children(func() {
			ui.Text(o.Letters[band]).Style(s.FontSize(t.Rem(1.9)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(14)), s.SingleLine(true))
		})
		ui.Column().Style(s.Gap(t.Space(0.5)), s.MinWidth(0)).Children(func() {
			kit.Numeric(text).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{Numeric: true})
			if o.Label != "" {
				kit.Muted(o.Label).Style(s.FontSize(t.Rem(0.74)), s.MaxWidth(t.Space(50)), s.SingleLine(true))
			}
		})
	})
	return root
}
