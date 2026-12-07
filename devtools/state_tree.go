package devtools

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StateNode is one key of app state.
type StateNode struct {
	Key, Value string
	Children   []StateNode
}

// StateTreeOptions word the panel; Count takes a child count.
type StateTreeOptions struct{ Title, Count string }

// StateTree shows app state; changed values flash; cue Toggle.
func StateTree(root StateNode, o StateTreeOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "State")
	def(&o.Count, "{%d}")
	t := c.Theme()
	box := card().Role(ui.RoleTree)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(box, "open", func() map[string]bool { return map[string]bool{strconv.Quote(root.Key): true} })
	seen := ui.Local(box, "seen", func() map[string]string { return map[string]string{} })
	flash := ui.Local(box, "flash", func() map[string]time.Time { return map[string]time.Time{} })
	now := c.Now()
	box.Children(func() {
		kit.CardHead("braces", o.Title, nil)
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2)))
		list.Children(func() {
			var walk func(n StateNode, path string, depth int)
			walk = func(n StateNode, path string, depth int) {
				if n.Key == "" {
					panic(fmt.Sprintf("devtools: StateTree node under %q needs a key", path))
				}
				keys := make([]string, len(n.Children))
				for i, k := range n.Children {
					keys[i] = k.Key
				}
				if len(keys) > 0 {
					unique("StateTree", keys)
				}
				branch := len(n.Children) > 0
				if !branch {
					if last, ok := (*seen)[path]; ok && last != n.Value {
						(*flash)[path] = now
					}
					(*seen)[path] = n.Value
				}
				lit := now.Sub((*flash)[path]) < 150*time.Millisecond
				if lit {
					// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
					c.After(150*time.Millisecond - now.Sub((*flash)[path]))
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(path)
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(n.Key).Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(1), t.Space(2)+t.Space(4)*float32(depth)), s.Radius(t.Radius)).Expanded(branch && (*open)[path]))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				glow := row.AnimateTo("flash", unit(lit), ui.Smooth)
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Mix is not in 1.0: see docs/ui/migration.md
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy).Mix(s.Palette.Warning.Alpha(0.3), glow))
				row.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .Opacity(unit(branch)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						chev := glyph("chevron-right", 14).Style(s.TextColor(s.Palette.TextMuted), s.Opacity(unit(branch)))
						// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						chev.Rotate(90 * chev.AnimateTo("turn", unit(branch && (*open)[path]), ui.Snappy))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(36)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(n.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
						if branch {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(fmt.Sprintf(o.Count, len(n.Children))).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.NoShrink(true))
							return
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						v := ui.Text(n.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						v.TextColor(valueInk(t, n.Value))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if branch && row.Clicked() {
					(*open)[path] = !(*open)[path]
					box.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("StateTree", "toggled", "depth", depth, "open", (*open)[path])
				}
				if branch && (*open)[path] {
					for _, k := range n.Children {
						walk(k, path+"/"+strconv.Quote(k.Key), depth+1)
					}
				}
			}
			walk(root, strconv.Quote(root.Key), 0)
		})
	})
	return box
}

// valueInk colors a value by its look.
func valueInk(t *ui.Theme, v string) s.Color {
	switch {
	case strings.HasPrefix(v, `"`):
		return t.Success
	case v == "true" || v == "false":
		return t.Warning
	case v == "null" || v == "":
		return t.TextMuted
	}
	if _, err := strconv.ParseFloat(v, 64); err == nil {
		return t.Accent
	}
	return t.Text
}
