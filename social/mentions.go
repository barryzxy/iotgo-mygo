package social

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MentionsOptions word the editor and the empty suggestion list.
type MentionsOptions struct{ Placeholder, Empty string }

// Mentions suggests people after @ while typing; cue Select.
func Mentions(text *string, users []User, selected *string, o MentionsOptions) ui.Element {
	c := ui.Current()
	if text == nil || len(users) == 0 || selected == nil {
		panic("social: Mentions needs text, users, and selection")
	}
	ids := make([]string, len(users))
	for i, user := range users {
		validUser("Mentions", user)
		if strings.TrimPrefix(user.Handle, "@") == "" {
			panic(fmt.Sprintf("social: Mentions user %q needs a handle", user.Name))
		}
		ids[i] = user.ID
	}
	unique("Mentions", ids)
	def(&o.Placeholder, "Write with @mentions")
	def(&o.Empty, "No one matches")
	t := ui.Untrack(c.Theme)
	// ui.Local is gone, so the two pieces of editor state are signals made with the
	// component. caret is where the cursor stood and outlives focus, which a
	// suggestion click takes away; pendingCaret is a caret the click asked for and
	// the area has yet to apply.
	body := ptrString(text)
	caret := ui.NewSignal[int](-1)
	pendingCaret := ui.NewSignal[int](-1)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleGroup)
	var in *ui.TextAreaElement
	root.Children(func() {
		field := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background))
		field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(field.FocusWithin())) }, ui.Snappy).Get))
		field.Children(func() {
			in = ui.TextAreaBase(body).Lines(2, 4).Placeholder(o.Placeholder)
			in.Label(o.Placeholder).Style(s.Width(s.Fill), s.FontSize(t.Rem(0.9)))
			//// The caret only moves the token while the text does, so it is
			//// read on the changes the area reports instead of every frame.
			in.OnChange(func() {
				_, end := in.TextSelection()
				caret.Set(end)
			})
		})
		// A click cannot set the caret itself: the area it belongs to is being
		// rebuilt around it, so the watch applies it once the new one is there.
		ui.Watch(pendingCaret.Get, func(v, _ int) {
			if v < 0 {
				return
			}
			in.Focus()
			in.SetTextSelection(v, v)
			caret.Set(v)
			pendingCaret.Set(-1)
		})
		//// The token runs from the last @ to the caret. Dynamic is what
		//// makes this part of the view over again as the text moves, which
		//// the rebuild used to do.
		ui.Dynamic(func() {
			runes := []rune(body.Get())
			at := caret.Get()
			pos := len(runes)
			if at >= 0 {
				pos = min(at, len(runes))
			}
			before, after := string(runes[:pos]), string(runes[pos:])
			mark := strings.LastIndex(before, "@")
			if mark < 0 {
				return
			}
			query := before[mark+1:]
			if strings.ContainsAny(query, " \t\n") {
				return
			}
			panel := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: s.Palette.
				Text.Alpha(0.12)})).Key("suggestions")
			kit.Arrive(panel, s.Transform{Y: -t.Space(1)}, 0).Children(func() {
				shown := 0
				for _, user := range users {
					handle := strings.TrimPrefix(user.Handle, "@")
					if !strings.HasPrefix(strings.ToLower(handle), strings.ToLower(query)) {
						continue
					}
					b := kit.Press(ui.ButtonBase().Label(user.Handle).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))).Key(user.ID)
					hovered := ui.NewSignal(false)
					b.OnHover(hovered.Set)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(hovered.Get())) }, ui.Snappy).Get))
					kit.Stagger(panel, b, shown).Children(func() {
						avatar(user, t.Space(8))
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text(user.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							lo, hi := kit.IndexFold(handle, query)
							ui.Spans(kit.Marked(t, "@"+handle, lo+1, hi+1)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						})
					})
					shown++
					b.OnClick(func() {
						// Writing the mirror rewrites the caller's text, and the watch above
						// puts the caret after the mention once the panel has been remade.
						head := before[:mark] + "@" + handle + " "
						body.Set(head + strings.TrimLeft(after, " "))
						pendingCaret.Set(utf8.RuneCountInString(head))
						*selected = user.ID
						sound.Play(sound.Select)
						kit.Log("Mentions", "selected")
					})
				}
				if shown == 0 {
					ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2)), s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph("at-sign", 14)
						ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
					})
				}
			})
		})
	})
	return root
}
