package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Story is one user's story ring.
type Story struct {
	ID   string
	User User
	Seen bool
}

// StoryRing opens unseen story avatars; cue Open.
func StoryRing(stories []Story, opened *string) ui.Element {
	c := ui.Current()
	if len(stories) == 0 || opened == nil {
		panic("social: StoryRing needs stories and state")
	}
	ids := make([]string, len(stories))
	for i, story := range stories {
		validUser("StoryRing", story.User)
		ids[i] = story.ID
	}
	unique("StoryRing", ids)
	t := c.Theme()
	root := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Row().Style(s.Gap(t.Space(3)), s.Padding(t.Space(1)))
		strip.Children(func() {
			for i, story := range stories {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(story.ID)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(story.User.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1)), s.Radius(t.Radius), s.NoShrink(true)).Checked(*opened == story.ID))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
				kit.Stagger(strip, b, i).Children(func() {
					frame := ui.Box().Size(t.Space(17), t.Space(17)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					seen := frame.AnimateTo("seen", unit(story.Seen), ui.Smooth)
					frame.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(0.5)
						p.StrokePath(ring(cx, cy, rad), 1, s.Palette.Border)
						if seen < 1 {
							p.StrokePathConicGradient(ring(cx, cy, rad), t.Space(0.75), ui.ConicGradient{Stops: []ui.GradientStop{
								{Color: s.Palette.Accent.Alpha(1 - seen), At: 0}, {Color: s.Palette.Danger.Alpha(1 - seen), At: 0.5}, {Color: s.Palette.Warning.Alpha(1 - seen), At: 0.75},
								{Color: s.Palette.Accent.Alpha(1 - seen), At: 1}}})
						}
					}))
					frame.Children(func() { avatar(story.User, t.Space(14)) })
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(17)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, unit(story.Seen))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(story.User.Name).Style(s.FontSize(t.Rem(0.72)), s.MaxWidth(t.Space(17)), s.SingleLine(true), s.TextColor(t.Text.Mix(t.TextMuted, unit(story.Seen))))
				})
				// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*opened = story.ID
					root.SetChanged()
					sound.Play(sound.Open)
					kit.Log("StoryRing", "opened", "index", i)
				})
			}
		})
	})
	return root
}
