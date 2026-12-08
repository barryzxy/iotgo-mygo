package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ErrorOverlayOptions name the close button.
type ErrorOverlayOptions struct {
	Close string
}

var overlayFade = ui.ElementTransition{Duration: 180 * time.Millisecond, Exit: &ui.Motion{}}

// ErrorOverlay slides a compile error panel down over dimmed content.
func ErrorOverlay(title, detail string, open *bool, o ErrorOverlayOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("code: ErrorOverlay %q needs a title, open and content", title))
	}
	def(&o.Close, "Close")
	t := c.Theme()
	root := ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip), s.Radius(t.Radius))
	height := ui.NewSignal[float32](0)
	if !*open {
		height.Set(0)
	}
	root.Style(s.MinHeight(height.Peek() + t.Space(4)))
	var shut ui.Element
	root.Children(func() {
		// Content gets its own scope beside the overlay's keys.
		ui.Box().Key("content").Style(s.Width(s.Fill)).Children(content)
		if !*open {
			return
		}
		scrim := ui.Box().Key("scrim").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.Background(s.Palette.Background.Alpha(0.7))).Transition(overlayFade)
		kit.Arrive(scrim, s.Transform{}, 0)
		panel := ui.Column().Key("panel").Style(s.Position(s.Absolute), s.Top(t.Space(2)), s.Left(t.Space(2)), s.Right(t.Space(2)), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Danger.Alpha(0.5)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).
			Role(ui.RoleDialog).Label(title).Transition(ui.ElementTransition{Duration: 180 * time.Millisecond, Exit: &ui.Motion{Y: -t.Space(6)}})
		kit.Arrive(panel, s.Transform{Y: -t.Space(6)}, 0)
		panel.Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.Background(s.Palette.
				Danger.Alpha(0.08))).Children(func() {
				ui.Icon(icon.Must("circle-x")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Danger))
				ui.Text(title).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				shut = round(o.Close, "x").Size(t.Space(7), t.Space(7))
			})
			if detail != "" {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(3))).Children(func() {
					for i, line := range linesOf(detail) {
						c.Key(i)
						ink := s.Palette.TextMuted
						if i == 0 {
							ink = s.Palette.Text
						}
						ui.Text(untab(line)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink))
					}
				})
			}
		})
		// The root settles: the panel's exit copy outlives this pass.
		kit.Settle(root, []float32{height.Peek()}, func() []float32 { return []float32{panel.LayoutBounds().H} })
		if h := panel.LayoutBounds().H; h > 0 {
			height.Set(h)
		}
	})
	shut.OnClick(func() {
		if *open {
			*open = false
			root.SetChanged()
			sound.Play(sound.Close)
			kit.Log("ErrorOverlay", "closed")
		}
	})
	return root
}
