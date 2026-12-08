package code

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MinimapOptions tune a Minimap.
type MinimapOptions struct {
	// Height of the strip; zero gives the default.
	Height float32
}

// mapCols is how many columns the strip's width shows.
const mapCols = 80

// mapRun is one colored token of a minimap line.
type mapRun struct {
	line, col, n int
	ink          style.Color
}

// Minimap draws a file's tokens small under a viewport box.
func Minimap(label, lang, code string, visible int, at *int, o MinimapOptions) ui.Element {
	c := ui.Current()
	lines := linesOf(code)
	n := len(lines)
	if label == "" || code == "" || visible < 1 || visible > n || at == nil || *at < 0 || *at > n-visible {
		panic(fmt.Sprintf("code: Minimap %q needs code, a window and a start, got %d of %d", label, deref(at), n))
	}
	t := ui.Untrack(c.Theme)
	size("Minimap", &o.Height, t.Space(60))
	// 视口起点归宿主：live 把宿主的写入搬进来，拖动与快捷键写回时同时写信号。
	atSig := live(func() int { return *at })
	root := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(24)), style.Height(o.Height), style.Radius(t.Radius), style.Overflow(style.Clip), style.Background(style.Palette.
		Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleSlider).Range(0, float64(n-visible), func() float64 { return float64(atSig.Peek()) }))
	// 盒子高度要等布局：Settle 在绘制里量到再写信号，指针换算才有依据。
	height := ui.NewSignal(root.LayoutBounds().H)
	kit.Settle(root, []float32{height.Peek()}, func() []float32 {
		height.Set(root.LayoutBounds().H)
		return []float32{height.Peek()}
	})
	runs := mapRuns(lang, lines)
	// 视口框的滑动是组件级动画值，画布读 Peek，值一动就请帧重画。
	frac := ui.AnimateTo(func() float32 { return float32(atSig.Get()) / float32(n) }, ui.Snappy)
	ui.Effect(func() {
		frac.Get()
		root.Repaint()
	})
	span := float32(visible) / float32(n)
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		pad := t.Space(1.5)
		lh := r.H / float32(n)
		cw := (r.W - 2*pad) / mapCols
		for _, run := range runs {
			w := min(float32(run.n), float32(mapCols-run.col)) * cw
			if w > 0 {
				p.Fill(ui.Rect{X: r.X + pad + float32(run.col)*cw, Y: r.Y + float32(run.line)*lh + lh*0.15, W: w, H: max(lh*0.7, 1)}, run.ink.Alpha(0.7), 0)
			}
		}
		box := ui.Rect{X: r.X, Y: r.Y + r.H*frac.Peek(), W: r.W, H: max(r.H*span, t.Space(2))}
		p.Fill(box, style.Palette.Accent.Alpha(0.14), 0)
		p.Border(box, style.Palette.Accent.Alpha(0.5), 1, 0)
	}))
	move := func(to int, event string) {
		if to = clampAt(to, n, visible); to == atSig.Peek() {
			return
		}
		*at = to
		atSig.Set(to)
		sound.Play(sound.Tick)
		kit.Log("Minimap", event, "at", to)
	}
	// 按下先跳到指针处，之后按按下点算位移：每步都从按下时的起点重算，
	// 不会像逐帧累加那样把抖动攒成漂移。
	var dragFrom float32
	var dragAt int
	root.OnPointer(func(ev ui.PointerEvent) {
		h := height.Peek()
		if h <= 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			dragFrom = ev.Y
			move(int(ev.Y/h*float32(n))-visible/2, "press")
			// 拖动基准取跳转之后的位置：先取旧值的话，每步都从跳转前重算，
			// 一拖就把视口拉回起点附近。
			dragAt = atSig.Peek()
		case ui.PointerMove:
			// 只朝被按下的那件发 move，所以这里一定在拖。
			steps := int((ev.Y - dragFrom) / h * float32(n))
			move(dragAt+steps, "drag")
		case ui.PointerRelease, ui.PointerCancel:
			dragFrom, dragAt = 0, 0
		}
	})
	root.OnShortcut(0, ui.KeyDown, func() { move(atSig.Peek()+1, "down") })
	root.OnShortcut(0, ui.KeyRight, func() { move(atSig.Peek()+1, "down") })
	root.OnShortcut(0, ui.KeyUp, func() { move(atSig.Peek()-1, "up") })
	root.OnShortcut(0, ui.KeyLeft, func() { move(atSig.Peek()-1, "up") })
	root.OnShortcut(0, ui.KeyPageDown, func() { move(atSig.Peek()+visible, "pagedown") })
	root.OnShortcut(0, ui.KeyPageUp, func() { move(atSig.Peek()-visible, "pageup") })
	root.OnShortcut(0, ui.KeyHome, func() { move(0, "home") })
	root.OnShortcut(0, ui.KeyEnd, func() { move(n-visible, "end") })
	return root
}

// mapRuns cuts highlighted lines into colored non-blank runs.
func mapRuns(lang string, lines []string) []mapRun {
	h := newHighlighter(lang)
	state := uint64(0)
	var out []mapRun
	for i, line := range lines {
		var spans []inkSpan
		spans, state = h.inkLine(state, line)
		col := 0
		for _, s := range spans {
			for _, word := range strings.SplitAfter(s.Text, " ") {
				text := strings.TrimRight(word, " ")
				if k := utf8.RuneCountInString(text); k > 0 && col < mapCols {
					out = append(out, mapRun{line: i, col: col, n: k, ink: s.Ink})
				}
				col += utf8.RuneCountInString(word)
			}
		}
	}
	return out
}

// clampAt keeps a viewport start inside the file.
func clampAt(at, lines, visible int) int {
	return max(0, min(lines-visible, at))
}
