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
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	openSig := hostOpen(root, open)
	from := t.Space(72)
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		from = -from
	}
	ui.Show(openSig, func() {
		ui.Overlay(func() {
			// TODO(mygo 1.0): .Width(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			panel := ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetEnd(0), s.Width(t.Space(72)), s.Padding(theme.InsetCard.Pad()), s.Gap(t.Space(3)), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border)).Role(ui.RoleDialog).Label(title)
			kit.Arrive(panel, s.Transform{X: from}, 0).Children(func() {
				heading(title, o.Close).OnClick(func() {
					openSig.Set(false)
					*open = false
					root.SetChanged()
				})
				for i, p := range props {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(1.5), 0)).Children(func() {
						// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(p.Name).Style(s.Width(t.Space(24)), s.NoShrink(true))
						ui.Text(p.Value).Style(s.Grow(1))
					}).Key(i)
				}
			})
			// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			panel.OnShortcut(0, ui.KeyEscape, func() {
				openSig.Set(false)
				*open = false
				root.SetChanged()
			})
		})
	})
	moved(openSig, "Inspector", func() { sound.Play(sound.Open) }, nil)
	return root
}
