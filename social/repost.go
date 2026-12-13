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
	t := ui.Untrack(c.Theme)
	// ui.Local is gone: the menu's open flag and the picked action are signals made
	// with the component, and ptrString keeps the caller's string in step.
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	act := ptrString(action)
	done := func() bool { return act.Get() != "" }
	root := ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Start)).Role(ui.RoleGroup)
	root.Children(func() {
		hovered := ui.NewSignal(false)
		b := kit.Press(ui.ButtonBase().Label(o.Repost).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(open))
		b.OnHover(hovered.Set)
		// The trigger stays lit while the menu is open, which is what the old code
		// read off the element and the local together.
		hover := func() float32 { return max(unit(hovered.Get()), unit(open.Get())) }
		b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Success.Alpha(0.12), max(hover(), unit(done()))) }, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, max(hover(), unit(done()))) }, ui.Snappy).Get))
		b.Children(func() {
			// The mark arrives once, with the view: replaying the spin on every pick
			// needed c.Key to remount it, and nothing here watches for that again.
			kit.Arrive(glyph("repeat-2", 16).Key("mark"), s.Transform{Rotate: -180, Scale: 0.6}, 0)
			ui.Text(o.Repost).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
		})
		b.OnClick(func() {
			open.Set(!open.Get())
			sound.Play(sound.Pop)
			kit.Log("Repost", "menu", "open", open.Get())
		})
		ui.Column().Children(func() {
			// Show runs the branch only while the menu is open and rebuilds it each
			// time, which is what the old early return plus c.Key were doing.
			ui.Show(open, func() {
				menu := ui.Column().Style(s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: s.Palette.
					Text.Alpha(0.14)}))
				menu.Style(kit.Enter)
				menu.Children(func() {
					for _, item := range []struct{ id, label, hint, mark string }{
						{"repost", o.Repost, o.RepostHint, "repeat-2"}, {"quote", o.Quote, o.QuoteHint, "pen-line"},
					} {
						on := func() bool { return act.Get() == item.id }
						itemHovered := ui.NewSignal(false)
						choice := kit.Press(ui.ButtonBase().Label(item.label).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Checked(on)).Key(item.id)
						choice.OnHover(itemHovered.Set)
						choice.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(itemHovered.Get())) }, ui.Snappy).Get))
						choice.Children(func() {
							ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.12)), s.TextColor(s.Palette.
								Success)).Children(func() { glyph(item.mark, 16) })
							ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
								ui.Text(item.label).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
								kit.Muted(item.hint).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							})
							ui.Show(on, func() {
								kit.Arrive(glyph("check", 14).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.4}, 0)
							})
						})
						choice.OnClick(func() {
							act.Set(item.id)
							open.Set(false)
							sound.Play(sound.Pop)
							kit.Log("Repost", "selected", "id", item.id)
						})
					}
				})
			})
		}).Key("menu")
	})
	return root
}
