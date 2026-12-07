package learn

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lesson is one stop on a path; done lessons lead.
type Lesson struct {
	Title, Icon string
	Minutes     int
	Done        bool
}

// LessonPathOptions word the path; Meta takes number and minutes.
type LessonPathOptions struct{ Meta, Locked string }

// LessonPath winds lessons down a path; cue Select.
func LessonPath(lessons []Lesson, picked *int, o LessonPathOptions) ui.Element {
	c := ui.Current()
	if picked == nil || len(lessons) == 0 || *picked < -1 || *picked >= len(lessons) {
		panic("learn: LessonPath needs lessons and a pick in range")
	}
	titles := make([]string, len(lessons))
	current := len(lessons)
	for i, l := range lessons {
		if l.Icon == "" || l.Minutes < 0 {
			panic(fmt.Sprintf("learn: LessonPath lesson %q needs an icon and minutes of at least 0", l.Title))
		}
		if l.Done && current < i {
			panic(fmt.Sprintf("learn: LessonPath lesson %q is done after an open one", l.Title))
		}
		if !l.Done && current == len(lessons) {
			current = i
		}
		titles[i] = l.Title
	}
	unique("LessonPath", titles)
	def(&o.Meta, "Lesson %d · %d min")
	def(&o.Locked, "%s, locked")
	t := c.Theme()
	node, rowH := t.Space(12), t.Space(17)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		// TODO(mygo 1.0): .Height(float32(len(lessons))*rowH + t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(float32(len(lessons))*rowH+t.Space(4)))
		w := canvas.LayoutBounds().W
		kit.Settle(canvas, []float32{w}, func() []float32 { return []float32{canvas.LayoutBounds().W} })
		amp := min(w*0.22, t.Space(18))
		at := func(i int) (float32, float32) {
			return w/2 + amp*float32(math.Sin(float64(i)*math.Pi/2)), t.Space(2) + float32(i)*rowH + rowH/2
		}
		pulse := float32(0)
		if current < len(lessons) {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			pulse = canvas.Loop("pulse", 1400*time.Millisecond, ui.EaseOut)
		}
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
		trim := canvas.Keyframes("draw", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
		canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			for i := 1; i < len(lessons); i++ {
				x0, y0 := at(i - 1)
				x1, y1 := at(i)
				var seg ui.Path
				mid := (y0 + y1) / 2
				seg.MoveTo(r.X+x0, r.Y+y0).CubeTo(r.X+x0, r.Y+mid, r.X+x1, r.Y+mid, r.X+x1, r.Y+y1)
				ink := s.Palette.Border
				if lessons[i].Done || i == current {
					ink = s.Palette.Accent.Alpha(0.6)
				}
				span := trim*float32(len(lessons)-1) - float32(i-1)
				if span > 0 {
					p.StrokePath(seg.Trim(0, min(1, span)), t.Space(1), ink)
				}
			}
			if current < len(lessons) {
				x, y := at(current)
				h := node/2 + t.Space(3)*pulse
				p.FillPath(ring(r.X+x, r.Y+y, h), s.Palette.Accent.Alpha(0.25*(1-pulse)))
			}
		}))
		canvas.Children(func() {
			for i, l := range lessons {
				x, y := at(i)
				open := i <= current
				ink := s.Palette.TextMuted
				switch {
				case l.Done:
					ink = s.Palette.Success
				case i == current:
					ink = s.Palette.Accent
				}
				label := l.Title
				if !open {
					label = fmt.Sprintf(o.Locked, l.Title)
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(l.Title))
				// TODO(mygo 1.0): .Left(x - node/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top(y - node/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(label).Style(s.Position(s.Absolute), s.Left(x-node/2), s.Top(y-node/2), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Size(node, node).
					Checked(*picked == i).Disabled(!open))
				fill := l.Done || i == current
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				b.Background(b.AnimateColor("bg", t.SurfaceHover.Mix(ink, unit(fill)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(t.Space(0.75), b.AnimateColor("line", t.Background.Mix(t.Text, unit(*picked == i)), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				b.TextColor(t.TextMuted.Mix(t.AccentText, unit(fill)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(b, s.Transform{Scale: 0.5}, time.Duration(i)*90*time.Millisecond).Children(func() {
					mark := l.Icon
					switch {
					case l.Done:
						mark = "check"
					case !open:
						mark = "lock"
					}
					glyph(mark, 22)
				})
				right := x <= w/2
				room := max(t.Space(10), w/2-amp/2-node/2-t.Space(6))
				// TODO(mygo 1.0): .Top(y - t.Space(4.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Width(room) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				col := ui.Column().Style(s.Position(s.Absolute), s.Top(y-t.Space(4.5)), s.Width(room), s.Gap(t.Space(0.5)))
				if right {
					// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
					col.Left(x + node/2 + t.Space(3))
				} else {
					// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Left is an attribute now: put s.Left(…) in the element's Style, given a signal or a function of the state
					col.Left(x - node/2 - t.Space(3) - room).AlignItems(s.End)
				}
				col.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, unit(!open))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(room) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(l.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.TextMuted, unit(!open))), s.MaxWidth(room), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(room) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf(o.Meta, i+1, l.Minutes)).Style(s.FontSize(t.Rem(0.68)), s.MaxWidth(room), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && open && *picked != i {
					*picked = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("LessonPath", "picked", "lesson", i)
				}
			}
		})
	})
	return root
}
