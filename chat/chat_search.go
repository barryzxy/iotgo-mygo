package chat

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatSearchOptions tune a ChatSearch.
type ChatSearchOptions struct {
	Placeholder, Empty string
}

// ChatSearch finds messages; a click on one jumps to it.
func ChatSearch(label string, list []Message, query *string, jump *int, o ChatSearchOptions) (root, field ui.Element) {
	c := ui.Current()
	if label == "" || query == nil || jump == nil {
		panic(fmt.Sprintf("chat: ChatSearch %q needs a label, a query and a jump", label))
	}
	messages("ChatSearch", list)
	def(&o.Placeholder, "Search messages")
	def(&o.Empty, "No messages match")
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup).Label(label)
	// 输入框和结果读同一份镜像信号：边打边筛，宿主改 query 也跟着走。
	term := host(query)
	root.Children(func() {
		field = ui.SearchField(term).Placeholder(o.Placeholder).Element
		ui.Dynamic(func() {
			q := strings.ToLower(strings.TrimSpace(term.Get()))
			if q == "" {
				return
			}
			var hits []int
			for i, m := range list {
				if strings.Contains(strings.ToLower(m.Text), q) {
					hits = append(hits, i)
				}
			}
			if len(hits) == 0 {
				kit.Arrive(kit.Muted(o.Empty).Style(s.Padding(t.Space(2))), s.Transform{}, 0)
				return
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(60)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
				for n, i := range hits {
					m := list[i]
					b := kit.Press(ui.ButtonBase().Label(m.Text).Style(s.Direction(s.Vertical), s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))).Key(i)
					bHot := kit.Hover(b)
					kit.Arrive(b, s.Transform{Y: t.Space(1)}, time.Duration(n)*20*time.Millisecond)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
							ui.Text(m.Sender).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.Grow(1), s.SingleLine(true))
							kit.Muted(when(m.At)).Style(s.FontSize(t.Rem(0.75)))
						})
						ui.Text(m.Text).Style(s.SingleLine(true), s.FontSize(t.Rem(0.9)))
					})
					b.OnClick(func() {
						*jump = i
						sound.Play(sound.Select)
						kit.Log("ChatSearch", "jumped", "index", i, "hits", len(hits))
					})
				}
			})
		})
	})
	return root, field
}
