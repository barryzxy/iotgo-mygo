package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallBannerOptions name the join and leave buttons.
type CallBannerOptions struct {
	Join, Leave string
}

// CallBanner is a "call in progress" bar with join.
func CallBanner(title string, joined *bool, o CallBannerOptions) ui.Element {
	c := ui.Current()
	if title == "" || joined == nil {
		panic(fmt.Sprintf("chat: CallBanner %q needs a title and joined", title))
	}
	def(&o.Join, "Join")
	def(&o.Leave, "Leave")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleGroup).Label(title)
	var btn ui.Element
	root.Children(func() {
		// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		beacon := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
			Success.Alpha(0.15)), s.TextColor(s.Palette.
			Success))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		ph := float64(beacon.Loop("pulse", 1500*time.Millisecond, ui.Linear))
		// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
		beacon.Style(ui.LiveOpacity(0.6 + 0.4*float32(math.Sin(2*math.Pi*ph))))
		beacon.Children(func() { ui.Icon(icon.Must("phone")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1), s.SingleLine(true))
		label := o.Join
		if *joined {
			label = o.Leave
		}
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn = kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(*joined))
		bg, fg := t.Accent.Mix(t.AccentHover, unit(btn.Hovered())), s.Palette.AccentText
		if *joined {
			bg, fg = s.Palette.SurfaceHover, s.Palette.Text
		}
		btn.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).
			Children(func() {
				ui.Text(label).Style(s.FontWeight(s.Bold), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			})
	})
	btn.OnClick(func() {
		*joined = !*joined
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("CallBanner", "joined", *joined)
	})
	return root
}
