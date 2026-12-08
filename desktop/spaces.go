package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Spaces are workspace dots; the current one widens; cue Select.
func Spaces(names []string, current *int) ui.Element {
	unique("Spaces", names)
	if len(names) == 0 || current == nil || *current < 0 || *current >= len(names) {
		panic(fmt.Sprintf("desktop: Spaces needs workspaces and a current one, got %d", len(names)))
	}
	t := theme()
	// 宿主指针镜像成信号：点一下就改信号，点宽、染色与名字都跟着它画。
	at := host(current)
	root := ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999), s.Background(t.
		SurfaceHover), s.BorderWidth(1), s.BorderColor(t.
		Border)).Role(ui.RoleTabList)
	kit.Arrive(root, s.Transform{Scale: 0.9}, 0)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
			for i, name := range names {
				on := func() bool { return at.Get() == i }
				b := ui.ButtonBase().Label(name).Role(ui.RoleTab).Checked(on).Style(s.Padding(t.Space(1), 0), s.Align(s.Center), s.Justify(s.Center)).Key(strconv.Quote(name))
				bHot := kit.Hover(b)
				w := ui.AnimateTo(func() float32 { return t.Space(2.5) + t.Space(5.5)*unit(on()) }, ui.Snappy)
				b.Children(func() {
					d := ui.Box().Style(s.Width(w.Get), s.Height(t.Space(2.5))).Style(s.Radius(999))
					d.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.TextMuted.Alpha(0.4+0.4*unit(bHot.Get())).Mix(t.Accent, unit(on()))
					}, ui.Snappy).Get))
				})
				b.OnClick(func() {
					if at.Peek() != i {
						at.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Spaces", "current", "index", i)
					}
				})
			}
		})
		kit.Arrive(ui.Text(func() string { return names[at.Get()] }).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true)), s.Transform{X: t.Space(1)}, 0).Key("current")
	})
}
