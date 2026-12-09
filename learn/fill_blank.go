package learn

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FillBlankOptions word the gap, the check and the verdicts.
type FillBlankOptions struct{ Gap, Check, Right, Wrong string }

// FillBlank checks a typed missing word; cues Success, Error.
//
// 视图只装配一次：宿主的 text/checked 用 ptr* 镜像成信号，判定与配色都读信号，
// 点击时只改信号，不再重建整棵视图。
func FillBlank(before, after, answer string, text *string, checked *bool, o FillBlankOptions) ui.Element {
	c := ui.Current()
	if text == nil || checked == nil || strings.TrimSpace(answer) == "" || strings.TrimSpace(before+after) == "" {
		panic(fmt.Sprintf("learn: FillBlank %q needs an answer, words around it and a text", answer))
	}
	def(&o.Gap, "Missing word")
	def(&o.Check, "Check")
	def(&o.Right, "Correct")
	def(&o.Wrong, "The answer is %s")
	t := ui.Untrack(c.Theme)
	typed := ptrString(text)
	done := ptrBool(checked)
	focused := ui.NewSignal(false)
	good := func() bool { return strings.EqualFold(strings.TrimSpace(typed.Get()), strings.TrimSpace(answer)) }
	ink := func() s.Color {
		if !done.Get() {
			return t.Accent
		}
		if good() {
			return t.Success
		}
		return t.Danger
	}
	check := func() {
		done.Set(true)
		if good() {
			sound.Play(sound.Success)
		} else {
			sound.Play(sound.Error)
		}
		kit.Log("FillBlank", "checked", "right", good(), "runes", utf8.RuneCountInString(typed.Peek()))
	}
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		line := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1)), s.Align(s.Center))
		line.Children(func() {
			for _, w := range strings.Fields(before) {
				ui.Text(w).Style(s.FontSize(t.Rem(0.95)), s.NoShrink(true))
			}
			gap := ui.Box().Style(s.Width(t.Space(30)), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius), s.BorderWidth(0, 0, t.Space(0.5), 0)).Key("gap")
			gap.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color {
				return t.Border.Mix(ink(), unit(done.Get() || focused.Get()))
			}, ui.Snappy).Get))
			gap.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.SurfaceHover.Alpha(0.6).Mix(ink().Alpha(0.1), unit(done.Get()))
			}, ui.Snappy).Get))
			gap.Children(func() {
				in := ui.TextInputBase(typed).Placeholder("…").Label(o.Gap).Style(s.FontSize(t.Rem(0.95)), s.Width(s.Fill), s.MinWidth(0), s.TextColor(func() s.Color { return t.Text.Mix(ink(), unit(done.Get())) }))
				in.OnFocus(func(on bool) { focused.Set(on) })
				in.OnChange(func() { done.Set(false) })
				// 1.0 没有 Submitted：回车在这里自己接，条件与旧版一致。
				in.OnKey(func(k ui.KeyEvent) bool {
					if k.Key != ui.KeyEnter || strings.TrimSpace(typed.Peek()) == "" || done.Peek() {
						return false
					}
					check()
					return true
				})
			})
			for _, w := range strings.Fields(after) {
				ui.Text(w).Style(s.FontSize(t.Rem(0.95)), s.NoShrink(true))
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Show(done.Get, func() {
				mark, word := "circle-x", fmt.Sprintf(o.Wrong, answer)
				// 对错是判卷时那张快照，Show 只按 done 重建，这里读它走 Untrack。
				if ui.Untrack(good) {
					mark, word = "circle-check", o.Right
				}
				note := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(func() s.Color { return ink() }))
				kit.Arrive(note, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					glyph(mark, 16)
					ui.Text(word).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				})
			}, func() {
				ui.Box().Style(s.Grow(1))
			})
			b := kit.Press(ui.ButtonBase().Label(o.Check).Style(s.Padding(t.Space(2), t.Space(5)), s.Radius(999), s.NoShrink(true)).
				Disabled(func() bool { return done.Get() || strings.TrimSpace(typed.Get()) == "" })).Key("check")
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.AccentText))
			b.Children(func() {
				ui.Text(o.Check).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			b.OnClick(func() {
				if !done.Peek() && strings.TrimSpace(typed.Peek()) != "" {
					check()
				}
			})
		})
	})
	return root
}
