package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TOCOptions 调整 TOC。
type TOCOptions struct {
	// Title 放在这一串标题的最前面。
	Title string
}

// TOC 把各标题列在它们的章节旁边；标记跟着滚动走。
func TOC(label string, headings []string, section func(i int), o TOCOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(headings) == 0 || section == nil {
		panic(fmt.Sprintf("navigation: TOC %q needs headings and a section builder", label))
	}
	def(&o.Title, "On this page")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Align(s.Stretch), s.Gap(t.Space(4))).Label(label)
	st := ui.NewScrollState()
	// active 是滚动已经走到的那一节；滚动每落定一帧它就动一下，
	// 所以那一串导航按钮是从这支信号重画的。
	active := ui.NewSignal(0)
	var tops func() []float32
	root.Children(func() {
		tops = sectioned(st, headings, section)
		nav := ui.Column().Style(s.Width(t.Space(44)), s.NoShrink(true), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical)
		id := nav.ID()
		nav.Children(func() {
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2.5)))
			// 当前是哪个标题随滚动而变；把按钮重画一轮，强调色条就能
			// 借着 nav id 上的匹配在它们之间滑动。
			ui.Dynamic(func() {
				cur := active.Get()
				for i, h := range headings {
					b := kit.Press(ui.ButtonBase().Label(h).Style(s.Width(s.Fill)).Checked(i == cur)).Key(i)
					hot := wireHover(b)
					fg := func() s.Color {
						if i == cur || hot.Get() {
							return s.Palette.Text
						}
						return s.Palette.TextMuted
					}
					b.Style(s.TextColor(fg), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
							bar := ui.Box().Style(s.Width(2), s.Radius(999))
							if i == cur {
								bar.Style(s.Background(s.Palette.Accent)).Style(glide(id))
							}
							ui.Text(h).Style(s.SingleLine(true), s.Padding(t.Space(1), t.Space(2.5)))
						})
					})
					kit.Click(b, sound.Tap, func() {
						st.ScrollTo(0, min(tops()[i], st.MaxY()), ui.Smooth)
						kit.Log("TOC", "jumped", "index", i)
					})
				}
			})
		})
	})
	// 跟着滚动走：位置一动就重算当前章节。
	ui.Watch(func() int { return reading(tops(), st.Y(), st.MaxY()) }, func(now, _ int) { active.Set(now) })
	kit.Settle(root, []float32{float32(active.Peek())}, func() []float32 { return []float32{float32(reading(tops(), st.Y(), st.MaxY()))} })
	return root
}

// reading 是滚动已经走到的那一节，输入是当前位置 y 与它还能走多远 maxY。
// 它读的是普通浮点数，于是不需要一个装好布局的滚动状态也照样能测。
func reading(tops []float32, y, maxY float32) int {
	if len(tops) > 1 && tops[len(tops)-1] == 0 {
		return 0
	}
	if maxY > 0 && y >= maxY-1 {
		return len(tops) - 1
	}
	at := 0
	for i, top := range tops {
		if top <= y+8 {
			at = i
		}
	}
	return at
}
