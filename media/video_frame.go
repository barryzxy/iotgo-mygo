package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VideoFrameOptions tune a VideoFrame.
type VideoFrameOptions struct {
	Play, Seek string
}

// VideoFrame is a poster with play and controls.
func VideoFrame(label string, poster *ui.Bitmap, pos *time.Duration, total time.Duration, playing *bool, o VideoFrameOptions) ui.Element {
	c := ui.Current()
	pictures("VideoFrame", label, []*ui.Bitmap{poster})
	if pos == nil || playing == nil || total <= 0 || *pos < 0 || *pos > total {
		panic(fmt.Sprintf("media: VideoFrame %q needs a total above 0, a pos within it and state", label))
	}
	def(&o.Play, "Play")
	def(&o.Seek, "Position")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	on := host(playing)
	advance(root, pos, total, playing, "VideoFrame")
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	return root.Children(func() {
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(kit.Shade(0.9))).
			Children(func() {
				shot := ui.Image(poster).Fit(ui.Cover)
				// 放大是跟着播放信号走的姿态：信号一动，绑定自己重算，不用重建这张海报。
				shot.Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill),
					s.Scale(func() float32 { return 1 + 0.03*unit(on.Get()) }),
					ui.Animate(&ui.Transition{Pose: true, Animation: ui.Smooth}))
				// 遮罩只在暂停时在：进出各挂一条姿态，动画仍交给 ui.Animate。
				ui.Show(func() bool { return !on.Get() }, func() {
					wrap := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center),
						s.Exit(s.Scale(1.2)),
						ui.Animate(&ui.Transition{Pose: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}})).Key("overlay")
					kit.Arrive(wrap, s.Transform{Scale: 0.8}, 0).Children(func() {
						b := round(o.Play, "play", t.Space(16))
						bHot := kit.Hover(b)
						b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return kit.Shade(0.45 + 0.15*unit(bHot.Get()))
						}, ui.Snappy).Get), s.TextColor(ink))
						b.OnClick(func() {
							// 打开播放就走同一条信号：遮罩藏起来，时钟开始走。
							on.Set(true)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("VideoFrame", "played")
						})
					})
				})
			})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			playHead(root, on, o.Play, t.Space(10))
			SeekBar(o.Seek, pos, total, total, SeekBarOptions{}).Style(s.Grow(1)).OnChange(func() {
				root.SetChanged()
			})
		})
	})
}
