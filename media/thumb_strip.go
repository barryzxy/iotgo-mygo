package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThumbStripOptions tune a ThumbStrip.
type ThumbStripOptions struct {
	// Height of the main image; zero gives the default.
	Height float32
	// Item names a thumbnail by number; "Photo %d" by default.
	Item string
}

// ThumbStrip shows the image at picked by its thumbnail.
func ThumbStrip(label string, images []*ui.Bitmap, at *int, o ThumbStripOptions) ui.Element {
	c := ui.Current()
	pictures("ThumbStrip", label, images)
	chosen("ThumbStrip", label, at, 0, len(images))
	t := ui.Untrack(c.Theme)
	size("ThumbStrip", label, &o.Height, t.Space(56))
	def(&o.Item, "Photo %d")
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	sel := host(at)
	pick := func(i int) {
		if i < 0 || i >= len(images) || i == sel.Peek() {
			return
		}
		sel.Set(i)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ThumbStrip", "picked", "index", i)
	}
	_, _, prev, next := ends()
	return root.Children(func() {
		main := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface))
		strip := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal)
		strip.OnShortcut(0, prev, func() { pick(sel.Peek() - 1) })
		strip.OnShortcut(0, next, func() { pick(sel.Peek() + 1) })
		strip.Children(func() {
			for i, img := range images {
				i, img := i, img
				name := fmt.Sprintf(o.Item, i+1)
				b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(16)), s.Height(t.Space(12))).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip))).Key(i)
				hot := kit.Hover(b)
				b.Children(func() { ui.Image(img).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
				b.OnClick(func() { pick(i) })
				// 选中边与明暗都读信号：换一张时边框与透明度一起补间，不用重挂。
				b.Checked(func() bool { return i == sel.Get() }).
					Style(s.BorderWidth(2), s.BorderColor(func() s.Color {
						if i == sel.Get() {
							return s.Palette.Accent
						}
						return s.Color{}
					}), s.Opacity(func() float32 {
						return min(1, 0.55+0.3*unit(hot.Get())+0.45*unit(i == sel.Get()))
					}), ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Snappy}))
			}
		})
		main.Children(func() {
			// 大图跟着选中的 key 交接：旧的淡出、新的淡入，与旧 Transition 同观感。
			ui.DynamicOn(func() int { return sel.Get() }, func(i int) {
				ui.Image(images[i]).Label(fmt.Sprintf(o.Item, i+1)).Key(i).
					Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
						ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}}))
			})
		})
	})
}
