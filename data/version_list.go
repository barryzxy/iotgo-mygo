package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Version is a named, dated save with a note.
type Version struct{ Name, When, Note string }

// VersionListOptions 用于配置 VersionList。
type VersionListOptions struct {
	// Restore names the button; Current marks the live one.
	Restore, Current string
}

// VersionList lists versions; restoring makes one current.
func VersionList(label string, versions []Version, current *int, o VersionListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(versions) == 0 || current == nil || !valid(*current, len(versions)) {
		panic(fmt.Sprintf("data: VersionList %q needs versions and a current one", label))
	}
	var names []string
	for _, v := range versions {
		names = append(names, v.Name)
	}
	unique("VersionList", label, names)
	def(&o.Restore, "Restore")
	def(&o.Current, "Current")
	t := ui.Untrack(c.Theme)
	root := frame(label).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	// The rows are made once, so the live version is a reading rather than a
	// value taken as the view was assembled: only the slot that says which
	// version is current is rebuilt when a restore moves it.
	cur := host(current)
	return root.Children(func() {
		for i, v := range versions {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(theme.InsetRow.Pad())).Key(v.Name)

			// 底色跟的是 cur，就得在补间的读数里 Get：Peek 不建依赖，这一路的
			// Watch 首轮读不到信号，恢复版本后 chip 跟着走了，行底色却停在旧行。
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.Accent.Alpha(0.08 * unit(i == cur.Get())) }, ui.Snappy).Get))
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
					ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						ui.Text(v.Name).Style(s.FontWeight(s.Bold))
						kit.Muted(v.When)
					})
					if v.Note != "" {
						kit.Muted(v.Note)
					}
				})
				ui.Dynamic(func() {
					if i == cur.Get() {
						ui.Text(o.Current).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
							Success.Alpha(0.12))).ContentTransition(ui.ContentTransition{})
						return
					}
					name := o.Restore + " " + v.Name
					b := kit.Press(ui.ButtonBase().Label(name).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
					bHot := kit.
						Hover(b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
						ui.Text(o.Restore).Style(s.FontSize(t.Rem(0.85)))
					})
					b.OnClick(func() {
						cur.Set(i)
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("VersionList", "restored", "index", i)
					})
				})
			})
		}
	})
}
