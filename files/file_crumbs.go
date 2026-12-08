package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FileCrumbsOptions name the crumb menu action.
type FileCrumbsOptions struct{ Open string }

// FileCrumbs shows path crumbs with folder menus; cue Open.
func FileCrumbs(label string, parts []string, at *int, o FileCrumbsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(parts) == 0 || at == nil || *at < 0 || *at >= len(parts) {
		panic(fmt.Sprintf("files: FileCrumbs %q needs a path and a position", label))
	}
	for _, part := range parts {
		if part == "" {
			panic(fmt.Sprintf("files: FileCrumbs %q parts must not be empty", label))
		}
	}
	def(&o.Open, "Open")
	// 主题只取一次：装配期读数不进信号图，免得 Untracked 守卫报红。
	t := ui.Untrack(c.Theme)
	// 当前层级镜像成信号：面包屑由菜单点开，视图体只跑一轮，只有钉在信号上的
	// 属性才看得见高亮挪位；写入仍回灌宿主的 *at。
	pos := ptrInt(at)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(0.5)), s.Align(s.Center)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, part := range parts {
			ui.Row().Style(s.Gap(t.Space(0.5)), s.Align(s.Center)).Children(func() {
				if i > 0 {
					ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				}
				// 「这一节是不是当前所在」要跟着 pos 走。
				on := func() bool { return pos.Get() == i }
				b := kit.Press(ui.ButtonBase().Label(part).Style(s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)).Checked(on))
				bHot := kit.Hover(b)
				kit.Stagger(root, b, i)
				// 混色改读主题字段：s.Palette.* 的引用参与 Mix 会被当成黑色。
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Accent.Alpha(0.1), unit(on()))
				}, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must("folder")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.Warning))
						// 当前那节的加粗同理，字重绑到层级信号上。
						ui.Text(part).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true),
							s.FontWeight(func() s.Weight {
								if on() {
									return s.Bold
								}
								return s.Regular
							}))
						ch := ui.Icon(icon.Must("chevron-down")).Style(s.Width(12), s.Height(12)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
						// 箭头不再是元素上挂的补间，而是一条跟着悬停信号走的 Animated。
						ch.Style(ui.LiveOpacity(ui.AnimateTo(func() float32 { return 0.4 + 0.6*unit(bHot.Get()) }, ui.Snappy)))
					})
				})
				// 菜单项不再靠 Chosen() 轮询「这轮被点了没」：OnClick 才是 1.0 的入口。
				b.Menu(func(m *ui.Menu) {
					m.Item(o.Open).OnClick(func() {
						if pos.Peek() == i {
							return
						}
						pos.Set(i)
						sound.Play(sound.Open)
						kit.Log("FileCrumbs", "opened", "depth", i)
					})
				})
			}).Key(fmt.Sprintf("%q", parts[:i+1]))
		}
	})
	return root
}
