package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InspectorRow is a labeled value.
type InspectorRow struct{ Label, Value string }

// InspectorSection is a titled group of rows.
type InspectorSection struct {
	Title string
	Rows  []InspectorRow
}

// InspectorPane is folding sections of values; folds report; cue Toggle.
func InspectorPane(sections []InspectorSection) ui.Element {
	titles := make([]string, len(sections))
	for i, s := range sections {
		labels := make([]string, len(s.Rows))
		for j, r := range s.Rows {
			labels[j] = r.Label
		}
		if len(s.Rows) == 0 {
			panic(fmt.Sprintf("desktop: InspectorPane section %q needs rows", s.Title))
		}
		unique("InspectorPane", labels)
		titles[i] = s.Title
	}
	unique("InspectorPane", titles)
	if len(sections) == 0 {
		panic("desktop: InspectorPane needs sections")
	}
	t := theme()
	root := ui.Column().Style(style.Width(style.Fill), style.Background(t.SurfaceHover), style.BorderColor(t.Border), style.BorderWidth(0, 0, 0, 1)).Role(ui.RoleGroup)
	kit.Arrive(root, style.Transform{X: t.Space(3)}, 0)
	// 每节一个展开信号：折叠状态在 1.0 里只能由信号带着走，视图不会再跑第二遍去看 map。
	folded := make([]*ui.Signal[bool], len(sections))
	for i := range folded {
		folded[i] = ui.NewSignal(false)
	}
	root.Children(func() {
		for i, sec := range sections {
			shown := func() bool { return !folded[i].Get() }
			ui.Column().Style(style.Width(style.Fill), style.BorderColor(t.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
				h := ui.ButtonBase().Label(sec.Title).Expanded(shown).Style(style.Width(style.Fill), style.Padding(t.Space(2), t.Space(3)))
				hHot := kit.
					Hover(h)

				h.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.Border.Alpha(0.4 * unit(hHot.Get()))
				}, ui.Snappy).Get))
				// 箭头转角交给信号本身：视图只装配一次，取一次值就永远停在那一格。
				turn := ui.AnimateTo(func() float32 { return 90 * unit(shown()) }, ui.Snappy)
				h.Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
						glyph("chevron-right", 12).Style(style.TextColor(t.TextMuted)).Style(style.Rotate(turn.Get))
						ui.Text(sec.Title).Style(style.FontSize(t.Rem(0.74)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						kit.Muted(strconv.Itoa(len(sec.Rows))).Style(style.FontSize(t.Rem(0.68)), style.NoShrink(true))
					})
				})
				h.OnClick(func() {
					folded[i].Set(!folded[i].Peek())
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("InspectorPane", "section", "open", shown())
				})
				layout.Collapse(shown, func() {
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() {
						for _, r := range sec.Rows {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								kit.Muted(r.Label).Style(style.FontSize(t.Rem(0.74)), style.Width(t.Space(22)), style.NoShrink(true), style.SingleLine(true))
								ui.Text(r.Value).Style(style.Font("monospace"), style.FontSize(t.Rem(0.74)), style.Grow(1), style.MinWidth(0), style.Padding(t.Space(0.5), t.Space(1.5)), style.Radius(t.Radius*0.5), style.Background(t.
									Background), style.BorderWidth(1), style.BorderColor(t.
									Border), style.SingleLine(true))
							}).Key(strconv.Quote(r.Label))
						}
					})
				})
			}).Key(strconv.Quote(sec.Title))
		}
	})
	return root
}
