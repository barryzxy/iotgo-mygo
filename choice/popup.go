package choice

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var quick = ui.Animation{Duration: 120 * time.Millisecond}

type popupCue struct{}

// trigger styles a button that opens a popup below it.
func trigger(b ui.Element, open *ui.Signal[bool], width float32, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Watch(open.Get, func(now, prev bool) {
		if now == prev {
			return
		}
		if now {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
	})
	floor := t.Space(35)
	if width > 0 {
		floor = min(floor, width)
	}
	turn := ui.AnimateTo(func() float32 { return 180 * unit(open.Get()) }, ui.Snappy)
	b.Style(
		s.Justify(s.SpaceBetween), s.MinWidth(floor), s.Gap(t.Space(2)),
		s.Padding(theme.ControlPadY(), t.Space(3)), s.Radius(t.Radius),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Dynamic(func() s.Attr {
			return s.Of(
				s.Background(s.Palette.Surface),
				s.Hover(s.Background(s.Palette.SurfaceHover)),
				s.Pressed(s.Background(s.Palette.SurfacePressed)),
			)
		}),
		ui.Animate(&ui.Transition{Colors: true, Animation: quick}),
	)
	if width > 0 {
		b.Style(s.Width(width))
	}
	return b.Children(func() {
		content()
		ui.Icon(icon.Must("chevron-down")).Style(
			s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.TextMuted),
			s.Rotate(func() float32 { return turn.Get() }),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}),
		)
	})
}

func panel(p ui.Element) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	p.Style(s.Margin(t.Space(1), 0, 0, 0), s.Padding(t.Space(1)), s.Radius(t.Radius+2), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 6, Blur: 20, Spread: 0, Color: kit.Shade(0.18)}))
	return kit.Arrive(p, s.Transform{Y: -4, Scale: 0.96}, 0)
}

func optionList(fn func()) ui.Element {
	c := ui.Current()
	return ui.ScrollView().Style(s.Width(s.Fill), s.MinWidth(s.Fill), s.MaxHeight(ui.Untrack(c.Theme).Space(72))).Children(fn)
}

func entry(item ui.Element, label string, chosen, hot func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	item.Style(s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))
	item.Style(s.Dynamic(func() s.Attr {
		if hot() {
			return s.Of(s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
		}
		return s.Of(s.TextColor(s.Palette.Text))
	}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
	k := ui.AnimateTo(func() float32 { return unit(chosen()) }, ui.Bouncy)
	return item.Children(func() {
		ui.Text(label).Style(s.SingleLine(true), s.Grow(1))
		ui.Icon(icon.Must("check")).Style(
			s.Width(theme.IconSizePx), s.Height(theme.IconSizePx),
			s.Scale(func() float32 { return k.Get() }), ui.LiveOpacity(func() float32 { return min(max(k.Get(), 0), 1) }),
			ui.Animate(&ui.Transition{Pose: true, Animation: ui.Bouncy}),
		)
	})
}
