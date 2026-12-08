package media

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageStackOptions tune an ImageStack.
type ImageStackOptions struct {
	// Size is a card's width; zero gives the default.
	Size float32
}

// ImageStack fans images; a click brings the next forward.
func ImageStack(label string, images []*ui.Bitmap, top *int, o ImageStackOptions) ui.Element {
	c := ui.Current()
	pictures("ImageStack", label, images)
	chosen("ImageStack", label, top, 0, len(images))
	t := ui.Untrack(c.Theme)
	size("ImageStack", label, &o.Size, t.Space(40))
	n, sz := len(images), o.Size
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.Padding(t.Space(8), t.Space(14)), s.Align(s.Center), s.Justify(s.Center)))
	root.OnClick(func() {
		if n > 1 {
			*top = (*top + 1) % n
			root.SetChanged()
			sound.Play(sound.Swipe)
			kit.Log("ImageStack", "cycled", "index", *top)
		}
	})
	// 牌序跟着 top 走：换一张就把整摞重新排，键按图片给，姿态才接得上。
	at := host(top)
	// 每张图自己的位次住进一条动画值：换一张时它从占的位子浮到新位子，
	// 卡片因此是扇形挪位，而不是原地换脸（常量姿态的补间不会动，必须
	// 有一个值在变）。
	seat := make([]*ui.Animated, len(images))
	for i := range seat {
		i := i
		seat[i] = ui.AnimateTo(func() float32 { return float32((i - at.Get() + len(images)) % len(images)) }, ui.Snappy)
	}
	return root.Children(func() {
		ui.DynamicOn(at.Get, func(shown int) {
			ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1)))).Children(func() {
				// 从最后一张画到最前一张：叠放次序由作画的先后给，前面那张压在上面。
				for k := n - 1; k >= 0; k-- {
					i := (shown + k) % n
					card := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(t.Radius), s.Overflow(s.Clip), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.
						Surface), s.Shadow(s.BoxShadow{X: 0, Y: t.Space(1), Blur: t.Space(3), Spread: 0, Color: kit.Shade(0.12)})).Style(s.Width(sz), s.Height(sz*0.75),
						s.Pose(func() s.Transform {
							d := seat[i].Get()
							side, fan := float32(1), (d+1)/2
							if int(d)%2 == 1 {
								side = -1
							}
							return s.Transform{Rotate: side * fan * 6, X: side * fan * t.Space(5), Scale: 1 - d*0.04}
						}))
					card.Key(i).
						Children(func() { ui.Image(images[i]).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
				}
			})
		})
	})
}
