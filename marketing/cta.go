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

// CTAOptions word the band; Note shows under the action.
type CTAOptions struct{ Note string }

// CTA is a call-to-action band with one action; cue Tap.
func CTA(title, text, act string, o CTAOptions) (root, button ui.Element) {
	c := ui.Current()
	if strings.TrimSpace(title) == "" || strings.TrimSpace(act) == "" {
		panic(fmt.Sprintf("marketing: CTA %q needs a title and an action", title))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(8), t.Space(5)), s.Align(s.Center), s.Overflow(s.Clip), s.BorderWidth(0), s.BorderColor(s.Palette.Border), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText)).Role(ui.RoleGroup)
	drift := root.Keyframes("drift", []ui.Keyframe{{Value: 0}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.Draw(kit.Inside(t.Radius*1.5, func(p *ui.Painter, r ui.Rect) {
		p.FillPath(circle(r.X+r.W*0.92, r.Y+r.H*(0.1+0.1*drift), r.H*0.55), s.Palette.AccentText.Alpha(0.08))
		p.FillPath(circle(r.X+r.W*0.05, r.Y+r.H*(1-0.1*drift), r.H*0.4), s.Palette.AccentText.Alpha(0.06))
	}))
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(ui.Text(title).Style(s.FontSize(t.Rem(1.5)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center)), s.Transform{Y: t.Space(3)}, 0)
		if text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(s.Palette.AccentText.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(110)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(t.Rem(0.9)), s.TextColor(s.Palette.AccentText.Alpha(0.85)), s.Width(s.Fill), s.MaxWidth(t.Space(110)), s.TextAlign(s.Center))
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("act")
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		button = kit.Press(ui.ButtonBase().Label(act).Style(s.NoShrink(true), s.Padding(t.Space(2.5), t.Space(5)), s.Radius(999)))
		hover := button.AnimateTo("hover", unit(button.Hovered()), ui.Snappy)
		button.Background(t.AccentText.Mix(t.SurfaceHover, 0.3*hover)).TextColor(s.Palette.Accent)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(button, s.Transform{Y: t.Space(2)}, 150*time.Millisecond).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(act).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				glyph("arrow-right", 16).Translate(t.Space(0.75)*hover, 0)
			})
		})
		if o.Note != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(s.Palette.AccentText.Alpha(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Note).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.AccentText.Alpha(0.75)), s.Width(s.Fill), s.TextAlign(s.Center))
		}
	})
	if button.Clicked() {
		sound.Play(sound.Tap)
		kit.Log("CTA", "action")
	}
	return root, button
}
