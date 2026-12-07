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
	//// The opened story is owned by the caller as a plain string; mirror
	//// it into a signal so the checked state and the hover ink recompute,
	//// and write it back.
	on := ptrString(opened)
	root := ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).FocusGroup(ui.Horizontal).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Row().Style(s.Gap(t.Space(3)), s.Padding(t.Space(1)))
		strip.Children(func() {
			for i, story := range stories {
				lit := func() bool { return on.Get() == story.ID }
				b := kit.Press(ui.ButtonBase().Label(story.User.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1)), s.Radius(t.Radius), s.NoShrink(true)).Checked(lit)).Key(story.ID)
				hovered := ui.NewSignal(false)
				b.OnHover(hovered.Set)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(hovered.Get())) }, ui.Snappy).Get))
				kit.Stagger(strip, b, i).Children(func() {
					frame := ui.Box().Style(s.Width(t.Space(17)), s.Height(t.Space(17))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
					// The ring fades out as the story is marked seen. Animated values are
					// made once now and read with Get; a Draw follows nothing, so the watch
					// asks for the frames the easing needs.
					seen := ui.AnimateTo(func() float32 { return unit(story.Seen) }, ui.Smooth)
					ui.Watch(seen.Get, func(_, _ float32) { frame.Repaint() })
					frame.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
						cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(0.5)
						p.StrokePath(ring(cx, cy, rad), 1, s.Palette.Border)
						if v := seen.Get(); v < 1 {
							p.StrokePathConicGradient(ring(cx, cy, rad), t.Space(0.75), ui.ConicGradient{Stops: []ui.GradientStop{
								{Color: s.Palette.Accent.Alpha(1 - v), At: 0}, {Color: s.Palette.Danger.Alpha(1 - v), At: 0.5}, {Color: s.Palette.Warning.Alpha(1 - v), At: 0.75},
								{Color: s.Palette.Accent.Alpha(1 - v), At: 1}}})
						}
					}))
					frame.Children(func() { avatar(story.User, t.Space(14)) })
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(17)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.TextMuted, unit(story.Seen))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(story.User.Name).Style(s.FontSize(t.Rem(0.72)), s.MaxWidth(t.Space(17)), s.SingleLine(true), s.TextColor(t.Text.Mix(t.TextMuted, unit(story.Seen))))
				})
				// The click writes the signal; ptrString mirrors it back into the
				// caller's string, so *opened stays the source of truth outside the view.
				b.OnClick(func() {
					on.Set(story.ID)
					sound.Play(sound.Open)
					kit.Log("StoryRing", "opened", "index", i)
				})
			}
		})
	})
	return root
}
