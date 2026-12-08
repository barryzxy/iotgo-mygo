package files

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecentFilesOptions word when a file was opened.
type RecentFilesOptions struct {
	FormatDate func(t time.Time) string
}

// RecentFiles lists files by when they were opened; cue Tap.
func RecentFiles(label string, list []FileItem, opened *int, o RecentFilesOptions) ui.Element {
	c := ui.Current()
	validFiles("RecentFiles", label, list)
	if opened == nil || *opened < -1 || *opened >= len(list) {
		panic(fmt.Sprintf("files: RecentFiles %q needs an open index or -1", label))
	}
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 15:04") }
	}
	// 打开项是宿主的整数指针，镜像成信号：每一行自己判断是否被选中。
	sel := ptrInt(opened)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	root.Children(func() {
		seen := map[string]int{}
		for i, f := range list {
			i, f := i, f
			key := fmt.Sprintf("%q %q", f.Path, f.Name)
			seen[key]++

			on := func() bool { return sel.Get() == i }
			row := kit.Press(ui.ButtonBase().Label(f.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(fmt.Sprint(key, seen[key]))
			rowHot := kit.Hover(row)

			kit.Stagger(root, row, i)
			hover := ui.AnimateTo(func() float32 { return unit(rowHot.Get()) }, ui.Snappy)
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(hover.Get()).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
			}, ui.Snappy).Get))
			row.Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					fileTile(f, t.Space(8))
					ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(f.Name).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill), s.SingleLine(true))
						if f.Path != "" {
							kit.Muted(f.Path).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
						}
					})
					kit.Muted(o.FormatDate(f.Modified)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
					arrow := ui.Icon(icon.Must("arrow-up-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
					arrow.Style(ui.LiveOpacity(hover)).Style(s.Dynamic(func() s.Attr { return s.Translate(t.Space(1)*(1-hover.Get()), 0) }))
				})
			})
			row.OnClick(func() {
				sel.Set(i)
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("RecentFiles", "opened", "index", i)
			})
		}
	})
	return root
}
