package devtools

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LevelFilterOptions name Debug to Error.
type LevelFilterOptions struct{ Levels [4]string }

// LevelFilter toggles Debug to Error chips with counts; cue Toggle.
func LevelFilter(on *[4]bool, counts [4]int, o LevelFilterOptions) ui.Element {
	c := ui.Current()
	if on == nil {
		panic("devtools: LevelFilter needs state")
	}
	for i, n := range counts {
		if n < 0 {
			panic(fmt.Sprintf("devtools: LevelFilter count %d for level %d is negative", n, i))
		}
	}
	for i, name := range [...]string{"Debug", "Info", "Warn", "Error"} {
		def(&o.Levels[i], name)
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Children(func() {
		for i := range 4 {
			ink := levelInk(t, Level(i))
			// 每一档的开关态照宿主数组镜像成信号：脸色、边框、文字与无障碍的 Checked
			// 都读它，点一下当场换，而不是把开关态定在装配那一轮（同 FlameGraph）。
			sig := ptrBool(&on[i])
			picked := func() bool { return sig.Get() }
			b := kit.Press(ui.ButtonBase().Label(o.Levels[i]).Style(s.Padding(t.Space(1.25), t.Space(2.5)), s.Radius(999)).Checked(picked))
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink.Alpha(0.14), unit(picked()))
			}, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink, unit(picked())) }, ui.Snappy).Get))
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(ink, unit(picked())) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999), s.Background(ink))
					k := ui.AnimateTo(func() float32 { return 0.6 + 0.4*unit(picked()) }, ui.Bouncy)
					dot.Style(s.ScaleX(k.Get), s.ScaleY(k.Get))
					ui.Text(o.Levels[i]).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					kit.Numeric(fmt.Sprint(counts[i])).Style(s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.TextMuted), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
			})
			b.OnClick(func() {
				sig.Set(!sig.Peek())
				// SetChanged 只告诉宿主值改过了，不会重跑子树；界面跟着 sig 走。
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("LevelFilter", "toggled", "level", i, "on", sig.Peek())
			})
		}
	})
	return root
}
