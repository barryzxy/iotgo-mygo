package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RepostOptions word the trigger and menu; hints are optional.
type RepostOptions struct{ Repost, Quote, RepostHint, QuoteHint string }

// Repost chooses repost or quote from a menu; cue Pop.
func Repost(action *string, o RepostOptions) ui.Element {
	c := ui.Current()
	if action == nil {
		panic("social: Repost needs action state")
	}
	def(&o.Repost, "Repost")
	def(&o.Quote, "Quote")
	def(&o.RepostHint, "Share it with your followers")
	def(&o.QuoteHint, "Add your thoughts")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Start)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	done := *action != ""
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := kit.Press(ui.ButtonBase().Label(o.Repost).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(*open))
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		hover := unit(b.Hovered() || *open)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Success.Alpha(0.12), max(hover, unit(done))) }, ui.Snappy).Get))
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, max(hover, unit(done))) }, ui.Snappy).Get))
		b.Children(func() {
			kit.Arrive(glyph("repeat-2", 16), s.Transform{Rotate: -180, Scale: 0.6}, 0).Key(*action)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Repost).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*open = !*open
			sound.Play(sound.Pop)
			kit.Log("Repost", "menu", "open", *open)
		})
		ui.Column().Children(func() {
			if !*open {
				return
			}
			// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			menu := ui.Column().Style(s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.Palette.
				Text.Alpha(0.14)})).Transition(kit.Enter)
			menu.Children(func() {
				for _, item := range []struct{ id, label, hint, mark string }{
					{"repost", o.Repost, o.RepostHint, "repeat-2"}, {"quote", o.Quote, o.QuoteHint, "pen-line"},
				} {
					c.Key(item.id)
					on := *action == item.id
					// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					choice := kit.Press(ui.ButtonBase().Label(item.label).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					choice.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(choice.Hovered())) }, ui.Snappy).Get))
					choice.Children(func() {
						// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.12)), s.TextColor(s.Palette.
							Success)).Children(func() { glyph(item.mark, 16) })
						ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(item.label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(item.hint).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						})
						c.Key(on)
						if on {
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.4}, 0)
						}
					})
					// TODO(mygo 1.0): this handler changes *action, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					choice.OnClick(func() {
						*action = item.id
						*open = false
						root.SetChanged()
						sound.Play(sound.Pop)
						kit.Log("Repost", "selected", "id", item.id)
					})
				}
			})
		}).Key("menu")
	})
	return root
}
