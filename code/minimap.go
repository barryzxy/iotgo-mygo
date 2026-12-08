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
	t := c.Theme()
	size("Minimap", &o.Height, t.Space(60))
	// TODO(mygo 1.0): .Width(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(24)), style.Height(o.Height), style.Radius(t.Radius), style.Overflow(style.Clip), style.Background(style.Palette.
		Surface), style.BorderWidth(1), style.BorderColor(style.Palette.
		Border)).Role(ui.RoleSlider).Range(0, float64(n-visible), float64(*at)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	height := ui.NewSignal[float32](o.Height)
	pressY := ui.NewSignal[float32](-1)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	dragOffset := ui.NewSignal(0)
	kit.Settle(root, []float32{height.Peek()}, func() []float32 { return []float32{root.LayoutBounds().H} })
	if got := root.LayoutBounds().H; got > 0 {
		height.Set(got)
	}
	runs := mapRuns(lang, lines)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	frac := root.AnimateTo("at", float32(*at)/float32(n), ui.Snappy)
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
		box := ui.Rect{X: r.X, Y: r.Y + r.H*frac, W: r.W, H: max(r.H*span, t.Space(2))}
		p.Fill(box, style.Palette.Accent.Alpha(0.14), 0)
		p.Border(box, style.Palette.Accent.Alpha(0.5), 1, 0)
	}))
	// TODO(mygo 1.0): HandleInput is gone: use OnPointer, OnPointerMove, OnKey, OnScroll and OnTouch
	root.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			pressY.Set(ev.Y)
		}
		return false
	})
	if pressY.Peek() >= 0 {
		if moved := clampAt(int(pressY.Peek()/height.Peek()*float32(n))-visible/2, n, visible); moved != *at {
			*at = moved
			root.SetChanged()
		}
		pressY.Set(-1)
	}
	// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
	if _, dy, held := root.Dragged(); held {
		*dragOffset += dy * float32(n) / height.Peek()
		steps := int(*dragOffset)
		*dragOffset -= float32(steps)
		if moved := clampAt(*at+steps, n, visible); moved != *at {
			*at = moved
			root.SetChanged()
		}
	} else {
		*dragOffset = 0
	}
	released(root, "Minimap", float64(*at))
	move := func(to int, event string) {
		if to = clampAt(to, n, visible); to == *at {
			return
		}
		*at = to
		root.SetChanged()
		sound.Play(sound.Tick)
		kit.Log("Minimap", event, "at", *at)
	}
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	switch {
	case root.Shortcut(0, ui.KeyDown), root.Shortcut(0, ui.KeyRight):
		move(*at+1, "down")
	case root.Shortcut(0, ui.KeyUp), root.Shortcut(0, ui.KeyLeft):
		move(*at-1, "up")
	case root.Shortcut(0, ui.KeyPageDown):
		move(*at+visible, "pagedown")
	case root.Shortcut(0, ui.KeyPageUp):
		move(*at-visible, "pageup")
	case root.Shortcut(0, ui.KeyHome):
		move(0, "home")
	case root.Shortcut(0, ui.KeyEnd):
		move(n-visible, "end")
	}
	return root
}

// mapRuns cuts highlighted lines into colored non-blank runs.
func mapRuns(lang string, lines []string) []mapRun {
	h := newHighlighter(lang)
	state := uint64(0)
	var out []mapRun
	for i, line := range lines {
		var spans []ui.Span
		spans, state = h.line(state, line)
		col := 0
		for _, s := range spans {
			for _, word := range strings.SplitAfter(s.Text, " ") {
				text := strings.TrimRight(word, " ")
				if k := utf8.RuneCountInString(text); k > 0 && col < mapCols {
					out = append(out, mapRun{line: i, col: col, n: k, ink: s.Color})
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
