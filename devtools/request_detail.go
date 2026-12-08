package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Header is one HTTP header.
type Header struct {
	Name, Value string
}

// RequestInfo is one request's detail; Body is optional.
type RequestInfo struct {
	Method, URL string
	Status      int
	Time        time.Duration
	Headers     []Header
	Body        string
}

// RequestDetailOptions word the tabs; Headers takes the count.
type RequestDetailOptions struct{ Headers, Body, NoBody string }

// RequestDetail shows headers and body tabs; cue Select.
func RequestDetail(req RequestInfo, tab *int, o RequestDetailOptions) ui.Element {
	c := ui.Current()
	if req.Method == "" || req.URL == "" || req.Status < 100 || req.Status > 599 || req.Time < 0 || tab == nil || *tab < 0 || *tab > 1 {
		panic(fmt.Sprintf("devtools: RequestDetail %q needs a method, URL, status 100-599 and tab 0 or 1", req.URL))
	}
	def(&o.Headers, "Headers %d")
	def(&o.Body, "Body")
	def(&o.NoBody, "No body")
	t := ui.Untrack(c.Theme)
	// 页签照宿主指针镜像成信号：点哪个由信号改，页签高亮与内容跟着它重建。
	tb := ptrValue(tab, "tab")
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4))).Children(func() {
			m := methodInk(t, req.Method)
			ui.Text(req.Method).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.TextColor(m), s.NoShrink(true))
			ui.Text(req.URL).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Chip(strconv.Itoa(req.Status), statusInk(t, req.Status))
			kit.Muted(took(req.Time)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.NoShrink(true))
		})
		names := []string{fmt.Sprintf(o.Headers, len(req.Headers)), o.Body}
		bar := ui.Row().Style(s.Width(s.Fill), s.Padding(0, t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleTabList)
		bar.Children(func() {
			for i, name := range names {
				ui.Dynamic(func() {
					on := tb.Get() == i
					b := kit.Press(ui.ButtonBase().Label(name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(2), t.Space(3), 0, t.Space(3))).
						Role(ui.RoleTab).Checked(on))
					bHot := kit.
						Hover(b)

					b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, max(unit(on), unit(bHot.Get()))) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Text(name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
						line := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.5)), s.Radius(999))
						line.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
					})
					b.OnClick(func() {
						if tb.Peek() != i {
							tb.Set(i)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("RequestDetail", "tab", "index", i)
						}
					})
				})
			}
		})
		// 内容跟着页签整段重建：换一页就换一份节点。
		ui.Dynamic(func() {
			// 页签在 Dynamic 自己这一段读，子容器的闭包只拿读好的值：
			// Children 的闭包被当成只跑一次的视图，读信号会被 vet 拦。
			tab := tb.Get()
			body := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(4), t.Space(4), t.Space(4))).Key(tab)
			kit.Arrive(body, s.Transform{Y: t.Space(1)}, 0).Children(func() {
				if tab == 0 {
					for i, h := range req.Headers {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Start), s.Padding(t.Space(1), 0)).Children(func() {
							kit.Muted(h.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.Width(t.Space(36)), s.NoShrink(true), s.Wrap(true))
							ui.Text(h.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0))
						}).Key(i)
					}
					return
				}
				if req.Body == "" {
					empty("file-x", o.NoBody)
					return
				}
				ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(60)), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.Surface)).Children(func() {
					ui.Text(req.Body).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.Width(s.Fill))
				})
			})
		})
	})
	return root
}
