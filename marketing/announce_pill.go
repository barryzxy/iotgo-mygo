package marketing

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnnouncePill is a tagged news link; cue Tap.
func AnnouncePill(tag, text string) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(tag) == "" || strings.TrimSpace(text) == "" {
		panic(fmt.Sprintf("marketing: AnnouncePill %q needs a tag and text", text))
	}
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(text).Style(s.NoShrink(true), s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(1)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	bHot := kit.Hover(b)
	// The hover is read in bindings: a value taken once would freeze the
	// pill on the frame the view was made.
	hover := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Background.Mix(t.SurfaceHover, hover.Get())
	}, ui.Snappy).Get))
	sheen := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 0},
		{At: 1300 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}})
	b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if v := sheen.Get(); v > 0 && v < 1 {
			w := r.H * 2
			p.Fill(ui.Rect{X: r.X - w + (r.W+w)*v, Y: r.Y, W: w, H: r.H}, s.Palette.Accent.Alpha(0.12), 0)
		}
	}))
	kit.Arrive(b, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(tag).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoShrink(true), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
				Accent))
			ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.MinWidth(0), s.MaxWidth(t.Space(80)), s.SingleLine(true))
			// LivePose moves the arrow at paint time, so it follows the
			// spring without rebuilding the style each frame.
			glyph("arrow-right", 14).Style(s.TextColor(s.Palette.TextMuted)).Style(ui.LivePose(func() s.Transform {
				return s.Transform{X: t.Space(0.75) * hover.Get()}
			}))
		})
	})
	b.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("AnnouncePill", "opened")
	})
	return b
}
