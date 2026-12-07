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
func Quiz(q Question, picked *int, checked *bool, o QuizOptions) ui.Element {
	c := ui.Current()
	validQuestion("Quiz", q)
	if picked == nil || checked == nil || *picked < -1 || *picked >= len(q.Choices) || *checked && *picked < 0 {
		panic(fmt.Sprintf("learn: Quiz %q needs a pick in range, and one before checking", q.Text))
	}
	def(&o.Check, "Check")
	def(&o.Right, "Correct")
	def(&o.Wrong, "Not quite")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(q.Text).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup)
		list.Children(func() {
			for i, ch := range q.Choices {
				on := *picked == i
				right, wrong := *checked && i == q.Answer, *checked && on && i != q.Answer
				ink := s.Palette.Accent
				switch {
				case right:
					ink = s.Palette.Success
				case wrong:
					ink = s.Palette.Danger
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(ch))
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(ch).Role(ui.RoleRadio).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius)).Disabled(*checked))
				lit := on || right
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(ink.Alpha(0.1), unit(lit)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(1, b.AnimateColor("line", t.Border.Mix(ink, unit(lit)), ui.Snappy))
				kit.Stagger(list, b, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						badge := ui.Box().Size(t.Space(6), t.Space(6)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						badge.Background(badge.AnimateColor("bg", t.SurfaceHover.Mix(ink, unit(lit)), ui.Snappy))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						badge.TextColor(badge.AnimateColor("ink", t.TextMuted.Mix(t.AccentText, unit(lit)), ui.Snappy))
						badge.Children(func() {
							c.Key([2]bool{right, wrong})
							// TODO(mygo 1.0): this switch runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
							switch {
							case right:
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.4}, 0)
							case wrong:
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(glyph("x", 14), s.Transform{Scale: 0.4}, 0)
							default:
								// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(string(rune('A'+i))).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true))
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(ch).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !*checked && !on {
					*picked = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Quiz", "picked", "choice", i)
				}
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *checked {
			good := *picked == q.Answer
			ink, mark, word := s.Palette.Danger, "circle-x", o.Wrong
			if good {
				ink, mark, word = s.Palette.Success, "circle-check", o.Right
			}
			c.Key("verdict")
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(ink.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			note := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(ink.Alpha(0.1)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(note, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(ink)).Children(func() {
					glyph(mark, 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
				})
				if q.Explain != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(q.Explain).Style(s.FontSize(t.Rem(0.78)), s.TextColor(t.Text.Mix(t.TextMuted, 0.3)), s.Width(s.Fill))
				}
			})
		}
		c.Key("check")
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Check).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), 0), s.Radius(999)).Disabled(*picked < 0 || *checked))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())), ui.Snappy)).TextColor(s.Palette.AccentText)
		b.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Check).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if b.Clicked() && *picked >= 0 && !*checked {
			*checked = true
			root.SetChanged()
			if *picked == q.Answer {
				sound.Play(sound.Success)
			} else {
				sound.Play(sound.Error)
			}
			kit.Log("Quiz", "checked", "right", *picked == q.Answer)
		}
	})
	return root
}
