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

// PathBar shows the folders of a path; cue Tap.
func PathBar(label string, parts []string, at *int) ui.Element {
	c := ui.Current()
	if label == "" || len(parts) == 0 || at == nil || *at < 0 || *at >= len(parts) {
		panic(fmt.Sprintf("files: PathBar %q needs a path and a position", label))
	}
	for _, part := range parts {
		if part == "" {
			panic(fmt.Sprintf("files: PathBar %q parts must not be empty", label))
		}
	}
	t := ui.Untrack(c.Theme)
	// 当前深度镜像成信号：1.0 的视图体只跑一轮，「哪一段是亮的」得绑着信号，
	// 点一段才推得动；宿主 *int 仍在信号回灌时拿到新值。
	cur := ptrInt(at)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, part := range parts {
			ui.Row().Style(s.Gap(t.Space(0.5)), s.Align(s.Center)).Children(func() {
				if i > 0 {
					ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
				}
				on := func() bool { return cur.Get() == i }
				b := kit.Press(ui.ButtonBase().Label(part).Tooltip(part).Style(s.Padding(t.Space(0.75), t.Space(1.5)), s.Radius(t.Radius)).Checked(on))
				bHot := kit.Hover(b)
				kit.Stagger(root, b, i)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Background, unit(on())) }, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(on() || bHot.Get())) }, ui.Snappy).Get))
				b.Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph := "folder"
						if i == 0 {
							glyph = "house"
						}
						ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true))
						ui.Text(part).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true),
							// 加粗不再是「建元素时 if 一下」：那只反映装配那一轮，点别的段名字也不会变回去。
							s.FontWeight(func() s.Weight {
								if on() {
									return s.Bold
								}
								return s.Regular
							}))
					})
				})
				b.OnClick(func() {
					if !on() {
						cur.Set(i)
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("PathBar", "opened", "depth", i)
					}
				})
			}).Key(fmt.Sprintf("%q", parts[:i+1]))
		}
	})
	return root
}
