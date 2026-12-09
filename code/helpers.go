// Package code holds code viewing and tooling components.
package code

import (
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

// finite reports whether v is a usable size.
func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }

// size panics on a bad size; zero becomes d.
func size(component string, v *float32, d float32) {
	if *v < 0 || !finite(*v) {
		panic(fmt.Sprintf("code: %s sizes must be finite and not negative", component))
	}
	if *v == 0 {
		*v = d
	}
}

// linesOf splits code into lines, keeping blanks.
func linesOf(code string) []string {
	lines := strings.Split(code, "\n")
	if n := len(lines); n > 1 && lines[n-1] == "" {
		lines = lines[:n-1]
	}
	return lines
}

// round is an icon button; the caller plays its cue.
func round(name, glyph string) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)))
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}

// live mirrors a host value in a signal: the widget reads the signal, and a
// poll on the ui clock brings the host's own writes back in. A 1.0 view
// runs once, so a control told only the number it was built with would keep
// showing that after the app wrote another.
//
// 数据归宿主（应用）所有，件只负责把信号画出来。值参数在视图造好之后就再没有
// 人读，所以「会在外面变的数」（页首行、播放头、开关）一律收指针，靠这条轮询
// 把宿主的写入搬进信号。50 毫秒够肉眼无感，又不必每帧醒。
func live[T comparable](get func() T) *ui.Signal[T] {
	c := ui.Current()
	sig := ui.NewSignal(get())
	var tick func()
	tick = func() {
		if v := get(); v != sig.Peek() {
			sig.Set(v)
		}
		c.After(50*time.Millisecond, tick)
	}
	c.After(0, tick)
	return sig
}

// highlighter tokenizes lines of one language.
type highlighter struct {
	tok   editor.Tokenizer
	theme *editor.Theme
}

func newHighlighter(lang string) *highlighter {
	c := ui.Current()
	h := &highlighter{theme: editor.DefaultTheme(ui.Untrack(c.Theme))}
	if l := editor.LanguageNamed(lang); l != nil {
		h.tok = l.Tokenizer
	}
	return h
}

// inkSpan is one highlighted run before it is turned into a ui.Span.
// Minimap draws runs itself and needs the color, not the style attr.
type inkSpan struct {
	Text string
	Ink  style.Color
}

// inkLine highlights a line and keeps each token's color.
func (h *highlighter) inkLine(state uint64, line string) ([]inkSpan, uint64) {
	if h.tok == nil {
		return []inkSpan{{Text: untab(line), Ink: h.theme.Text}}, 0
	}
	toks, next := h.tok.Tokenize(line, state, nil)
	out := make([]inkSpan, 0, len(toks)+1)
	at := 0
	for _, tk := range toks {
		if tk.End > len(line) || tk.End <= at {
			continue
		}
		ink := h.theme.Tokens[tk.Kind].Color
		if ink.A == 0 {
			ink = h.theme.Text
		}
		out = append(out, inkSpan{Text: untab(line[at:tk.End]), Ink: ink})
		at = tk.End
	}
	if at < len(line) {
		out = append(out, inkSpan{Text: untab(line[at:]), Ink: h.theme.Text})
	}
	return out, next
}

// line returns the spans of a line, tabs as spaces.
func (h *highlighter) line(state uint64, line string) ([]ui.Span, uint64) {
	runs, next := h.inkLine(state, line)
	out := make([]ui.Span, len(runs))
	for i, r := range runs {
		out[i] = ui.Span{Text: r.Text, Style: style.TextColor(r.Ink)}
	}
	return out, next
}

func untab(s string) string { return strings.ReplaceAll(s, "\t", "    ") }

// codeBody builds lines; mark styles rows, tail ends them.
func codeBody(lang, code string, numbers bool, mark func(i int, row ui.Element), tail func(i int)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	h := newHighlighter(lang)
	lines := linesOf(code)
	digits := float32(len(strconv.Itoa(len(lines))))
	state := uint64(0)
	ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(2), 0)).Children(func() {
		for i, line := range lines {
			var spans []ui.Span
			spans, state = h.line(state, line)
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(0, t.Space(3))).Key(i)

			if mark != nil {
				mark(i, row)
			}
			row.Children(func() {
				if numbers {
					kit.Numeric(strconv.Itoa(i+1)).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted.Alpha(0.7)), style.Width(t.Space(2*digits)), style.NoShrink(true), style.TextAlign(style.End), style.LineHeight(1.6))
				}
				ui.Spans(spans).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.LineHeight(1.6), style.Grow(1), style.MinWidth(0), style.Wrap(true))
				if tail != nil {
					tail(i)
				}
			})
		}
	})
}

