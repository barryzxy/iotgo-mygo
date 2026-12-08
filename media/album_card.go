package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AlbumCardOptions tune an AlbumCard.
type AlbumCardOptions struct {
	Play string
	// Width of the card; zero gives the default.
	Width float32
}

// AlbumCard is a cover whose play button rises.
func AlbumCard(title, artist string, art *ui.Bitmap, playing *bool, o AlbumCardOptions) ui.Element {
	c := ui.Current()
	if title == "" || playing == nil {
		panic(fmt.Sprintf("media: AlbumCard %q needs a title and state", title))
	}
	def(&o.Play, "Play")
	t := ui.Untrack(c.Theme)
	size("AlbumCard", title, &o.Width, t.Space(44))
	root := kit.Lift(ui.Column().Style(s.Width(o.Width), s.Gap(t.Space(2))).Label(title))
	rootHot := kit.Hover(root)
	on := host(playing)
	return root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.AspectRatio(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
			cover(art, o.Width).Style(s.ColumnStart(1), s.RowStart(1))
			wrap := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.End), s.JustifySelf(s.End), s.Padding(t.Space(2)))
			wrap.Children(func() {
				play := button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play})
				play.OnChange(func() {
					root.SetChanged()
					kit.Log("AlbumCard", "toggled", "playing", on.Peek())
				})
				// 悬停、播放中或按钮拿到焦点都能把它托起来：三者都读在绑定里，
				// 焦点一移开就会自己落回去。
				wrap.Style(s.Y(func() float32 {
					return t.Space(3) * (1 - unit(rootHot.Get() || play.Focused() || on.Get()))
				}), ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
			})
		})
		ui.Text(title).Style(s.SingleLine(true), s.FontWeight(s.Bold))
		kit.Muted(artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
	})
}
