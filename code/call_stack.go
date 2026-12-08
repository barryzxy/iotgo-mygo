package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CallStack shows frames with the current one marked.
func CallStack(label string, list []StackFrame, current *int) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || current == nil || *current < 0 || *current >= len(list) {
		panic(fmt.Sprintf("code: CallStack %q needs frames and a current one, got %d", label, deref(current)))
	}
	frames("CallStack", list)
	t := ui.Untrack(c.Theme)
	// 当前帧归宿主：轮询搬进信号，点击时同时写回。
	cur := live(func() int { return *current })
	root := kit.Card().Style(s.Width(s.Fill), s.Padding(t.Space(1))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2))).Children(func() {
			ui.Icon(icon.Must("layers")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx), s.TextColor(s.Palette.TextMuted))
			ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Numeric(fmt.Sprint(len(list))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		})
		ui.Column().Style(s.Width(s.Fill)).FocusGroup(ui.Vertical).Children(func() {
			seen := map[string]int{}
			for i, f := range list {
				on := func() bool { return i == cur.Get() }
				b := kit.Press(ui.ButtonBase().Label(f.Func).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(ident(seen, fmt.Sprintf("%q %q %d", f.Func, f.File, f.Line)))
				bHot := kit.Hover(b)

				kit.Stagger(root, b, i)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(s.Palette.Warning.Alpha(0.14), unit(on()))
				}, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						mark := ui.Icon(icon.Must("play")).Style(s.Width(12), s.Height(12), s.NoShrink(true), s.TextColor(s.Palette.Warning))
						// 标记只在当前帧亮：动画建一次，读它画透明度。
						op := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Snappy)
						mark.Style(ui.LiveOpacity(op.Get))
						pkg, name := splitFunc(f.Func)
						ui.Row().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							kit.Muted(pkg).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
							fn := ui.Text(name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// 粗体与淡色都跟着选中走，所以写成读信号的样式。
							fn.Style(s.Dynamic(func() s.Attr {
								if f.App || on() {
									return s.FontWeight(s.Bold)
								}
								return s.TextColor(s.Palette.TextMuted)
							}))
						})
						kit.Muted(fmt.Sprintf("%s:%d", f.File, f.Line)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					})
				})
				b.OnClick(func() {
					if !on() {
						*current = i
						cur.Set(i)
						sound.Play(sound.Select)
						kit.Log("CallStack", "selected", "index", i)
					}
				})
			}
		})
	})
}
