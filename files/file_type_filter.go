package files

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TypeCount 是一种文件类型、一个样例名和它的计数。
type TypeCount struct {
	Kind string
	// Sample names a file of the kind, choosing the icon.
	Sample string
	Count  int
}

// FileTypeFilter toggles one type chip with its count; cue Toggle.
func FileTypeFilter(label string, types []TypeCount, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(types) == 0 || selected == nil || *selected < -1 || *selected >= len(types) {
		panic(fmt.Sprintf("files: FileTypeFilter %q needs types and a selection or -1", label))
	}
	seen := map[string]bool{}
	for _, it := range types {
		if it.Kind == "" || seen[it.Kind] || it.Count < 0 {
			panic(fmt.Sprintf("files: FileTypeFilter %q needs unique kinds and counts not below zero", label))
		}
		seen[it.Kind] = true
	}
	t := ui.Untrack(c.Theme)
	// 每颗 chip 的亮态读这只信号：SetChanged 只触发 OnChange、不重建子树，
	// 装配轮算出的 on 会一直僵在初值，再点同一颗也取消不掉。
	sel := ui.NewSignal(*selected)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		ui.DynamicOn(sel.Get, func(cur int) {
			for i, it := range types {
				on := i == cur
				f := FileItem{Name: it.Sample}
				ink := kindInk(t, f)
				b := kit.Press(ui.ButtonBase().Label(it.Kind+" "+strconv.Itoa(it.Count)).Tooltip(it.Kind).Style(s.Padding(t.Space(1), t.Space(1.5), t.Space(1), t.Space(2)), s.Radius(999)).Checked(on)).Key(it.Kind)
				bHot := kit.Hover(b)

				kit.Stagger(root, b, i)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink.Alpha(0.16), unit(on))
				}, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(on)) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(itemGlyph(f))).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(ink))
						ui.Text(it.Kind).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
						kit.Numeric(strconv.Itoa(it.Count)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true), s.TextColor(s.Palette.TextMuted), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Surface))
					})
				})
				b.OnClick(func() {
					*selected = i
					if on {
						*selected = -1
					}
					sel.Set(*selected)
					sound.Play(sound.Toggle)
					kit.Log("FileTypeFilter", "selected", "index", *selected)
				})
			}
		})
	})
	return root
}
