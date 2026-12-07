package navigation

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommanderOptions tune a Commander.
type CommanderOptions struct {
	// Empty shows when no command matches.
	Empty string
}

// Commander is a searchable command list; the highlight slides.
func Commander(label string, commands []string, chosen *int, o CommanderOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(commands) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(commands) {
		panic(fmt.Sprintf("navigation: Commander %q needs commands and a choice or -1", label))
	}
	def(&o.Empty, "No matches")
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(80)), s.Gap(t.Space(1)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: kit.Shade(0.12)}))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	query := ui.Local(root, "query", func() string { return "" })
	hi := ui.Local(root, "hi", func() int { return 0 })
	pointed := ui.Local(root, "pointed", func() int { return -1 })
	id := root.ID()
	choose := func(i int) {
		*chosen = i
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("Commander", "chose", "index", i)
	}
	return root.Children(func() {
		field := ui.SearchField(query).Label(label).Style(s.Width(s.Fill))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		field.OnChange(func() {
			*hi = 0
		})
		q := strings.ToLower(strings.TrimSpace(*query))
		var matches []int
		for i, cmd := range commands {
			if len(matches) < 8 && strings.Contains(strings.ToLower(cmd), q) {
				matches = append(matches, i)
			}
		}
		*hi = max(0, min(*hi, len(matches)-1))
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
		switch {
		case field.Shortcut(0, ui.KeyDown):
			*hi = min(*hi+1, len(matches)-1)
		case field.Shortcut(0, ui.KeyUp):
			*hi = max(*hi-1, 0)
		case field.Submitted() && len(matches) > 0:
			choose(matches[*hi])
		}
		if len(matches) == 0 {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			kit.Muted(c.Key("empty"), o.Empty).Style(s.Padding(t.Space(2))).Transition(kit.Enter)
		}
		// Rows first: the highlight settles before any is drawn.
		rows := make([]ui.Element, len(matches))
		now := -1
		for n, i := range matches {
			rows[n] = ui.ButtonBase().Label(commands[i]).Style(s.Width(s.Fill), s.Radius(t.Radius)).Key(i)
			// Only a pointer arriving takes the highlight.
			if rows[n].Hovered() {
				if now = i; *pointed != i {
					*hi = n
				}
			}
		}
		*pointed = now
		for n, i := range matches {
			b := rows[n]
			b.Children(func() {
				stack(n == *hi, func() ui.Element {
					// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					return ui.Box().Style(s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Transition(glide(id))
				}, func() ui.Element {
					// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					return ui.Box().Style(s.Width(s.Fill), s.Padding(theme.InsetBar.Pad())).Children(func() { ui.Text(commands[i]).Style(s.SingleLine(true)) })
				})
			})
			b.OnClick(func() {
				choose(i)
			})
		}
	})
}
