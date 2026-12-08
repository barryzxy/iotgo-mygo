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
	open := ui.NewSignal(map[string]bool{strconv.Quote(root.Key): true})
	seen := ui.NewSignal(map[string]string{})
	flash := ui.NewSignal(map[string]time.Time{})
	now := c.Now()
	box.Children(func() {
		kit.CardHead("braces", o.Title, nil)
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
					c.After(150*time.Millisecond - now.Sub((*flash)[path]))
				}
				row := kit.Press(ui.ButtonBase().Label(n.Key).Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(1), t.Space(2)+t.Space(4)*float32(depth)), s.Radius(t.Radius)).Expanded(branch && (*open)[path])).Key(path)
				glow := ui.AnimateTo(func() float32 { return unit(lit) }, ui.Smooth).Get()
				rowHot := wireHover(row)
				row.Style(s.Background(ui.AnimateColorTo(func() style.Color {
					bg := t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					return bg.Mix(s.Palette.Warning.Alpha(0.3), glow)
				}, ui.Snappy).Get()))
				row.Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						chev := glyph("chevron-right", 14).Style(s.TextColor(s.Palette.TextMuted), s.Opacity(unit(branch)))
						chev.Rotate(90 * ui.AnimateTo(func() float32 { return unit(branch && (*open)[path]) }, ui.Snappy).Get())
						ui.Text(n.Key).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(36)), s.SingleLine(true))
						if branch {
							kit.Muted(fmt.Sprintf(o.Count, len(n.Children))).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.NoShrink(true))
							return
						}
						v := ui.Text(n.Value).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						v.Style(s.TextColor(valueInk(t, n.Value)))
					})
				})
				row.OnClick(func() {
					if branch {
						(*open)[path] = !(*open)[path]
						box.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("StateTree", "toggled", "depth", depth, "open", (*open)[path])
					}
				})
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
