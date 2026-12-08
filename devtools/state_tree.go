package devtools

import (
	"fmt"
	"maps"
	"strconv"
	"strings"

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

// StateTree shows app state as a tree of folding keys; cue Toggle.
func StateTree(root StateNode, o StateTreeOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "State")
	def(&o.Count, "{%d}")
	t := ui.Untrack(c.Theme)
	box := card().Role(ui.RoleTree)
	// 折叠状态按路径记着：map 不是 comparable，配 maps.Equal 才「相等就不唤醒」。
	open := ui.NewSignalFunc(map[string]bool{strconv.Quote(root.Key): true}, maps.Equal)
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
				// 展开与否是信号：这一支跟着它重建，折起来的子行也一起走。
				ui.Dynamic(func() {
					shown := open.Get()[path]
					row := kit.Press(ui.ButtonBase().Label(n.Key).Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(1), t.Space(2)+t.Space(4)*float32(depth)), s.Radius(t.Radius)).Expanded(branch && shown)).Key(path)
					rowHot := wireHover(row)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					row.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							glyph("chevron-right", 14).Style(s.TextColor(s.Palette.TextMuted), s.Opacity(unit(branch)), s.Rotate(func() float32 { return 90 * unit(branch && open.Get()[path]) }))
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
						if !branch {
							return
						}
						// 按下的是这一帧看到的行：照着它翻，别照着新读到的算。
						next := maps.Clone(open.Peek())
						if next == nil {
							next = map[string]bool{}
						}
						next[path] = !shown
						open.Set(next)
						box.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("StateTree", "toggled", "depth", depth, "open", !shown)
					})
					if branch && shown {
						for _, k := range n.Children {
							walk(k, path+"/"+strconv.Quote(k.Key), depth+1)
						}
					}
				})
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
