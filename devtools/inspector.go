package devtools

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Node is one element in an inspected tree.
type Node struct {
	ID, Tag  string
	Props    []Attr
	Children []Node
}

// InspectorOptions word the panel; Label takes tag and ID.
type InspectorOptions struct{ Title, Label, Props, Pick, None string }

// Inspector shows an element tree and props; cue Select.
func Inspector(root Node, selected *string, o InspectorOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Inspector")
	if selected == nil {
		panic(fmt.Sprintf("devtools: Inspector %q needs a selection", o.Title))
	}
	type row struct {
		n     Node
		depth int
	}
	var rows []row
	var walk func(n Node, depth int)
	walk = func(n Node, depth int) {
		if strings.TrimSpace(n.Tag) == "" {
			panic(fmt.Sprintf("devtools: Inspector %q node %q needs a tag", o.Title, n.ID))
		}
		rows = append(rows, row{n, depth})
		for _, k := range n.Children {
			walk(k, depth+1)
		}
	}
	walk(root, 0)
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.n.ID
	}
	unique("Inspector", ids)
	def(&o.Label, "%s %s")
	def(&o.Props, "Props")
	def(&o.Pick, "Pick an element to see its props")
	def(&o.None, "No props")
	t := ui.Untrack(c.Theme)
	// 选中项照宿主指针镜像成信号：点哪个节点由信号改，高亮与属性面板跟着它重建。
	sel := ptrString(selected)
	box := card().Role(ui.RoleTree)
	box.Children(func() {
		kit.CardHead("code-xml", o.Title, func() { kit.Chip(fmt.Sprint(len(rows)), s.Palette.Accent) })
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, r := range rows {
				// 高亮读选中信号：这一支跟着它重建。
				ui.Dynamic(func() {
					on := sel.Get() == r.n.ID
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, r.n.Tag, r.n.ID)).Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(1), t.Space(2)+t.Space(4)*float32(r.depth)), s.Radius(t.Radius)).Checked(on)).Key(r.n.ID)
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.1), unit(sel.Get() == r.n.ID))
					}, ui.Snappy).Get))
					kit.Stagger(list, b, i).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.RichText(func() {
								ui.Text("<").Style(s.TextColor(s.Palette.TextMuted))
								ui.Text(r.n.Tag).Style(s.TextColor(s.Palette.Accent), s.FontWeight(700))
								ui.Text(">").Style(s.TextColor(s.Palette.TextMuted))
							}).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
							if len(r.n.Props) > 0 {
								p := r.n.Props[0]
								kit.Muted(p.Key+"="+p.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							}
						})
					})
					b.OnClick(func() {
						if sel.Peek() != r.n.ID {
							sel.Set(r.n.ID)
							box.SetChanged()
							sound.Play(sound.Select)
							kit.Log("Inspector", "selected", "index", i, "depth", r.depth)
						}
					})
				})
			}
		})
		// 属性面板跟着选中项重建：换一个节点就整段换掉。
		ui.Dynamic(func() {
			// 信号在 Dynamic 自己这一段读，子容器的闭包只拿读好的值：
			// Children 的闭包被当成只跑一次的视图，读信号会被 vet 拦。
			pickedID := sel.Get()
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
				kit.Muted(o.Props).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
				picked := -1
				for i, r := range rows {
					if r.n.ID == pickedID {
						picked = i
					}
				}
				if picked < 0 {
					kit.Muted(o.Pick).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true))
					return
				}
				n := rows[picked].n
				panel := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Key(n.ID)
				kit.Arrive(panel, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					if len(n.Props) == 0 {
						kit.Muted(o.None).Style(s.FontSize(t.Rem(0.75)))
					}
					for _, p := range n.Props {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
							kit.Muted(p.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.Width(t.Space(24)), s.NoShrink(true), s.SingleLine(true))
							ui.Text(p.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.TextColor(valueInk(t, p.Value)), s.Grow(1), s.MinWidth(0))
						})
					}
				})
			})
		})
	})
	return box
}
