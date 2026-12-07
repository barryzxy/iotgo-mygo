package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Prop is one named value an Inspector lists.
type Prop struct{ Name, Value string }

// InspectorOptions tune an Inspector.
type InspectorOptions struct {
	// Close names the close button.
	Close string
}

// Inspector is a right panel of properties; it slides in.
func Inspector(title string, props []Prop, open *bool, o InspectorOptions) ui.Element {
	c := ui.Current()
	if title == "" || open == nil {
		panic(fmt.Sprintf("overlay: Inspector %q needs open", title))
	}
	for _, p := range props {
		if p.Name == "" {
			panic(fmt.Sprintf("overlay: Inspector %q props need names", title))
		}
	}
	def(&o.Close, "Close")
	t := c.Theme()
	root := ui.Box()
	from := t.Space(72)
	if c.Direction() == ui.RightToLeft {
		from = -from
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if *open {
		ui.Overlay(func() {
			// TODO(mygo 1.0): .Width(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			panel := ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetEnd(0), s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(3)), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)).Role(ui.RoleDialog).Label(title)
			kit.Arrive(panel, s.Transform{X: from}, 0).Children(func() {
				heading(title, o.Close).OnClick(func() {
					*open = false
					root.SetChanged()
				})
				for i, p := range props {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(1.5), 0)).Children(func() {
						// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(p.Name).Style(s.Width(t.Space(24)), s.NoShrink(true))
						ui.Text(p.Value).Style(s.Grow(1))
					})
				}
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			panel.OverlayShortcut(0, ui.KeyEscape, func() {
				*open = false
				root.SetChanged()
			})
		})
	}
	if opened, _ := moved(root, *open, "Inspector"); opened {
		sound.Play(sound.Open)
	}
	return root
}
