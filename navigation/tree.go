package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Node is a labeled destination; nil Children makes a leaf.
type Node struct {
	Label    string
	Children []Node
}

// nodes checks labels: present, slash-free, unique among siblings.
func nodes(component string, list []Node) {
	seen := map[string]bool{}
	for _, n := range list {
		if n.Label == "" || strings.Contains(n.Label, "/") || seen[n.Label] {
			panic(fmt.Sprintf("navigation: %s labels must be present, slash-free and unique among siblings: %q", component, n.Label))
		}
		seen[n.Label] = true
		nodes(component, n.Children)
	}
}

// branch is one tree build: shared state for every row.
type branch struct {
	component string
	changed   *bool
	open      map[string]bool
	chosen    *string
	glyph     func(n Node, open bool) string
	cue       sound.Cue
}

// rows builds list as indented rows under parent.
func (b branch) rows(list []Node, parent string, depth int) {
	c := ui.Current()
	t := c.Theme()
	back, forth := ui.KeyLeft, ui.KeyRight
	turn := float32(90)
	if c.Direction() == ui.RightToLeft {
		back, forth, turn = forth, back, -90
	}
	for _, n := range list {
		path := n.Label
		if parent != "" {
			path = parent + "/" + n.Label
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(path)
		folder, open := n.Children != nil, b.open[path]
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		r := kit.Press(ui.ButtonBase().Label(n.Label).Style(s.Width(s.Fill), s.Radius(t.Radius))).Transition(kit.Enter)
		if folder {
			r.Expanded(open)
		} else {
			r.Checked(path == *b.chosen)
		}
		bg := s.Palette.SurfaceHover.Alpha(0)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		switch {
		case path == *b.chosen:
			bg = s.Palette.Accent.Alpha(0.12)
		case r.Hovered():
			bg = s.Palette.SurfaceHover
		}
		toggle := func(to bool) {
			if folder && to != open {
				b.open[path] = to
				*b.changed = true
				sound.Play(sound.Toggle)
				kit.Log(b.component, "toggled", "depth", depth, "open", to)
			}
		}
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		if r.Shortcut(0, forth) {
			toggle(true)
		}
		if r.Shortcut(0, back) {
			toggle(false)
		}
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		r.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2), t.Space(1.5), t.Space(2)+float32(depth)*t.Space(4))).
				Children(func() {
					arrow := ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.NoShrink(true))
					if folder {
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						arrow.Style(s.Rotate(turn * arrow.AnimateTo("turn", unit(open), ui.Snappy))).Children(func() {
							ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
						})
					}
					if b.glyph != nil {
						ui.Icon(icon.Must(b.glyph(n, open))).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
					}
					ui.Text(n.Label).Style(s.SingleLine(true))
				})
		})
		// TODO(mygo 1.0): this handler changes *b.chosen, *b.changed, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		r.OnClick(func() {
			if folder {
				toggle(!open)
			} else if path != *b.chosen {
				*b.chosen = path
				*b.changed = true
				sound.Play(b.cue)
				kit.Log(b.component, "chose", "depth", depth)
			}
		})
		if folder && b.open[path] {
			b.rows(n.Children, path, depth+1)
		}
	}
}

// tree lays nodes out as indented rows.
func tree(component, label string, list []Node, chosen *string, open map[string]bool, glyph func(Node, bool) string, cue sound.Cue) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || chosen == nil || open == nil {
		panic(fmt.Sprintf("navigation: %s needs a label, nodes, a choice and an open set", component))
	}
	nodes(component, list)
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(64)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	changed := false
	root.Children(func() {
		branch{component, &changed, open, chosen, glyph, cue}.rows(list, "", 0)
	})
	if changed {
		root.SetChanged()
	}
	return root
}
