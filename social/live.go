package social

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LiveData is one live stream card.
type LiveData struct {
	ID, Title, Streamer string
	Viewers             int
	Cover               ui.ImageSource
}

// LiveOptions word the badge; Viewers formats the grouped count.
type LiveOptions struct{ Live, Viewers string }

// Live shows a live stream card with viewers.
func Live(live LiveData, o LiveOptions) ui.Element {
	c := ui.Current()
	if live.ID == "" || live.Title == "" || live.Streamer == "" || live.Viewers < 0 || live.Cover == nil {
		panic(fmt.Sprintf("social: Live %q needs id, streamer, viewers and cover", live.Title))
	}
	def(&o.Live, "LIVE")
	def(&o.Viewers, "%s watching")
	t := ui.Untrack(c.Theme)
	root := card()
	kit.Lift(root)
	root.Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover)).Children(func() {
			ui.Image(func() ui.ImageSource { return live.Cover }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			ui.Row().Style(s.Position(s.Absolute), s.Left(t.Space(2.5)), s.Top(t.Space(2.5)), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
				Danger), s.TextColor(s.Palette.
				AccentText)).Children(func() {
				dot := ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.AccentText))
				// Loop is made once for as long as the component lasts; LiveOpacity takes the
				// function and fades the dot at paint, so no binding builds a style per frame.
				beat := ui.Loop(1200*time.Millisecond, ui.EaseInOut)
				dot.Style(ui.LiveOpacity(func() float32 { return 0.35 + 0.65*(1-beat.Get()) }))
				ui.Text(o.Live).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			ui.Row().Style(s.Position(s.Absolute), s.Right(t.Space(2.5)), s.Top(t.Space(2.5)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
				Text.Alpha(0.55)), s.TextColor(s.Palette.
				Background)).Children(func() {
				glyph("eye", 12)
				kit.Numeric(fmt.Sprintf(o.Viewers, number(live.Viewers))).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
			ui.Box().Style(s.NoShrink(true), s.Padding(t.Space(0.5)), s.Radius(999), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Danger)).Children(func() {
				avatar(User{ID: live.Streamer, Name: live.Streamer}, t.Space(9))
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
				ui.Text(live.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				kit.Muted(live.Streamer).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
	return root
}
