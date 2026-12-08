package typography

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadMoreOptions tune a ReadMore.
type ReadMoreOptions struct {
	// Label names the expand action.
	Label string
}

// ReadMore fades a clamped tail and expands on click.
func ReadMore(text string, lines int, open *ui.Signal[bool], o ReadMoreOptions) ui.Element {
	c := ui.Current()
	if lines <= 0 || open == nil {
		panic("typography: ReadMore needs lines and open state")
	}
	if o.Label == "" {
		o.Label = "Read more"
	}
	t := ui.Untrack(c.Theme)
	spring := ui.Snappy
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: spring, Size: true}))
	return root.Children(func() {
		body := ui.Box().Style(s.Width(s.Fill))
		body.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !open.Peek() {
				h := min(t.Rem(2), r.H)
				g := ui.LinearGradient{From: s.Palette.Background.Alpha(0), To: s.Palette.Background, Angle: 180}
				p.FillGradient(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, g, 0)
			}
		})
		// 渐隐遮罩是 Draw 画的，绘制回调里读信号不记账；开合变了得自己催一帧，
		// 否则遮罩会留在旧状态直到别的东西重绘这块。
		ui.Watch(open.Get, func(_, _ bool) { body.Repaint() })
		body.Children(func() {
			// 折叠与展开是两个元素：s.MaxLines 收 int，0 不是「不限行」而是真的截成 0 行，
			// 所以不能靠把行数改成 0 来解除截断，只能换分支。
			ui.Show(func() bool { return !open.Get() }, func() {
				ui.Text(text).Style(s.Width(s.Fill), s.MaxLines(lines))
			}, func() {
				ui.Text(text).Style(s.Width(s.Fill))
			})
		})
		ui.Show(func() bool { return !open.Get() }, func() {
			button := ui.ButtonBase().Key("more").Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), 0), s.TextColor(s.Palette.Accent),
				// 旧的 Transition(ElementTransition{Exit: &Motion{}}) 在 1.0 是三个属性叠出来的：
				// s.Exit 说它往哪儿去，ui.Animate 说这段路怎么走。只给 Exit，按钮才只在消失时淡出。
				s.Exit(s.Opacity(0)),
				ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true}))
			kit.Press(button).Children(func() { ui.Text(o.Label) })
			kit.Click(button, sound.Tap, func() {
				open.Set(true)
				// 展开是一次值变更，绑 root.OnChange 的调用方要收到；视图不会因此重跑，
				// 变化的分支由 ui.Show 跟着信号自己换。
				root.SetChanged()
				kit.Log("ReadMore", "expanded")
			})
		})
	})
}
