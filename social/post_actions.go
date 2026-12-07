package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PostActionsOptions are the post action labels.
type PostActionsOptions struct{ Like, Comment, Share, Save string }

// PostActions toggles like and save, comment and share; cue Pop.
func PostActions(state *PostState, o PostActionsOptions) ui.Element {
	c := ui.Current()
	if state == nil {
		panic("social: PostActions needs state")
	}
	def(&o.Like, "Like")
	def(&o.Comment, "Comment")
	def(&o.Share, "Share")
	def(&o.Save, "Save")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Justify(s.SpaceBetween)).Role(ui.RoleGroup)
	root.Children(func() {
		actions := []struct {
			id, label, mark string
			on              bool
			ink             s.Color
		}{
			{"like", o.Like, "heart", state.Liked, s.Palette.Danger},
			{"comment", o.Comment, "message-circle", false, s.Palette.Accent},
			{"share", o.Share, "repeat-2", false, s.Palette.Success},
			{"save", o.Save, "bookmark", state.Saved, s.Palette.Accent},
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, action := range actions {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(action.id)
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(action.label).Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).Checked(action.on))
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := unit(b.Hovered())
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Background(b.AnimateColor("bg", t.Background.Mix(action.ink.Alpha(0.1), max(hover, unit(action.on))), ui.Snappy))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(action.ink, max(hover*0.7, unit(action.on))), ui.Snappy))
			b.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					c.Key(action.on)
					mark := glyph(action.mark, 16)
					if action.on {
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 0.5 was left out)
						kit.Arrive(mark, s.Transform{Scale: 1.5}, 0)
					}
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(action.label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			// TODO(mygo 1.0): this handler changes state.Liked, state.Saved, state.Action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				switch action.id {
				case "like":
					state.Liked = !state.Liked
				case "save":
					state.Saved = !state.Saved
				default:
					state.Action = action.id
				}
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("PostActions", "action", "id", action.id)
			})
		}
	})
	return root
}
