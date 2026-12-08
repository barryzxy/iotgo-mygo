package learn

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Question is a quiz question; Answer indexes Choices.
type Question struct {
	Text    string
	Choices []string
	Answer  int
	Explain string
}

func validQuestion(component string, q Question) {
	if strings.TrimSpace(q.Text) == "" || len(q.Choices) < 2 || len(q.Choices) > 6 || q.Answer < 0 || q.Answer >= len(q.Choices) {
		panic(fmt.Sprintf("learn: %s %q needs 2 to 6 choices and an answer among them", component, q.Text))
	}
	unique(component, q.Choices)
}

// QuizOptions word the check button and verdicts.
type QuizOptions struct{ Check, Right, Wrong string }

// Quiz picks a choice, then checks it; cues Success, Error.
//
// 选项行在装配时建一次，选中与批改都走信号：颜色、禁用与徽记读信号自己变，
// 判词那条由 ui.Show 现挂。
func Quiz(q Question, picked *int, checked *bool, o QuizOptions) ui.Element {
	c := ui.Current()
	validQuestion("Quiz", q)
	if picked == nil || checked == nil || *picked < -1 || *picked >= len(q.Choices) || *checked && *picked < 0 {
		panic(fmt.Sprintf("learn: Quiz %q needs a pick in range, and one before checking", q.Text))
	}
	def(&o.Check, "Check")
	def(&o.Right, "Correct")
	def(&o.Wrong, "Not quite")
	t := ui.Untrack(c.Theme)
	pick := ptrInt(picked)
	done := ptrBool(checked)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Text(q.Text).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill))
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup)
		list.Children(func() {
			for i, ch := range q.Choices {
				on := func() bool { return pick.Get() == i }
				right := func() bool { return done.Get() && i == q.Answer }
				wrong := func() bool { return done.Get() && on() && i != q.Answer }
				ink := func() s.Color {
					switch {
					case right():
						return t.Success
					case wrong():
						return t.Danger
					}
					return t.Accent
				}
				lit := func() bool { return on() || right() }
				b := kit.Press(ui.ButtonBase().Label(ch).Role(ui.RoleRadio).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius)).Disabled(done.Get)).Key(strconv.Quote(ch))
				bHot := kit.Hover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(ink().Alpha(0.1), unit(lit()))
				}, ui.Snappy).Get))
				b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(ink(), unit(lit())) }, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						badge := ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
						badge.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(ink(), unit(lit())) }, ui.Snappy).Get))
						badge.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(lit())) }, ui.Snappy).Get))
						badge.Children(func() {
							ui.Show(right, func() {
								kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.4}, 0)
							}, func() {
								ui.Show(wrong, func() {
									kit.Arrive(glyph("x", 14), s.Transform{Scale: 0.4}, 0)
								}, func() {
									ui.Text(string(rune('A'+i))).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true))
								})
							})
						})
						ui.Text(ch).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					})
				})
				b.OnClick(func() {
					if !done.Peek() && !on() {
						pick.Set(i)
						sound.Play(sound.Select)
						kit.Log("Quiz", "picked", "choice", i)
					}
				})
			}
		})
		ui.Show(done.Get, func() {
			good := pick.Peek() == q.Answer
			ink, mark, word := t.Danger, "circle-x", o.Wrong
			if good {
				ink, mark, word = t.Success, "circle-check", o.Right
			}
			note := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(ink.Alpha(0.1))).Key("verdict")
			kit.Arrive(note, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ink)).Children(func() {
					glyph(mark, 16)
					ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
				})
				if q.Explain != "" {
					ui.Text(q.Explain).Style(s.FontSize(t.Rem(0.78)), s.TextColor(t.Text.Mix(t.TextMuted, 0.3)), s.Width(s.Fill))
				}
			})
		})
		b := kit.Press(ui.ButtonBase().Label(o.Check).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), 0), s.Radius(999)).Disabled(func() bool { return pick.Get() < 0 || done.Get() })).Key("check")
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
		b.Children(func() {
			ui.Text(o.Check).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		b.OnClick(func() {
			if pick.Peek() >= 0 && !done.Peek() {
				done.Set(true)
				if pick.Peek() == q.Answer {
					sound.Play(sound.Success)
				} else {
					sound.Play(sound.Error)
				}
				kit.Log("Quiz", "checked", "right", pick.Peek() == q.Answer)
			}
		})
	})
	return root
}
