package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SwitchWindow is an open window: its app, title and icon.
type SwitchWindow struct{ App, Title, Icon string }

// WindowSwitcherOptions word the next button.
type WindowSwitcherOptions struct{ Next string }

// WindowSwitcher is an alt-tab strip; next cycles; cue Tick.
func WindowSwitcher(windows []SwitchWindow, current *int, o WindowSwitcherOptions) (root, next ui.Element) {
	c := ui.Current()
	def(&o.Next, "Next window")
	titles := make([]string, len(windows))
	for i, w := range windows {
		if w.Icon == "" || w.App == "" {
			panic(fmt.Sprintf("desktop: WindowSwitcher window %q needs an app and an icon", w.Title))
		}
		titles[i] = w.Title
	}
	unique("WindowSwitcher", titles)
	if len(windows) == 0 || current == nil || *current < 0 || *current >= len(windows) {
		panic(fmt.Sprintf("desktop: WindowSwitcher needs windows and a current one, got %d", len(windows)))
	}
	t := c.Theme()
	pick := func(i int) {
		*current = i
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("WindowSwitcher", "current", "index", i)
	}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.96)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.SurfaceHover.Alpha(0.96)), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)}), s.Align(s.Center)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.95}, 0)
	root.Children(func() {
		// TODO(mygo 1.0): .MaxWidth(t.Space(120)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.MaxWidth(t.Space(120))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
				for i, w := range windows {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(strconv.Quote(w.Title))
					on := i == *current
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Border(s.Palette.Accent.Alpha(unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := ui.ButtonBase().Label(w.Title).Checked(on).Style(s.Padding(t.Space(2)), s.Radius(t.Radius*1.5), s.BorderWidth(2), s.BorderColor(s.Palette.Accent.Alpha(unit(on))))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", s.Palette.Border.Alpha(0.5*unit(b.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on)), ui.Snappy))
					b.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							thumb := ui.Box().Size(t.Space(22), t.Space(15)).Style(s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Align(s.Center), s.Justify(s.Center))
							thumb.Draw(func(p *ui.Painter, r ui.Rect) {
								p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W, H: t.Space(2.5)}, s.Palette.SurfaceHover, 0)
								for k := range 3 {
									p.Fill(ui.Rect{X: r.X + t.Space(2), Y: r.Y + t.Space(4) + float32(k)*t.Space(2), W: r.W * (0.7 - 0.15*float32(k)), H: t.Space(0.75)}, s.Palette.Border, 999)
								}
							})
							thumb.Children(func() {
								tile(w.Icon, s.Palette.Accent, t.Space(8)).Style(s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
							})
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(22)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(w.App).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(22)), s.SingleLine(true))
						})
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && !on {
						pick(i)
					}
				}
			})
		})
		c.Key(strconv.Quote(windows[*current].Title))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(100)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Arrive(kit.Muted(windows[*current].Title).Style(s.FontSize(t.Rem(0.78)), s.MaxWidth(t.Space(100)), s.SingleLine(true)), s.Transform{Y: t.Space(1)}, 0)
		c.Key("next")
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		next = kit.Press(ui.ButtonBase().Label(o.Next).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999)).Disabled(len(windows) < 2))
		next.Background(next.AnimateColor("bg", t.Background.Mix(t.Border, unit(next.Hovered())), ui.Snappy)).Border(1, s.Palette.Border)
		next.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Next).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(40)), s.SingleLine(true))
				glyph("arrow-right", 12)
			})
		})
		if next.Clicked() && len(windows) > 1 {
			pick((*current + 1) % len(windows))
		}
	})
	return root, next
}
