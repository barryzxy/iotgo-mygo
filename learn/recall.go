package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecallOptions word the prompt and the four grades.
type RecallOptions struct {
	Prompt string
	Grades [4]string
}

// Recall grades how well a card was remembered; cue Select.
func Recall(due [4]string, grade *int, o RecallOptions) ui.Element {
	c := ui.Current()
	if grade == nil || *grade < -1 || *grade > 3 {
		panic("learn: Recall needs a grade of -1 to 3")
	}
	for _, d := range due {
		if strings.TrimSpace(d) == "" {
			panic(fmt.Sprintf("learn: Recall needs a next-review time for each grade, got %q", due))
		}
	}
	def(&o.Prompt, "How well did you remember?")
	for i, g := range [...]string{"Again", "Hard", "Good", "Easy"} {
		def(&o.Grades[i], g)
	}
	t := ui.Untrack(c.Theme)
	inks := [...]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	// 视图只装配一次：被选中的档位是一个跨帧的值，读信号才能让四个按钮一起换装。
	g := ptrInt(grade)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		kit.Muted(o.Prompt).Style(s.FontSize(t.Rem(0.82)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
		row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup)
		row.Children(func() {
			for i, name := range o.Grades {
				ink := inks[i]
				on := func() bool { return g.Get() == i }
				b := kit.Press(ui.ButtonBase().Label(name).Role(ui.RoleRadio).Checked(on).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(0.5)), s.Padding(t.Space(2.5), t.Space(1)), s.Radius(t.Radius))).Key(i)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0.1).Mix(ink.Alpha(0.2), unit(bHot.Get())).Mix(ink, unit(on())) }, ui.Snappy).Get))
				b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink.Mix(t.AccentText, unit(on())) }, ui.Snappy).Get))
				kit.Stagger(row, b, i).Children(func() {
					ui.Text(name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					ui.Text(due[i]).Style(s.FontSize(t.Rem(0.66)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true), s.TextColor(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(on())) }))
				})
				b.OnClick(func() {
					// 同一档再点一次不该再响一声，所以拿当前值判断，而不是装配期的那份。
					if !on() {
						g.Set(i)
						sound.Play(sound.Select)
						kit.Log("Recall", "graded", "grade", i)
					}
				})
			}
		})
	})
	return root
}
