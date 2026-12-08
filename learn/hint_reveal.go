package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HintRevealOptions word the card and its button.
type HintRevealOptions struct{ Title, Ask, Note string }

// HintReveal keeps a hint hidden until asked; cue Open.
//
// 1.0 的视图装配一次：宿主的 shown 镜像成信号，藏与露交给 ui.Show 的两支，
// 灯泡底色读信号自己动。
func HintReveal(hint string, shown *bool, o HintRevealOptions) ui.Element {
	c := ui.Current()
	if shown == nil || strings.TrimSpace(hint) == "" {
		panic(fmt.Sprintf("learn: HintReveal %q needs a hint and a state", hint))
	}
	def(&o.Title, "Hint")
	def(&o.Ask, "Show hint")
	def(&o.Note, "Try once more before you look.")
	t := ui.Untrack(c.Theme)
	open := ptrBool(shown)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
			bulb := tile("lightbulb", s.Palette.Warning, t.Space(9))
			bulb.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Warning.Alpha(0.12).Mix(t.Warning.Alpha(0.28), unit(open.Get()))
			}, ui.Snappy).Get))
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
		})
		ui.Show(open.Get, func() {
			body := ui.Text(hint).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill))
			kit.Arrive(body, s.Transform{Y: t.Space(2)}, 0)
		}, func() {
			// Hidden lines stand in for the hint.
			lines := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
			lines.Children(func() {
				for i, w := range []float32{1, 0.82, 0.55} {
					row := ui.Row().Style(s.Width(s.Fill))
					kit.Stagger(lines, row, i).Children(func() {
						ui.Box().Style(s.Grow(w), s.Basis(0), s.Height(t.Space(2.5)), s.Radius(999), s.Background(t.SurfaceHover.Mix(t.Border, 0.3)))
						ui.Box().Style(s.Grow(1-w), s.Basis(0))
					})
				}
			})
			kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.Wrap(true))
			b := kit.Press(ui.ButtonBase().Label(o.Ask).Style(s.Padding(t.Space(2), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)))
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
			b.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("eye", 14)
					ui.Text(o.Ask).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			b.OnClick(func() {
				if !open.Peek() {
					open.Set(true)
					sound.Play(sound.Open)
					kit.Log("HintReveal", "revealed")
				}
			})
		})
	})
	return root
}
