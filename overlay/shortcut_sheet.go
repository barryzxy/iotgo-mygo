package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Shortcut is an action and the keys that run it.
type Shortcut struct {
	Label string
	Keys  []string
}

// ShortcutGroup is a titled group of shortcuts.
type ShortcutGroup struct {
	Title     string
	Shortcuts []Shortcut
}

// ShortcutSheetOptions tune a ShortcutSheet.
type ShortcutSheetOptions struct {
	// Close names the close button.
	Close string
}

// ShortcutSheet lists shortcuts by group in a dialog.
func ShortcutSheet(title string, groups []ShortcutGroup, open *bool, o ShortcutSheetOptions) ui.Element {
	c := ui.Current()
	if title == "" || len(groups) == 0 || open == nil {
		panic(fmt.Sprintf("overlay: ShortcutSheet %q needs groups and open", title))
	}
	for _, g := range groups {
		if g.Title == "" || len(g.Shortcuts) == 0 {
			panic(fmt.Sprintf("overlay: ShortcutSheet %q groups need titles and shortcuts", title))
		}
		for _, s := range g.Shortcuts {
			if s.Label == "" || len(s.Keys) == 0 {
				panic(fmt.Sprintf("overlay: ShortcutSheet %q shortcuts need labels and keys", title))
			}
		}
	}
	def(&o.Close, "Close")
	t := c.Theme()
	root := ui.Box()
	// TODO(mygo 1.0): Dismissed() is gone: overlays close by their open signal
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if dialog(open, t.Space(150), title, nil, func() {
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		heading(title, o.Close).OnClick(func() {
			*open = false
			root.SetChanged()
		})
		// TODO(mygo 1.0): .MaxHeight(t.Space(110)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(110))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(6))).Children(func() {
				for g, grp := range groups {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(g)
					// TODO(mygo 1.0): .Width(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					col := ui.Column().Style(style.Width(t.Space(60)), style.Gap(t.Space(2)))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(col, style.Transform{Y: t.Space(2)}, time.Duration(g)*40*time.Millisecond).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(grp.Title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.75)))
						for i, s := range grp.Shortcuts {
							c.Key(i)
							// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								ui.Text(s.Label).Style(style.Grow(1))
								// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Row().Style(style.Gap(t.Space(1))).Children(func() {
									for _, k := range s.Keys {
										typography.Kbd(k, false)
									}
								})
							})
						}
					})
				}
			})
		})
	}).Dismissed() {
		root.SetChanged()
	}
	switch opened, closed := moved(root, *open, "ShortcutSheet"); {
	case opened:
		sound.Play(sound.Open)
	case closed:
		sound.Play(sound.Close)
	}
	return root
}
