package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Teacher is an instructor; Rating runs 0 to 5.
type Teacher struct {
	Name, Role, Bio   string
	Rating            float64
	Students, Courses int
	Photo             *ui.Bitmap
}

// InstructorOptions word the card's button and stats.
type InstructorOptions struct{ Follow, Following, Rating, Students, Courses string }

// Instructor shows a teacher, stats and follow; cue Toggle.
func Instructor(k Teacher, followed *bool, o InstructorOptions) ui.Element {
	c := ui.Current()
	if followed == nil || strings.TrimSpace(k.Name) == "" || !(k.Rating >= 0 && k.Rating <= 5) || k.Students < 0 || k.Courses < 0 {
		panic(fmt.Sprintf("learn: Instructor %q needs a rating of 0 to 5, counts of at least 0 and a state", k.Name))
	}
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	def(&o.Rating, "Rating")
	def(&o.Students, "Students")
	def(&o.Courses, "Courses")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			av := display.Avatar(k.Name, k.Photo).Size(t.Space(15), t.Space(15))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(av, s.Transform{Scale: 0.6}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(k.Name).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if k.Role != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(k.Role).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
				rating(k.Rating, t.Space(3.5))
			})
		})
		if k.Bio != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, 0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(k.Bio).Style(s.FontSize(t.Rem(0.8)), s.TextColor(t.Text.Mix(t.TextMuted, 0.3)), s.Width(s.Fill))
		}
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		stats := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		stats.Children(func() {
			cells := [3][2]string{{fmt.Sprintf("%.1f", k.Rating), o.Rating}, {number(k.Students), o.Students}, {number(k.Courses), o.Courses}}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, cell := range cells {
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					SurfaceHover.Alpha(0.6)))
				kit.Stagger(stats, col, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(cell[0]).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(cell[1]).Style(s.FontSize(t.Rem(0.66)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
			}
		})
		word, mark := o.Follow, "user-plus"
		if *followed {
			word, mark = o.Following, "user-check"
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("follow")
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(word).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), 0), s.Radius(999)).Checked(*followed))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		b.Background(b.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(b.Hovered())).Mix(t.SurfaceHover, unit(*followed)), ui.Snappy))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.TextColor(b.AnimateColor("ink", t.AccentText.Mix(t.Text, unit(*followed)), ui.Snappy))
		b.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				c.Key(*followed)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(glyph(mark, 16), s.Transform{Scale: 0.5}, 0)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		// TODO(mygo 1.0): this handler changes *followed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*followed = !*followed
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("Instructor", "followed", "on", *followed)
		})
	})
	return root
}
