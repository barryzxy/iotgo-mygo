package code

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SymbolKind is what a symbol is.
type SymbolKind uint8

// Symbol kinds.
const (
	SymFunc SymbolKind = iota
	SymType
	SymVar
	SymConst
	symbolKindCount
)

// Symbol is one symbol of a file.
type Symbol struct {
	Kind SymbolKind
	Name string
	Line int
}

// OutlineOptions name the kind sections and word lines.
type OutlineOptions struct {
	Funcs, Types, Vars, Consts string
	// Line words a line, "%d" taking the number.
	Line string
}

// Outline lists a file's symbols in sections by kind.
func Outline(label string, symbols []Symbol, selected *int, o OutlineOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(symbols) == 0 || selected == nil || *selected < -1 || *selected >= len(symbols) {
		panic(fmt.Sprintf("code: Outline %q needs a label, symbols and a choice or -1", label))
	}
	var count [symbolKindCount]int
	for _, s := range symbols {
		if s.Kind >= symbolKindCount || s.Name == "" || s.Line < 1 {
			panic(fmt.Sprintf("code: Outline %q needs a kind, a name and a line", label))
		}
		count[s.Kind]++
	}
	def(&o.Funcs, "Functions")
	def(&o.Types, "Types")
	def(&o.Vars, "Variables")
	def(&o.Consts, "Constants")
	def(&o.Line, ":%d")
	names := [symbolKindCount]string{o.Funcs, o.Types, o.Vars, o.Consts}
	t := ui.Untrack(c.Theme)
	// 选中归宿主：镜成信号后每行自己问「是我吗」，点一下就地换高亮，
	// 不必让整棵树重跑；宿主在外面改的值由 live 的轮询带进来。
	sel := live(func() int { return *selected })
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).FocusGroup(ui.Vertical).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		k := 0
		for _, kind := range []SymbolKind{SymType, SymFunc, SymVar, SymConst} {
			if count[kind] == 0 {
				continue
			}
			ui.Column().Style(style.Width(style.Fill)).Children(func() { k = outlineSection(root, kind, names[kind], count[kind], symbols, sel, selected, o.Line, k) }).Key(kind)
		}
	})
}

// outlineSection builds a kind's rows; it returns the stagger.
func outlineSection(root ui.Element, kind SymbolKind, name string, n int, symbols []Symbol, sel *ui.Signal[int], selected *int, line string, k int) int {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(1.5), t.Space(2), t.Space(0.5), t.Space(2))).Children(func() {
		kit.Muted(name).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		kit.Numeric(strconv.Itoa(n)).Style(style.FontSize(t.Rem(0.7)), style.TextColor(style.Palette.TextMuted))
	})
	seen := map[string]int{}
	for i, s := range symbols {
		if s.Kind != kind {
			continue
		}

		// 选中是信号：勾选、底色与加粗都听它，一次装配就能跟着变。
		on := func() bool { return sel.Get() == i }
		b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Width(style.Fill), style.Align(style.Stretch), style.Padding(t.Space(1), t.Space(2)), style.Radius(t.Radius)).Checked(on)).Key(ident(seen, fmt.Sprintf("%q %d", s.Name, s.Line)))
		bHot := kit.Hover(b)

		kit.Stagger(root, b, k)
		k++
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
			return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(style.Palette.Accent.Alpha(0.12), unit(on()))
		}, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
				kindBadge(s.Kind)
				txt := ui.Text(s.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
				// 0 就是「不设」，未选中的行回到默认字重。
				txt.Style(style.FontWeight(func() style.Weight {
					if on() {
						return style.Bold
					}
					return 0
				}))
				kit.Muted(fmt.Sprintf(line, s.Line)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.NoShrink(true))
			})
		})
		b.OnClick(func() {
			if on() {
				return
			}
			*selected = i
			sel.Set(i)
			sound.Play(sound.Select)
			kit.Log("Outline", "selected", "index", i)
		})
	}
	return k
}
