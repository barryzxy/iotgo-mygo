package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoachmarkOptions tune a Coachmark.
type CoachmarkOptions struct {
	GotIt string
}

// Coachmark is one tip at a pulsing anchor.
func Coachmark(anchor ui.Element, title, text string, open *bool, o CoachmarkOptions) ui.Element {
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: Coachmark %q needs open", title))
	}
	def(&o.GotIt, "Got it")
	t := ui.Untrack(ui.Current().Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			ui.AttachTo(anchor, ui.Placement{Side: ui.SideTop, EdgeMargin: 1}, func(ui.Element) {
				dot := ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(3)), s.Radius(999), s.Background(s.Palette.Accent))
				pulse := ui.Loop(1400*time.Millisecond, ui.EaseOut)
				dot.Style(s.BorderWidth(t.Space(0.5)), s.BorderColor(func() s.Color { return s.Palette.Accent.Alpha(0.5 * (1 - pulse.Get())) }), s.ScaleX(func() float32 { return 1 + pulse.Get() }), s.ScaleY(func() float32 { return 1 + pulse.Get() }))
			})
			ui.AttachTo(anchor, ui.Placement{Side: ui.SideBottom, Offset: t.Space(3)}, func(ui.Element) {
				card := ui.Column().Style(s.Width(t.Space(68)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText)).Role(ui.RoleDialog).Label(title)
				card.OnShortcut(0, ui.KeyEscape, func() {
					openSig.Set(false)
					root.SetChanged()
				})
				kit.Arrive(card, s.Transform{Y: -t.Space(2)}, 0).Children(func() {
					ui.Text(title).Style(s.FontWeight(s.Bold))
					ui.Text(text).Style(s.FontSize(t.Rem(0.9)))
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
						b := kit.Press(ui.ButtonBase().Label(o.GotIt).Style(s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius)))
						bHot := wireHover(b)
						b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.AccentText.Alpha(0.16 + 0.1*unit(bHot.Get())) }, ui.Snappy).Get)).
							Children(func() { ui.Text(o.GotIt).Style(s.FontWeight(s.Bold)) })
						b.OnClick(func() {
							openSig.Set(false)
							root.SetChanged()
						})
					})
				})
			})
		})
	})
	moved(openSig, "Coachmark", nil, func() { sound.Play(sound.Close) })
	return root
}
