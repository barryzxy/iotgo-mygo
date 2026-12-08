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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(t.Space(80)), s.Gap(t.Space(1)), s.Padding(t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: kit.Shade(0.12)}))
	query := ui.NewSignal("")
	hi := ui.NewSignal(0)
	id := root.ID()
	// current holds the matches from the last redraw so the search field's
	// shortcuts and submit can act on them after the view has run its once pass.
	var current []int
	choose := func(i int) {
		*chosen = i
		sound.Play(sound.Select)
		kit.Log("Commander", "chose", "index", i)
	}
	return root.Children(func() {
		field := ui.SearchField(query)
		field.Label(label).Style(s.Width(s.Fill))
		field.OnChange(func() { hi.Set(0) })
		field.OnSubmit(func() {
			if len(current) > 0 {
				choose(current[hi.Peek()])
			}
		})
		field.OnShortcut(0, ui.KeyDown, func() { hi.Set(min(hi.Peek()+1, len(current)-1)) })
		field.OnShortcut(0, ui.KeyUp, func() { hi.Set(max(hi.Peek()-1, 0)) })
		// The rows follow the query and the highlight: this block re-runs when
		// either moves, so the accent slides between rows via the match on root.
		ui.Dynamic(func() {
			q := strings.ToLower(strings.TrimSpace(query.Get()))
			current = current[:0]
			for i, cmd := range commands {
				if len(current) < 8 && strings.Contains(strings.ToLower(cmd), q) {
					current = append(current, i)
				}
			}
			at := max(0, min(hi.Get(), len(current)-1))
			if len(current) == 0 {
				kit.Muted(o.Empty).Key("empty").Style(s.Padding(t.Space(2)), kit.Enter)
			}
			for n, i := range current {
				b := ui.ButtonBase().Label(commands[i]).Style(s.Width(s.Fill), s.Radius(t.Radius)).Key(i)
				b.Children(func() {
					stack(n == at, func() ui.Element {
						return ui.Box().Style(s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12))).Style(glide(id))
					}, func() ui.Element {
						return ui.Box().Style(s.Width(s.Fill), s.Padding(theme.InsetBar.Pad())).Children(func() { ui.Text(commands[i]).Style(s.SingleLine(true)) })
					})
				})
				// Only a pointer arriving takes the highlight.
				b.OnHover(func(in bool) {
					if in {
						hi.Set(n)
					}
				})
				b.OnClick(func() { choose(i) })
			}
		})
	})
}
