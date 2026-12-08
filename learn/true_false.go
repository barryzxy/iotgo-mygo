package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Said is a true-or-false answer.
type Said int

const (
	Unsaid Said = iota
	SaidTrue
	SaidFalse
)

// TrueFalseOptions word the two buttons, verdicts and why.
type TrueFalseOptions struct{ True, False, Right, Wrong, Explain string }

// TrueFalse answers a statement once; cues Success, Error.
//
// 答案镜像成信号：两枚按钮的配色、禁用与徽记都读它，判词那条由 ui.Show 现挂；
// 徽记的弹跳是一次性相位，用 AnimateTo 跟同一份「已答」信号走。
func TrueFalse(statement string, truth bool, said *Said, o TrueFalseOptions) ui.Element {
	c := ui.Current()
	if said == nil || strings.TrimSpace(statement) == "" || *said < Unsaid || *said > SaidFalse {
		panic(fmt.Sprintf("learn: TrueFalse %q needs a statement and an answer state", statement))
	}
	def(&o.True, "True")
	def(&o.False, "False")
	def(&o.Right, "Correct")
	def(&o.Wrong, "Not quite")
	t := ui.Untrack(c.Theme)
	answer := SaidFalse
	if truth {
		answer = SaidTrue
	}
	pick := ptrState(said)
	root := card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Start)).Children(func() {
			tile("message-circle-question", style.Palette.Accent, t.Space(9))
			ui.Text(statement).Style(style.FontSize(t.Rem(0.95)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0))
		})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Children(func() {
			for _, s := range []Said{SaidTrue, SaidFalse} {
				label, mark := o.True, "check"
				if s == SaidFalse {
					label, mark = o.False, "x"
				}
				on := func() bool { return pick.Get() == s }
				ink := func() style.Color {
					switch {
					case pick.Get() != Unsaid && s == answer:
						return t.Success
					case on():
						return t.Danger
					}
					return t.Accent
				}
				lit := func() bool { return pick.Get() != Unsaid && (on() || s == answer) }
				b := kit.Press(ui.ButtonBase().Label(label).Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(t.Space(16)), style.Direction(style.Vertical), style.Align(style.Center), style.Justify(style.Center), style.Gap(t.Space(1)), style.Radius(t.Radius*1.2)).Checked(on).Disabled(func() bool { return pick.Get() != Unsaid })).Key(s)
				bHot := kit.
					Hover(b)

				b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
					return t.SurfaceHover.Alpha(0.6).Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink().Alpha(0.14), unit(lit()))
				}, ui.Snappy).Get))
				b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink(), unit(lit())) }, ui.Snappy).Get))
				b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(ink(), unit(lit())) }, ui.Snappy).Get))
				b.Children(func() {
					g := glyph(mark, 22)
					k := ui.AnimateTo(func() float32 { return 1 + 0.2*unit(on()) }, ui.Bouncy)
					g.Style(style.Scale(k.Get), style.ScaleY(k.Get))
					ui.Text(label).Style(style.FontSize(t.Rem(0.88)), style.FontWeight(style.Bold), style.MaxWidth(t.Space(30)), style.SingleLine(true))
				})
				b.OnClick(func() {
					if pick.Peek() == Unsaid {
						pick.Set(s)
						if s == answer {
							sound.Play(sound.Success)
						} else {
							sound.Play(sound.Error)
						}
						kit.Log("TrueFalse", "answered", "right", s == answer)
					}
				})
			}
		})
		ui.Show(func() bool { return pick.Get() != Unsaid }, func() {
			ink, mark, word := t.Danger, "circle-x", o.Wrong
			if pick.Peek() == answer {
				ink, mark, word = t.Success, "circle-check", o.Right
			}
			note := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2.5), t.Space(3)), style.Radius(t.Radius), style.Background(ink.Alpha(0.1))).Key("verdict")
			kit.Arrive(note, style.Transform{Y: t.Space(1.5)}, 0).Children(func() {
				ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.TextColor(ink)).Children(func() {
					glyph(mark, 16)
					ui.Text(word).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true))
				})
				if o.Explain != "" {
					ui.Text(o.Explain).Style(style.FontSize(t.Rem(0.78)), style.TextColor(t.Text.Mix(t.TextMuted, 0.3)), style.Width(style.Fill))
				}
			})
		})
	})
	return root
}
