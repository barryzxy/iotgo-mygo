package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniBarOptions tune a MiniBar.
type MiniBarOptions struct {
	Play string
}

// MiniBar is a compact player row with progress.
func MiniBar(track Track, playing *bool, pos *time.Duration, o MiniBarOptions) ui.Element {
	c := ui.Current()
	tracked("MiniBar", track)
	if playing == nil || pos == nil || *pos < 0 || *pos > track.Length {
		panic(fmt.Sprintf("media: MiniBar %q needs state and a position within the track", track.Title))
	}
	def(&o.Play, "Play")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(track.Title)
	at := host(pos)
	return kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2))).Children(func() {
			cover(track.Cover, t.Space(10))
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.Text(track.Title).Style(s.SingleLine(true), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
				kit.Muted(track.Artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
			})
			button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() {
				root.SetChanged()
			})
		})
		// 进度条宽度按 pos 的比例读：装配时不写死，播到哪儿都能跟上。
		ui.Box().Style(s.Height(t.Space(0.5)), s.Background(s.Palette.Accent),
			s.Width(func() s.Length { return s.Percent(100 * float32(at.Get()) / float32(track.Length)) }),
			ui.Animate(&ui.Transition{Width: true, Animation: ui.Snappy}))
	})
}
