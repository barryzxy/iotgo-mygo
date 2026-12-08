package files

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VersionItem describes one stored file version.
type VersionItem struct {
	ID, Author string
	Modified   time.Time
	Size       int64
	Current    bool
}

// VersionsOptions word the versions.
type VersionsOptions struct {
	Restore, Current string
	FormatDate       func(t time.Time) string
}

// Versions shows file versions on a rail; cue Success.
func Versions(label string, versions []VersionItem, restored *int, o VersionsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(versions) == 0 || restored == nil || *restored < -1 || *restored >= len(versions) {
		panic(fmt.Sprintf("files: Versions %q needs versions and a restore index or -1", label))
	}
	seen := map[string]bool{}
	for _, v := range versions {
		if v.ID == "" || seen[v.ID] || v.Size < 0 {
			panic(fmt.Sprintf("files: Versions %q needs unique IDs and sizes not below zero", label))
		}
		seen[v.ID] = true
	}
	def(&o.Restore, "Restore")
	def(&o.Current, "Current")
	if o.FormatDate == nil {
		o.FormatDate = func(t time.Time) string { return t.Format("Jan 2, 15:04") }
	}
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		for i, v := range versions {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(0, t.Space(3))).Key(v.ID)
			kit.Stagger(root, row, i).Children(func() {
				ui.Column().Style(s.Width(t.Space(4)), s.NoShrink(true), s.Align(s.Center), s.Height(s.Fill)).Children(func() {
					top := s.Palette.Border.Alpha(unit(i > 0))
					ui.Box().Style(s.Width(1), s.Height(t.Space(3)), s.Background(top))
					ink := s.Palette.TextMuted
					if v.Current {
						ink = s.Palette.Accent
					}
					ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.Background))
					ui.Box().Style(s.Width(1), s.Grow(1), s.Background(s.Palette.Border.Alpha(unit(i < len(versions)-1))))
				})
				ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), 0)).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(v.ID).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
							if v.Current {
								kit.Chip(o.Current, s.Palette.Accent)
							}
						})
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							if v.Author != "" {
								display.Avatar(v.Author, nil).Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5))).Style(s.FontSize(t.Rem(0.5)), s.NoShrink(true))
								kit.Muted(v.Author).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
								kit.Muted("·").Style(s.FontSize(t.Rem(0.75)))
							}
							kit.Muted(o.FormatDate(v.Modified)).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
							kit.Muted("·").Style(s.FontSize(t.Rem(0.75)))
							sizeText(v.Size).Style(s.FontSize(t.Rem(0.75)))
						})
					})
					if v.Current {
						return
					}
					name := o.Restore + " " + v.ID
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(o.Restore).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border)))
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Icon(icon.Must("history")).Style(s.Width(12), s.Height(12))
							ui.Text(o.Restore).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
						})
					})
					b.OnClick(func() {
						*restored = i
						root.SetChanged()
						sound.Play(sound.Success)
						kit.Log("Versions", "restored", "index", i)
					})
				})
			})
		}
	})
	return root
}
