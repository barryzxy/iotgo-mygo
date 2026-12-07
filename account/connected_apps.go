package account

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// App is one connected third-party app; Icon is optional.
type App struct {
	ID, Name, Access, Since, Icon string
}

// ConnectedAppsOptions word the card; Label takes action and app.
type ConnectedAppsOptions struct{ Title, Disconnect, Empty, Label string }

// ConnectedApps disconnects apps; cue Close.
func ConnectedApps(apps *[]App, o ConnectedAppsOptions) ui.Element {
	c := ui.Current()
	if apps == nil {
		panic("account: ConnectedApps needs apps")
	}
	ids := make([]string, len(*apps))
	for i, a := range *apps {
		if a.Name == "" || a.Access == "" || a.Since == "" {
			panic(fmt.Sprintf("account: ConnectedApps %q needs a name, access and since", a.ID))
		}
		ids[i] = a.ID
	}
	unique("ConnectedApps", ids)
	def(&o.Title, "Connected apps")
	def(&o.Disconnect, "Disconnect")
	def(&o.Empty, "No apps connected")
	def(&o.Label, "%s %s")
	t := c.Theme()
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := card().Role(ui.RoleList)
	cut := -1
	root.Children(func() {
		kit.CardHead("plug", o.Title, func() { kit.Chip(fmt.Sprint(len(*apps)), s.Palette.Accent) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			if len(*apps) == 0 {
				empty("unplug", o.Empty)
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, a := range *apps {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(a.ID)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).
					Transition(rowExit)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					mark := a.Icon
					def(&mark, "plug")
					tile(mark, inks[i%len(inks)], t.Space(9))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(a.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(a.Access).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
							dot()
							// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(a.Since).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
						})
					})
					b := outline(fmt.Sprintf(o.Label, o.Disconnect, a.Name), o.Disconnect, "unplug", s.Palette.Danger)
					// TODO(mygo 1.0): this handler changes cut, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						cut = i
					})
				})
			}
		})
	})
	if cut >= 0 {
		*apps = slices.Delete(slices.Clone(*apps), cut, cut+1)
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("ConnectedApps", "disconnected", "count", len(*apps))
	}
	return root
}
