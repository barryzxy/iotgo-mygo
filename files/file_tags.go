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

// FileTags toggles colored file tags, checked when on; cue Toggle.
func FileTags(label string, tags []string, selected *[]bool) ui.Element {
	c := ui.Current()
	if label == "" || len(tags) == 0 || selected == nil || len(*selected) != len(tags) {
		panic(fmt.Sprintf("files: FileTags %q needs tags and one flag each", label))
	}
	seen := map[string]bool{}
	for _, tag := range tags {
		if tag == "" || seen[tag] {
			panic(fmt.Sprintf("files: FileTags %q needs unique tags", label))
		}
		seen[tag] = true
	}
	// 每一枚标签一个布尔信号，直接指向宿主切片的那一格：1.0 的视图只跑一轮，
	// 点一下要让它自己的底色、对勾跟着动，只能靠信号，不能靠事后重画整棵。
	states := make([]*ui.Signal[bool], len(tags))
	for i := range states {
		states[i] = ptrBool(&(*selected)[i])
	}
	t := ui.Untrack(c.Theme)
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger, s.Palette.TextMuted}
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, tag := range tags {
			i, tag := i, tag
			state := states[i]
			ink := inks[i%len(inks)]
			// ToggleBase 自己吃下点击并翻转信号，所以这里挂的是 OnChange：
			// 同一个元素上再写 OnClick 会把它的单击槽整个盖掉。
			b := kit.Press(ui.ToggleBase(state).Label(tag).Tooltip(tag).Style(s.Padding(t.Space(1), t.Space(2.5), t.Space(1), t.Space(2)), s.Radius(999))).Key(tag)
			bHot := kit.Hover(b)

			kit.Stagger(root, b, i)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink.Alpha(0.14), unit(state.Get()))
			}, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(state.Get())) }, ui.Snappy).Get))
			k := ui.AnimateTo(func() float32 { return unit(state.Get()) }, ui.Bouncy)
			b.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Align(s.Center), s.Justify(s.Center)).Style(s.Width(t.Space(3.5)), s.Height(t.Space(3.5))).Children(func() {
						dot := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Radius(999), s.Background(ink)).Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5)))
						dot.Style(s.ScaleX(func() float32 { return 1 - k.Get() }), s.ScaleY(func() float32 { return 1 - k.Get() }))
						ui.Icon(icon.Must("check")).Style(s.ColumnStart(1), s.RowStart(1), s.TextColor(ink), s.Opacity(func() float32 { return min(1, k.Get()) })).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.ScaleX(func() float32 { return k.Get() }), s.ScaleY(func() float32 { return k.Get() }))
					})
					ui.Text(tag).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				})
			})
			kit.Change(b, sound.Toggle, func() {
				root.SetChanged()
				kit.Log("FileTags", "toggled", "index", i, "selected", state.Peek())
			})
		}
	})
	return root
}
