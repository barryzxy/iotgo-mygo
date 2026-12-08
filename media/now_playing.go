package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/feedback"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NowPlayingOptions tune a NowPlaying.
type NowPlayingOptions struct{}

// NowPlaying shows a track's cover, title, artist and progress.
func NowPlaying(track Track, pos time.Duration, o NowPlayingOptions) ui.Element {
	c := ui.Current()
	tracked("NowPlaying", track)
	if pos < 0 || pos > track.Length {
		panic(fmt.Sprintf("media: NowPlaying %q needs a position within the track", track.Title))
	}
	t := c.Theme()
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(4)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Label(track.Title)
	return kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		kit.Arrive(cover(track.Cover, t.Space(20)), s.Transform{Scale: 0.9}, 0).Key(track.Title)
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
			ui.Text(track.Title).Style(s.SingleLine(true), s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1))).ContentTransition(ui.ContentTransition{})
			kit.Muted(track.Artist).Style(s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			feedback.Progress(track.Title, pos.Seconds()/track.Length.Seconds()).Style(s.Margin(t.Space(1), 0, 0, 0))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
				kit.Numeric(clock(pos)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
				kit.Numeric(clock(track.Length)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
}
