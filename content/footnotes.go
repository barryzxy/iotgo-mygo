package content

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FootnotesOptions word the list; Back names a back link.
type FootnotesOptions struct{ Title, Back string }

// Footnotes lists notes; every back click reports; cue Tap.
func Footnotes(notes []string, back *int, o FootnotesOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Notes")
	def(&o.Back, "Back to reference %d")
	if len(notes) == 0 || back == nil {
		panic(fmt.Sprintf("content: Footnotes %q needs notes and a back index", o.Title))
	}
	for i, n := range notes {
		if strings.TrimSpace(n) == "" {
			panic(fmt.Sprintf("content: Footnotes %q note %d is blank", o.Title, i+1))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Role(ui.RoleList)
	root.Children(func() {
		kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
		list.Children(func() {
			for i, n := range notes {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Start)).Role(ui.RoleListItem).Key(i)
				kit.Stagger(list, row, i).Children(func() {
					ui.Text(strconv.Itoa(i+1)).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(t.Space(5)), s.NoShrink(true), s.TextAlign(s.Center), s.Padding(t.Space(0.25), 0), s.Radius(999), s.Background(s.Palette.
						Accent.Alpha(0.1)))
					ui.Text(n).Style(s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Text.Alpha(0.86)), s.LineHeight(1.5), s.Grow(1), s.MinWidth(0))
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Back, i+1)).Style(s.NoShrink(true), s.Padding(t.Space(0.75)), s.Radius(999)))
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
					b.Children(func() {
						glyph("corner-left-up", 14).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(bHot.Get())) }, ui.Snappy).Get))
					})
					b.OnClick(func() {
						// 这一颗按钮除了报数不换装，所以直接写宿主字段，不再镜像成信号。
						*back = i
						root.SetChanged()
						sound.Play(sound.Tap)
						kit.Log("Footnotes", "back", "index", i)
					})
				})
			}
		})
	})
	return root
}
