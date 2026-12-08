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
	root = card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(8), t.Space(5)), s.Align(s.Center), s.Overflow(s.Clip), s.BorderWidth(0), s.BorderColor(s.Palette.Border), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText)).Role(ui.RoleGroup)
	// The drift is made once and read at paint time, so the glow settles
	// without rebuilding the card's painter.
	drift := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 1200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.Draw(kit.Inside(t.Radius*1.5, func(p *ui.Painter, r ui.Rect) {
		d := drift.Get()
		p.FillPath(circle(r.X+r.W*0.92, r.Y+r.H*(0.1+0.1*d), r.H*0.55), s.Palette.AccentText.Alpha(0.08))
		p.FillPath(circle(r.X+r.W*0.05, r.Y+r.H*(1-0.1*d), r.H*0.4), s.Palette.AccentText.Alpha(0.06))
	}))
	root.Children(func() {
		kit.Arrive(ui.Text(title).Style(s.FontSize(t.Rem(1.5)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center)), s.Transform{Y: t.Space(3)}, 0)
		if text != "" {
			ui.Text(text).Style(s.FontSize(t.Rem(0.9)), s.TextColor(s.Palette.AccentText.Alpha(0.85)), s.Width(s.Fill), s.MaxWidth(t.Space(110)), s.TextAlign(s.Center))
		}
		button = kit.Press(ui.ButtonBase().Label(act).Style(s.NoShrink(true), s.Padding(t.Space(2.5), t.Space(5)), s.Radius(999))).Key("act")
		bHot := kit.Hover(button)
		hover := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy)
		button.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.AccentText.Mix(t.SurfaceHover, 0.3*hover.Get())
		}, ui.Snappy).Get)).Style(s.TextColor(s.Palette.Accent))
		kit.Arrive(button, s.Transform{Y: t.Space(2)}, 150*time.Millisecond).Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				ui.Text(act).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
				glyph("arrow-right", 16).Style(ui.LivePose(func() s.Transform { return s.Transform{X: t.Space(0.75) * hover.Get()} }))
			})
		})
		if o.Note != "" {
			ui.Text(o.Note).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.AccentText.Alpha(0.75)), s.Width(s.Fill), s.TextAlign(s.Center))
		}
	})
	button.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("CTA", "action")
	})
	return root, button
}
