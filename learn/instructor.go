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
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			av := display.Avatar(k.Name, k.Photo).Style(s.Width(t.Space(15)), s.Height(t.Space(15)))
			kit.Arrive(av, s.Transform{Scale: 0.6}, 0)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
				ui.Text(k.Name).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				if k.Role != "" {
					kit.Muted(k.Role).Style(s.FontSize(t.Rem(0.76)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				}
				rating(k.Rating, t.Space(3.5))
			})
		})
		if k.Bio != "" {
			ui.Text(k.Bio).Style(s.FontSize(t.Rem(0.8)), s.TextColor(t.Text.Mix(t.TextMuted, 0.3)), s.Width(s.Fill))
		}
		stats := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		stats.Children(func() {
			cells := [3][2]string{{fmt.Sprintf("%.1f", k.Rating), o.Rating}, {number(k.Students), o.Students}, {number(k.Courses), o.Courses}}
			for i, cell := range cells {
				col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
					SurfaceHover.Alpha(0.6)))
				kit.Stagger(stats, col, i).Children(func() {
					kit.Numeric(cell[0]).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					kit.Muted(cell[1]).Style(s.FontSize(t.Rem(0.66)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
			}
		})
		// 视图只装配一次：跟没关注必须落在信号上，按钮的字、图标、底色一起跟着换。
		follow := ptrBool(followed)
		word := func() string {
			if follow.Get() {
				return o.Following
			}
			return o.Follow
		}
		b := kit.Press(ui.ButtonBase().Label(word).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), 0), s.Radius(999)).Checked(follow.Get)).Key("follow")
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Accent.Mix(t.AccentHover, unit(bHot.Get())).Mix(t.SurfaceHover, unit(follow.Get()))
		}, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.AccentText.Mix(t.Text, unit(follow.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// Show 在条件翻转时会重建这一支，图标因此重新飞入一次。
				ui.Show(follow.Get, func() {
					kit.Arrive(glyph("user-check", 16), s.Transform{Scale: 0.5}, 0)
				}, func() {
					kit.Arrive(glyph("user-plus", 16), s.Transform{Scale: 0.5}, 0)
				})
				ui.Text(word).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			follow.Set(!follow.Peek())
			sound.Play(sound.Toggle)
			kit.Log("Instructor", "followed", "on", follow.Peek())
		})
	})
	return root
}
