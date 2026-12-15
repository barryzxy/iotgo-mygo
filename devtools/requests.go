package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Request is one HTTP request in a network log.
type Request struct {
	ID, Method, Path string
	Status           int
	Time             time.Duration
	Size             int64
}

// RequestsOptions word the panel; Label takes method and path.
type RequestsOptions struct{ Title, Empty, Label string }

// Requests lists requests with method, status and time; cue Select.
func Requests(requests []Request, selected *string, o RequestsOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("devtools: Requests needs a selection")
	}
	ids := make([]string, len(requests))
	var slowest time.Duration
	for i, r := range requests {
		if r.Method == "" || r.Path == "" || r.Status < 100 || r.Status > 599 || r.Time < 0 || r.Size < 0 {
			panic(fmt.Sprintf("devtools: Requests %q needs a method, path, status 100-599 and non-negative time and size", r.ID))
		}
		ids[i] = r.ID
		slowest = max(slowest, r.Time)
	}
	if len(requests) > 0 {
		unique("Requests", ids)
	}
	def(&o.Title, "Network")
	def(&o.Empty, "No requests yet")
	def(&o.Label, "%s %s")
	t := ui.Untrack(c.Theme)
	// 选中项照宿主指针镜像成信号：高亮与无障碍的 Checked 都读它，点哪行哪行亮，
	// 而不是把 on 定在装配那一轮（同 FlameGraph）。
	sel := ptrString(selected)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("network", o.Title, func() { kit.Chip(fmt.Sprint(len(requests)), s.Palette.Accent) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(requests) == 0 {
				empty("network", o.Empty)
			}
			for i, r := range requests {
				on := func() bool { return sel.Get() == r.ID }
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Label, r.Method, r.Path)).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(r.ID)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(on()))
				}, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						m := methodInk(t, r.Method)
						ui.Box().Style(s.Width(t.Space(14)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Padding(t.Space(0.5), 0), s.Radius(t.Radius*0.6), s.Background(m.Alpha(0.12)), s.TextColor(m)).Children(func() {
							ui.Text(r.Method).Style(s.Font("monospace"), s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
						ui.Text(r.Path).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						ui.Text(strconv.Itoa(r.Status)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(statusInk(t, r.Status)), s.NoShrink(true))
						typography.Bytes(r.Size).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(14)), s.NoShrink(true), s.TextAlign(s.End))
						ui.Column().Style(s.Width(t.Space(16)), s.NoShrink(true), s.Gap(t.Space(0.5)), s.Align(s.End)).Children(func() {
							kit.Numeric(took(r.Time)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.7)), s.NoShrink(true))
							share := float32(0)
							if slowest > 0 {
								share = float32(float64(r.Time) / float64(slowest))
							}
							meter(share, statusInk(t, r.Status)).Style(s.Height(t.Space(0.75)))
						})
					})
				})
				b.OnClick(func() {
					if sel.Peek() != r.ID {
						sel.Set(r.ID)
						// 只通知宿主它改过值（1.0 的 SetChanged 不重跑子树），
						// 界面这边靠 sel 每帧读数自己跟上。
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Requests", "selected", "index", i)
					}
				})
			}
		})
	})
	return root
}
