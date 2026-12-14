package agent

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReasoningOptions tune a Reasoning panel.
type ReasoningOptions struct {
	// Took 是the thinking time; zero shows Title alone。
	Took time.Duration
	// Title 是the plain header; Format words it with Took。
	Title, Format string
}

// Reasoning 是a collapsible reasoning panel; height springs。
func Reasoning(body string, open *bool, o ReasoningOptions) ui.Element {
	c := ui.Current()
	if body == "" || open == nil || o.Took < 0 {
		panic("agent: Reasoning needs a body, open and a time not negative")
	}
	def(&o.Title, "Reasoning")
	def(&o.Format, "Thought for %ds")
	title := o.Title
	if o.Took > 0 {
		title = fmt.Sprintf(o.Format, int64((o.Took+time.Second/2)/time.Second))
	}
	t := ui.Untrack(c.Theme)
	ogen := extGen(func() bool { return *open })
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	var head ui.Element
	root.Children(func() {
		head = kit.Press(ui.ButtonBase().Label(title).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)).Checked(func() bool { return *open }))
		headHot := wireHover(head)
		head.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(headHot.Get())) }, ui.Snappy).Get))
		head.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(headHot.Get())) }, ui.Snappy).Get))
		head.Children(func() {
			ui.Icon(icon.Must("brain")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			ui.Text(title).Style(s.FontSize(t.Rem(0.9)), s.NoShrink(true))
			ch := ui.Icon(icon.Must("chevron-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
			// 读数里要有 ogen（extGen 把宿主的 *open 落成信号），否则这一笔补间在装配期
			// 登记完就再也不跑：面板展开了，箭头还指着下。
			turn := ui.AnimateTo(func() float32 { _ = ogen.Get(); return unit(*open) }, ui.Snappy)
			ch.Style(s.Rotate(func() float32 { return -90 + 90*turn.Get() }))
		})
		layout.Collapse(func() bool { _ = ogen.Get(); return *open }, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.PaddingStart(t.Space(3))).Children(func() {
				ui.Box().Style(s.Width(2), s.Radius(1), s.Background(s.Palette.Border))
				kit.Muted(body).Style(s.FontSize(t.Rem(0.9)), s.Grow(1), s.Wrap(true))
			})
		})
	})
	head.OnClick(func() {
		*open = !*open
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Reasoning", "open", *open)
	})
	return root
}
