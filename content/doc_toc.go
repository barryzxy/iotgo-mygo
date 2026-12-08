package content

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Heading is an outline entry; Depth is 0 to 2.
type Heading struct {
	Title string
	Depth int
}

// DocTOCOptions word the outline.
type DocTOCOptions struct{ Title string }

// DocTOC is a page outline; cue Select.
func DocTOC(items []Heading, active *int, o DocTOCOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "On this page")
	titles := make([]string, len(items))
	for i, h := range items {
		if h.Depth < 0 || h.Depth > 2 {
			panic(fmt.Sprintf("content: DocTOC heading %q needs depth 0 to 2", h.Title))
		}
		titles[i] = h.Title
	}
	unique("DocTOC", titles)
	if len(items) == 0 || active == nil || *active < 0 || *active >= len(items) {
		panic(fmt.Sprintf("content: DocTOC %q needs headings and an active one", o.Title))
	}
	t := ui.Untrack(c.Theme)
	row := t.Space(7)
	// 视图只装配一次：高亮项是信号，标记线画在它上面，所以既绑读数也要重绘。
	cur := ptrInt(active)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		list := ui.Column().Style(s.Width(s.Fill))
		at := ui.AnimateTo(func() float32 { return float32(cur.Get()) }, ui.Snappy).Get
		list.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: 1, H: r.H}, s.Palette.Border, 0)
			p.Fill(ui.Rect{X: r.X, Y: r.Y + at()*row + row*0.2, W: t.Space(0.5), H: row * 0.6}, s.Palette.Accent, t.Space(0.25))
		}))
		// 标记线是画出来的、不是样式：它一动就请列重画一帧。
		ui.Effect(func() { at(); list.Repaint() })
		list.Children(func() {
			for i, h := range items {
				on := func() bool { return cur.Get() == i }
				b := ui.ButtonBase().Label(h.Title).Style(s.Width(s.Fill), s.Height(row), s.Padding(0, t.Space(2), 0, t.Space(3)+float32(h.Depth)*t.Space(3)), s.Align(s.Center), s.Justify(s.Start)).Checked(on)
				bHot := kit.
					Hover(b)

				b.Children(func() {
					ui.Text(h.Title).Style(s.FontSize(t.Rem(0.8)), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(bHot.Get())).Mix(t.Accent, unit(on())) }, ui.Snappy).Get), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				}).Key(strconv.Quote(h.Title))

				b.OnClick(func() {
					if !on() {
						cur.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("DocTOC", "active", "index", i)
					}
				})
			}
		})
	})
	return root
}
