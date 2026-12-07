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
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(text).Style(s.NoShrink(true), s.Padding(t.Space(1), t.Space(3), t.Space(1), t.Space(1)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := b.AnimateTo("hover", unit(b.Hovered()), ui.Snappy)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	b.Style(s.Background(t.Background.Mix(t.SurfaceHover, hover)))
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	sheen := b.Keyframes("sheen", []ui.Keyframe{{Value: 0}, {At: 400 * time.Millisecond, Value: 0},
		{At: 1300 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}})
	b.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
		if sheen > 0 && sheen < 1 {
			w := r.H * 2
			p.Fill(ui.Rect{X: r.X - w + (r.W+w)*sheen, Y: r.Y, W: w, H: r.H}, s.Palette.Accent.Alpha(0.12), 0)
		}
	}))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(b, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(tag).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoShrink(true), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
				Accent))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(t.Rem(0.8)), s.MinWidth(0), s.MaxWidth(t.Space(80)), s.SingleLine(true))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			glyph("arrow-right", 14).Style(s.TextColor(s.Palette.TextMuted)).Translate(t.Space(0.75)*hover, 0)
		})
	})
	b.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("AnnouncePill", "opened")
	})
	return b
}
