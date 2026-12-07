package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PollMessageOptions tune a PollMessage.
type PollMessageOptions struct {
	// Total words the vote count, "%d" taking it.
	Total string
}

// PollMessage shows options with vote bars; bars grow.
func PollMessage(question string, options []string, votes *[]int, chosen *int, o PollMessageOptions) ui.Element {
	c := ui.Current()
	if question == "" || len(options) == 0 || votes == nil || len(*votes) != len(options) || chosen == nil || *chosen < -1 || *chosen >= len(options) {
		panic(fmt.Sprintf("chat: PollMessage %q needs a question, options, votes each and a choice or -1", question))
	}
	if *chosen >= 0 && (*votes)[*chosen] == 0 {
		panic(fmt.Sprintf("chat: PollMessage %q votes must cover the choice", question))
	}
	total := 0
	for _, v := range *votes {
		if v < 0 {
			panic(fmt.Sprintf("chat: PollMessage %q votes must not be negative", question))
		}
		total += v
	}
	def(&o.Total, "%d votes")
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Width(t.Space(76)), s.Gap(t.Space(1.5)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Vertical).Role(ui.RoleGroup).Label(question)
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
	g := root.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	root.Children(func() {
		ui.Text(question).Style(s.FontWeight(s.Bold))
		for i, opt := range options {
			if opt == "" {
				panic(fmt.Sprintf("chat: PollMessage %q options must not be empty", question))
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			frac := float32(0)
			if total > 0 {
				frac = float32((*votes)[i]) / float32(total)
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(opt).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(i == *chosen))
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			bar := b.AnimateTo(fmt.Sprint("bar.", i), frac, ui.Smooth) * g
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			bg := t.Background.Mix(t.SurfaceHover, unit(b.Hovered()))
			if i == *chosen {
				bg = s.Palette.Accent.Alpha(0.1)
			}
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			b.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
				if bar > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * bar, H: r.H}, s.Palette.Accent.Alpha(0.18), t.Radius)
				}
			}))
			b.Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if i == *chosen {
					ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				}
				ui.Text(opt).Style(s.Grow(1), s.SingleLine(true))
				pct := 0
				if total > 0 {
					pct = int(float64((*votes)[i])*100/float64(total) + 0.5)
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(strconv.Itoa(pct)+"%").Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			b.OnClick(func() {
				if i != *chosen {
					if *chosen >= 0 {
						(*votes)[*chosen]--
					}
					(*votes)[i]++
					*chosen = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("PollMessage", "voted", "index", i)
				}
			})
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(fmt.Sprintf(o.Total, total)).Style(s.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
	})
	return root
}
