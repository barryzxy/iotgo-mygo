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
	if state == nil {
		panic("social: PostActions needs state")
	}
	return postActions(ptrBool(&state.Liked), ptrBool(&state.Saved), ptrString(&state.Action), o)
}

// postActions draws the row from the signals that stand for the state. Post makes
// its own mirrors and passes them here, so the like count above and the heart
// below follow one value instead of two that drift apart.
func postActions(liked *ui.Signal[bool], saved *ui.Signal[bool], picked *ui.Signal[string], o PostActionsOptions) ui.Element {
	c := ui.Current()
	def(&o.Like, "Like")
	def(&o.Comment, "Comment")
	def(&o.Share, "Share")
	def(&o.Save, "Save")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Justify(s.SpaceBetween)).Role(ui.RoleGroup)
	root.Children(func() {
		actions := []struct {
			id, label, mark string
			on              func() bool
			ink             s.Color
		}{
			{"like", o.Like, "heart", liked.Get, s.Palette.Danger},
			{"comment", o.Comment, "message-circle", func() bool { return false }, s.Palette.Accent},
			{"share", o.Share, "repeat-2", func() bool { return false }, s.Palette.Success},
			{"save", o.Save, "bookmark", saved.Get, s.Palette.Accent},
		}
		for _, action := range actions {
			b := kit.Press(ui.ButtonBase().Label(action.label).Style(s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(999), s.NoShrink(true)).Checked(action.on)).Key(action.id)
			// Hover is a signal because the element no longer answers Hovered() from
			// inside a binding; the ink reads it the way the old code read the element.
			hovered := ui.NewSignal(false)
			b.OnHover(hovered.Set)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(action.ink.Alpha(0.1), max(unit(hovered.Get()), unit(action.on())))
			}, ui.Snappy).Get))
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(action.ink, max(unit(hovered.Get())*0.7, unit(action.on()))) }, ui.Snappy).Get))
			b.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					// Show remounts the branch when the state flips, which is what the old
					// c.Key(action.on) did to replay the arrival; the mark pops in half-faded.
					ui.Show(action.on, func() {
						kit.ArriveFade(glyph(action.mark, 16), s.Transform{Scale: 1.5}, 0.5, 0)
					}, func() {
						glyph(action.mark, 16)
					})
					ui.Text(action.label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			b.OnClick(func() {
				switch action.id {
				case "like":
					liked.Set(!liked.Get())
				case "save":
					saved.Set(!saved.Get())
				default:
					picked.Set(action.id)
				}
				sound.Play(sound.Pop)
				kit.Log("PostActions", "action", "id", action.id)
			})
		}
	})
	return root
}