// pair is a two-way switch; the caller plays cues.
func pair(left, right, leftGlyph, rightGlyph string, onLeft func() bool) (l, r ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	track := ui.Row().Style(style.NoShrink(true), style.Padding(t.Space(0.5)), style.Radius(999), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).FocusGroup(ui.Horizontal)
	// 拇指在组件级建一次动画值：换边时滑过去，重建只会硬跳。
	x := ui.AnimateTo(func() float32 { return unit(!onLeft()) }, ui.Snappy)
	track.Draw(kit.Inside(999, func(p *ui.Painter, b ui.Rect) {
		pad := t.Space(0.5) + 1
		w := (b.W - 2*pad) / 2
		p.Fill(ui.Rect{X: b.X + pad + w*x.Peek(), Y: b.Y + pad, W: w, H: b.H - 2*pad}, style.Palette.Background, 999)
	}))
	// 画布读的是动画值，值一动就要请一帧重画。
	ui.Effect(func() { x.Get(); track.Repaint() })
	track.Children(func() {
		l = pairSide(left, leftGlyph, onLeft)
		r = pairSide(right, rightGlyph, func() bool { return !onLeft() })
	})
	return l, r
}

func pairSide(name, glyph string, on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(name).Style(style.Width(t.Space(22)), style.Padding(t.Space(1), t.Space(2)), style.Radius(999)).Checked(on))
	bHot := kit.
		Hover(b)

	b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Text, unit(on() || bHot.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true))
			ui.Text(name).Style(style.FontSize(t.Rem(0.8)), style.NoShrink(true))
		})
	})
}

// action is a labeled icon button; callers play its cue.
func action(label, glyph string, primary bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)))
	bHot := kit.Hover(b)
	if primary {
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.AccentHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
	} else {
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	}
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx)).Style(style.NoShrink(true))
			ui.Text(label).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.NoShrink(true))
		})
	})
}

// edited reports a field edit of a tool; cue Tick.
func edited(component string) {
	sound.Play(sound.Tick)
	kit.Log(component, "edited")
}

// fieldLabel is the visible caption over an input. It takes a read value so a
// caption that follows the layout (the pane names of a base64 tool) can say the
// other word without a second widget.
func fieldLabel[V ui.StringValue](text V) ui.Element {
	c := ui.Current()
	return kit.Muted(text).Style(style.FontSize(ui.Untrack(c.Theme).Rem(0.75)), style.FontWeight(style.Bold))
}

// captioned shows a caption over a field built before it.
func captioned[V ui.StringValue](caption V, field func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Box().Style(style.Columns(style.Repeat(1, style.Fr(1))), style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
		ui.Column().Style(style.RowStart(2), style.ColumnStart(1), style.MinWidth(0)).Children(field)
		fieldLabel(caption).Style(style.RowStart(1), style.ColumnStart(1))
	})
}

// ident keys an item by its text and repeat count.
func ident(seen map[string]int, s string) string {
	seen[s]++
	return s + "#" + strconv.Itoa(seen[s])
}

// rowExit fades a row out; stagger brings rows in.
var rowExit = style.Of(
	style.Exit(style.Opacity(0)),
	ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 160 * time.Millisecond}, Opacity: true}),
)

// codeHeader is a file bar: glyph, title, language and actions.
func codeHeader(title, lang string, actions func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), style.Background(style.Palette.
		SurfaceHover), style.BorderColor(style.Palette.
		Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Icon(icon.Must(glyphFor(title))).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.NoShrink(true), style.TextColor(style.Palette.TextMuted))
		ui.Text(title).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		if lang != "" && lang != title {
			langChip(lang)
		}
		if actions != nil {
			actions()
		}
	})
}

// langChip is a language name after its colored dot.
func langChip(lang string) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink, _ := langInk(t, lang)
	ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center), style.NoShrink(true)).Children(func() {
		ui.Box().Style(style.Width(t.Space(2)), style.Height(t.Space(2))).Style(style.Radius(999), style.Background(ink))
		kit.Muted(lang).Style(style.FontSize(t.Rem(0.75)), style.NoShrink(true))
	})
}

// langInk is a language's theme color; known reports a match.
func langInk(t *ui.Theme, lang string) (ink style.Color, known bool) {
	switch strings.ToLower(lang) {
	case "go":
		return t.Accent, true
	case "js", "javascript", "ts", "typescript", "json":
		return t.Warning, true
	case "py", "python", "sh", "bash", "shell":
		return t.Success, true
	case "rs", "rust", "html", "css":
		return t.Danger, true
	}
	return t.TextMuted, false
}

// glyphFor picks a Lucide file icon by extension.
func glyphFor(name string) string {
	switch strings.ToLower(path.Ext(name)) {
	case ".go", ".js", ".ts", ".py", ".rs", ".json", ".html", ".css", ".c", ".java":
		return "file-code"
	case ".sh", ".bash", ".zsh":
		return "file-terminal"
	case ".md", ".txt":
		return "file-text"
	case "":
		return "code"
	}
	return "file"
}

