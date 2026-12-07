package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Achievement shows an icon, name and unlock shine.
func Achievement(name, iconName string, unlocked bool) ui.Element {
	c := ui.Current()
	if name == "" {
		panic("display: Achievement needs a name")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(theme.InsetChip.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	was := ui.Local(root, "was", func() bool { return unlocked })
	run := ui.Local(root, "run", func() uint64 { return 0 })
	if unlocked != *was {
		*was = unlocked
		if unlocked {
			(*run)++
		}
	}
	bg, fg := s.Palette.Surface, s.Palette.TextMuted
	if unlocked {
		bg, fg = s.Palette.Accent.Alpha(0.14), s.Palette.Accent
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get))
	if *run > 0 {
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		shine := root.Keyframes("shine", []ui.Keyframe{{Value: 0}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
			ui.KeyframeOptions{Run: *run})
		root.DrawOver(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if shine < 1 {
				w := r.W / 3
				x := r.X - w + (r.W+2*w)*shine
				g := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
					{Color: s.Palette.AccentText.Alpha(0), At: 0},
					{Color: s.Palette.AccentText.Alpha(0.35), At: 0.5},
					{Color: s.Palette.AccentText.Alpha(0), At: 1},
				}}
				p.FillGradient(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, g, 0)
			}
		}))
	}
	return root.Children(func() {
		ui.Icon(icon.Must(iconName)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(s.FontSize(t.Rem(0.85)))
	})
}
