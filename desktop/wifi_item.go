package desktop

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Network is a Wi-Fi network; Bars is 0 to 3.
type Network struct {
	Name   string
	Bars   int
	Secure bool
}

// WifiItemOptions word the item, its menu and the empty state.
type WifiItemOptions struct{ Label, Title, Empty string }

// WifiItem is a Wi-Fi menu; opening reports; cue Select.
func WifiItem(networks []Network, current *string, o WifiItemOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "Wi-Fi")
	def(&o.Title, "Networks")
	def(&o.Empty, "No networks found")
	names := make([]string, len(networks))
	for i, n := range networks {
		if n.Bars < 0 || n.Bars > 3 {
			panic(fmt.Sprintf("desktop: WifiItem network %q needs 0 to 3 bars", n.Name))
		}
		names[i] = n.Name
	}
	unique("WifiItem", names)
	if current == nil || (*current != "" && !slices.Contains(names, *current)) {
		panic(fmt.Sprintf("desktop: WifiItem %q needs a current network, or none", o.Label))
	}
	t := c.Theme()
	signal := func(bars int) string { return [4]string{"wifi-zero", "wifi-low", "wifi-high", "wifi"}[bars] }
	at := slices.Index(names, *current)
	root := ui.Column().Style(s.Align(s.Start)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(o.Label).Role(ui.RoleMenuButton).Expanded(*open).Style(s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Background(trigger.AnimateColor("bg", s.Palette.Border.Alpha(0.6*max(unit(trigger.Hovered()), unit(*open))), ui.Snappy))
		trigger.Children(func() {
			mark := "wifi-off"
			if at >= 0 {
				mark = signal(networks[at].Bars)
			}
			glyph(mark, 16).ContentTransition(ui.ContentTransition{})
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		trigger.OnClick(func() {
			*open = !*open
			if *open {
				root.SetChanged()
				sound.Play(sound.Open)
				kit.Log("WifiItem", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Margin(t.Space(1), 0, 0, 0).MinWidth(t.Space(60)).Padding(t.Space(1)).Gap(t.Space(0.5)).Radius(t.Radius).
				Background(s.Palette.Background).Border(1, s.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0, 0)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)))
			if len(networks) == 0 {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("empty")
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2))).Children(func() {
					glyph("wifi-off", 14).Style(s.TextColor(s.Palette.TextMuted))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
				})
			}
			// TODO(mygo 1.0): .MaxHeight(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, n := range networks {
					c.Key(strconv.Quote(n.Name))
					on := i == at
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					item := kit.Press(ui.ButtonBase().Label(n.Name).Role(ui.RoleMenuItem).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					item.Background(item.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(item.Hovered())), ui.Snappy))
					item.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							dot := ui.Box().Size(t.Space(6), t.Space(6)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							dot.Background(t.SurfaceHover.Mix(t.Accent, unit(on)))
							dot.Children(func() {
								// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.AccentText, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								glyph(signal(n.Bars), 14).Style(s.TextColor(t.Text.Mix(t.AccentText, unit(on))))
							})
							// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(n.Name).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if n.Secure {
								glyph("lock", 12).Style(s.TextColor(s.Palette.TextMuted))
							}
						})
					})
					// TODO(mygo 1.0): this handler changes *current, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					item.OnClick(func() {
						*open = false
						if !on {
							*current = n.Name
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("WifiItem", "joined", "index", i)
						}
					})
				}
			})
		})
	})
	return root
}
