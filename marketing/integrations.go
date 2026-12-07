package marketing

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Integration is one app tile.
type Integration struct {
	Name, Text, Icon string
	Connected        bool
}

// IntegrationsOptions word the section; Connected tags linked apps.
type IntegrationsOptions struct{ Title, Text, Connected string }

// Integrations is a grid of app tiles; cue Tap.
func Integrations(apps []Integration, opened *string, o IntegrationsOptions) ui.Element {
	c := ui.Current()
	def(&o.Connected, "Connected")
	names := make([]string, len(apps))
	for i, a := range apps {
		if strings.TrimSpace(a.Icon) == "" {
			panic(fmt.Sprintf("marketing: Integrations %q app %q needs an icon", o.Title, a.Name))
		}
		names[i] = a.Name
	}
	if len(apps) == 0 || opened == nil || *opened != "" && !slices.Contains(names, *opened) {
		panic(fmt.Sprintf("marketing: Integrations %q needs apps and an opened app among them", o.Title))
	}
	unique("Integrations", names)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("grid")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)))
		grid.Children(func() {
			for i, a := range apps {
				on := a.Name == *opened
				c.Key(strconv.Quote(a.Name))
				// TODO(mygo 1.0): .Basis(t.Space(52)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(a.Name).Checked(on).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Grow(1), s.Basis(t.Space(52)), s.MinWidth(0), s.Gap(t.Space(2)), s.Padding(t.Space(4)), s.Radius(t.Radius*1.5)))
				lit := unit(on || b.Hovered())
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.Accent, 0.04*lit), ui.Snappy))
				b.Border(1, b.AnimateColor("line", t.Border.Mix(t.Accent, lit), ui.Snappy))
				kit.Stagger(grid, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						tile(a.Icon, s.Palette.Accent, t.Space(10))
						if a.Connected {
							kit.Chip(o.Connected, s.Palette.Success)
						}
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(a.Name).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					if a.Text != "" {
						kit.Muted(a.Text).FontSize(t.Rem(0.78)).FillWidth().Wrap()
					}
				})
				if b.Clicked() {
					sound.Play(sound.Tap)
					kit.Log("Integrations", "opened", "index", i)
					if !on {
						*opened = a.Name
						root.SetChanged()
					}
				}
			}
		})
	})
	return root
}
