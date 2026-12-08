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

// branch is one tree build: shared state for every row. Each folder keeps a
// signal for whether it is open (seeded from the host map on first pass) and
// the
// whole tree shares one chosen signal, so opening a folder or picking a leaf
// re-draws just what reads them instead of rebuilding the view.
type branch struct {
	component  string
	open       map[string]*ui.Signal[bool]
	host       map[string]bool
	chosen     *ui.Signal[string]
	hostChosen *string
	glyph      func(n Node, open bool) string
	cue        sound.Cue
}

// rows builds list as indented rows under parent.
func (b branch) rows(list []Node, parent string, depth int) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	back, forth := ui.KeyLeft, ui.KeyRight
	turn := float32(90)
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		back, forth, turn = forth, back, -turn
	}
	for _, n := range list {
		path := n.Label
		if parent != "" {
			path = parent + "/" + n.Label
		}
		folder := n.Children != nil
		sig, ok := b.open[path]
		if !ok {
			sig = ui.NewSignal(folder && b.host[path])
			b.open[path] = sig
		}
		r := kit.Press(ui.ButtonBase().Label(n.Label).Key(path).Style(s.Width(s.Fill), s.Radius(t.Radius))).Style(kit.Enter)
		if folder {
			r.Expanded(sig)
		} else {
			r.Checked(func() bool { return path == b.chosen.Get() })
		}
		hot := wireHover(r)
		bg := func() s.Color {
			switch {
			case path == b.chosen.Get():
				return s.Palette.Accent.Alpha(0.12)
			case hot.Get():
				return s.Palette.SurfaceHover
			default:
				return s.Palette.SurfaceHover.Alpha(0)
			}
		}
		toggle := func(to bool) {
			if folder && sig.Peek() != to {
				sig.Set(to)
				b.host[path] = to
				sound.Play(sound.Toggle)
				kit.Log(b.component, "toggled", "depth", depth, "open", to)
			}
		}
		r.OnShortcut(0, forth, func() { toggle(true) })
		r.OnShortcut(0, back, func() { toggle(false) })
		r.Style(s.Background(bg), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2), t.Space(1.5), t.Space(2)+float32(depth)*t.Space(4))).
				Children(func() {
					arrow := ui.Box().Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.NoShrink(true))
					if folder {
						k := ui.AnimateTo(func() float32 { return unit(sig.Get()) }, ui.Snappy)
						arrow.Style(s.Rotate(func() float32 { return turn * k.Get() })).Children(func() {
							ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.TextMuted))
						})
					}
					if b.glyph != nil {
						ui.Dynamic(func() {
							ui.Icon(icon.Must(b.glyph(n, sig.Get()))).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{}).Key("glyph")
						})
					}
					ui.Text(n.Label).Style(s.SingleLine(true))
				})
		})
		r.OnClick(func() {
			if folder {
				toggle(!sig.Peek())
			} else if path != b.chosen.Peek() {
				b.chosen.Set(path)
				*b.hostChosen = path
				sound.Play(b.cue)
				kit.Log(b.component, "chose", "depth", depth)
			}
		})
		if folder {
			ui.Show(func() bool { return sig.Get() }, func() {
				b.rows(n.Children, path, depth+1)
			})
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
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(t.Space(64)), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	sigs := make(map[string]*ui.Signal[bool])
	chosenSig := ui.NewSignal(*chosen)
	ui.Watch(chosenSig.Get, func(v, _ string) { *chosen = v })
	root.Children(func() {
		branch{component: component, open: sigs, host: open, chosen: chosenSig, hostChosen: chosen, glyph: glyph, cue: cue}.rows(list, "", 0)
	})
	return root
}