// termChrome is a terminal title bar with three lights.
func termChrome(title string, fg style.Color) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(3)), style.BorderColor(fg.Alpha(0.12)), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		for _, ink := range []style.Color{style.Palette.Danger, style.Palette.Warning, style.Palette.Success} {
			ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(ink))
		}
		ui.Text(title).Style(style.FontSize(t.Rem(0.75)), style.TextColor(fg.Alpha(0.6)), style.Grow(1), style.MinWidth(0), style.TextAlign(style.Center), style.SingleLine(true))
		ui.Box().Style(style.Width(t.Space(9.5)), style.NoShrink(true))
	})
}

// valueInk colors a debugger value by its look.
func valueInk(t *ui.Theme, v string) style.Color {
	switch {
	case strings.HasPrefix(v, `"`), strings.HasPrefix(v, "'"):
		return t.Success
	case v == "true", v == "false", v == "nil", v == "null":
		return t.Warning
	case v != "" && (v[0] == '-' || v[0] >= '0' && v[0] <= '9'):
		return t.Accent
	}
	return t.Text
}

// StackFrame is one frame of a trace or stack.
type StackFrame struct {
	Func, File string
	Line       int
	App        bool
}

// frames panics on a frame missing data.
func frames(component string, list []StackFrame) {
	for _, f := range list {
		if f.Func == "" || f.File == "" || f.Line < 0 {
			panic(fmt.Sprintf("code: %s frames need a function, a file and a line", component))
		}
	}
}

var (
	iconChevron     = icon.Must("chevron-right")
	iconSpin        = icon.Must("rotate-cw")
	iconCheckCircle = icon.Must("circle-check")
	iconXCircle     = icon.Must("circle-x")
	iconPackage     = icon.Must("package")
	iconCommit      = icon.Must("git-commit-horizontal")
)

// kindBadge is the icon tile of a symbol kind.
func kindBadge(kind SymbolKind) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	glyphs := [4]string{"square-function", "box", "variable", "pi"}
	inks := [4]style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.TextMuted}
	badge := ui.Box().Style(style.Width(t.Space(5.5)), style.Height(t.Space(5.5))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(inks[kind].Alpha(0.14)), style.TextColor(inks[kind]))
	return badge.Children(func() {
		ui.Icon(icon.Must(glyphs[kind])).Style(style.Width(theme.IconSizeSmallPx), style.Height(theme.IconSizeSmallPx))
	})
}

// copyButton copies text; it plays Pop.
func copyButton(name, text string) ui.Element {
	return button.CopyButton(name, text)
}

func age(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo", max(1, int(d.Hours()/24/30.44)))
	default:
		return fmt.Sprintf("%dy", int(d.Hours()/(24*365)))
	}
}

// took formats a run time as 45s or 1m 12s.
func took(d time.Duration) string {
	switch {
	case d < 10*time.Second:
		return strconv.FormatFloat(d.Seconds(), 'f', 1, 64) + "s"
	case d < time.Minute:
		return strconv.Itoa(int(d.Seconds())) + "s"
	}
	return fmt.Sprintf("%dm %ds", int(d.Minutes()), int(d.Seconds())%60)
}

// compact formats a count like 1.2k.

func compact(n int) string {
	switch {
	case n < 1000:
		return fmt.Sprintf("%d", n)
	case n < 1000000:
		return fmt.Sprintf("%.1fk", float64(n)/1000)
	default:
		return fmt.Sprintf("%.1fM", float64(n)/1000000)
	}
}

// watchEditor reports buffer changes of an editor state; cue Tick.
func watchEditor(st *editor.State, component string) {
	// Version 是编辑器登记的跟踪读（内部 track 了变更信号），Buffer.Version 只是快照；
	// 调用点都在 editor.View 之后，此时 ensure 已按当前主题装好编辑器。
	//
	// 必须是 kit.WhenMoved：这里对 prev 毫无判断，ui.Watch 装配那一趟照样跑一次 apply，
	// 于是宿主每重装配一轮编辑器就响一声「刚改过」。比上一趟才只认真正动了笔。
	kit.WhenMoved(func() uint64 { return st.Version() }, func(_, _ uint64) {
		sound.Play(sound.Tick)
		kit.Log(component, "edited")
	})
}

func inversePair(t *ui.Theme) (style.Color, style.Color) {
	bg, fg := t.Inverse, t.InverseText
	if bg.A == 0 {
		bg = t.Text
	}
	if fg.A == 0 {
		fg = t.Background
	}
	return bg, fg
}

// t40 is the default panel height.

func t40() float32 { c := ui.Current(); return ui.Untrack(c.Theme).Space(40) }
