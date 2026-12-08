package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"path"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Breadcrumb is a folder, file and symbol path; cue Tap.
func Breadcrumb(label string, parts []string, at *int) ui.Element {
	c := ui.Current()
	if label == "" || len(parts) == 0 || at == nil || *at < 0 || *at >= len(parts) {
		panic(fmt.Sprintf("code: Breadcrumb %q needs parts and a position", label))
	}
	file := -1
	for i, part := range parts {
		if part == "" {
			panic(fmt.Sprintf("code: Breadcrumb %q needs text in every part", label))
		}
		if path.Ext(part) != "" {
			file = i
		}
	}
	t := ui.Untrack(c.Theme)
	// 位置归宿主：轮询搬进信号，点击时同时写回，当场就亮。
	cur := live(func() int { return *at })
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, part := range parts {
			glyph := "folder"
			switch {
			case i == file:
				glyph = glyphFor(part)
			case file >= 0 && i > file:
				glyph = "square-function"
			}
			on := func() bool { return i == cur.Get() }
			// Keyed by its path prefix: new paths, new crumbs.
			ui.Row().Key(fmt.Sprintf("%q", parts[:i+1])).Style(s.Gap(t.Space(0.5)), s.Align(s.Center)).Children(func() {
				if i > 0 {
					ui.Icon(iconChevron).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx), s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				}
				b := kit.Press(ui.ButtonBase().Label(part).Tooltip(part).Style(s.Padding(t.Space(0.75), t.Space(1.5)), s.Radius(t.Radius)).Checked(on))
				bHot := kit.Hover(b)
				kit.Stagger(root, b, i)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Background, unit(on())) }, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on() || bHot.Get())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx), s.NoShrink(true))
						txt := ui.Text(part).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
						// 粗体跟着选中走：样式可以是读信号的函数。
						txt.Style(s.Dynamic(func() s.Attr {
							if on() {
								return s.FontWeight(s.Bold)
							}
							return s.Attr{}
						}))
					})
				})
				b.OnClick(func() {
					if !on() {
						*at = i
						cur.Set(i)
						sound.Play(sound.Tap)
						kit.Log("Breadcrumb", "to", "index", i)
					}
				})
			})
		}
	})
	return root
}
