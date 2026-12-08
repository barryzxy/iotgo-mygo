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
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	var openSig *leaving
	// Own：这件自己用 moved 播开与合两声，底座就别再补一个 Close。
	openSig = dialog(root, hostOpen(root, open), t.Space(150), dialogOpts{Label: title, Own: true}, func() {
		heading(title, o.Close).OnClick(func() {
			openSig.Set(false)
		})
		ui.ScrollView().Style(style.Width(style.Fill), style.MaxHeight(t.Space(110))).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(6))).Children(func() {
				for g, grp := range groups {
					col := ui.Column().Style(style.Width(t.Space(60)), style.Gap(t.Space(2))).Key(g)
					kit.Arrive(col, style.Transform{Y: t.Space(2)}, time.Duration(g)*40*time.Millisecond).Children(func() {
						kit.Muted(grp.Title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(0.75)))
						for i, s := range grp.Shortcuts {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
								ui.Text(s.Label).Style(style.Grow(1))
								ui.Row().Style(style.Gap(t.Space(1))).Children(func() {
									for _, k := range s.Keys {
										typography.Kbd(k, nil)
									}
								})
							}).Key(i)
						}
					})
				}
			})
		})
	})
	onClosed(openSig.Signal, func() { root.SetChanged() })
	moved(openSig.Signal, "ShortcutSheet", func() { sound.Play(sound.Open) }, func() { sound.Play(sound.Close) })
	return root
}
