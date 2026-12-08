package code

import (
	"github.com/barryzxy/iotgo-mygo/ansi"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnsiTextOptions tune an AnsiText.
type AnsiTextOptions struct {
	// Height caps the view; zero shows all lines.
	Height float32
	// Font family; monospace by default.
	Font string
	// Size is the line font size.
	Size float32
	// Palette recolors the 256 indexes.
	Palette *ansi.Palette
	// Background and Foreground are the canvas and ink.
	Background, Foreground style.Color
}

// AnsiText draws captured ANSI text with its colors.
func AnsiText(label string, text string, o AnsiTextOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("code: AnsiText needs a label")
	}
	t := c.Theme()
	def(&o.Font, "monospace")
	if o.Size == 0 {
		o.Size = t.Rem(0.8)
	}
	pal := ansi.Default()
	if o.Palette != nil {
		pal = *o.Palette
	}
	ink, canvas := o.Foreground, o.Background
	if ink.A == 0 {
		ink = style.Palette.Text
	}
	if canvas.A == 0 {
		canvas = style.Palette.Surface
	}
	root := ui.Column().Style(style.Width(style.Fill), style.Overflow(style.Clip), style.Radius(t.Radius), style.Background(canvas), style.Padding(t.Space(2), t.Space(3))).
		Role(ui.RoleGroup).Label(label)
	if o.Height > 0 {
		root.Style(style.Height(o.Height))
	}
	root.Children(func() {
		for i, line := range linesOf(text) {
			ui.Spans(spansFor(ansi.Parse(line, pal), ink, canvas)).Style(style.Font(o.Font), style.FontSize(o.Size), style.LineHeight(1.6), style.Grow(1), style.MinWidth(0), style.Wrap(true)).Key(i)
		}
	})
	return root
}

// spansFor maps parsed runs to styled spans of one line.
func spansFor(runs []ansi.Run, ink, canvas style.Color) []ui.Span {
	spans := make([]ui.Span, 0, len(runs))
	for _, r := range runs {
		fg := r.Style.FG
		if fg.A == 0 {
			fg = ink
		}
		if r.Style.Faint {
			fg = fg.Alpha(0.55)
		}
		bg := r.Style.BG
		if style.Resolve(r.Style).Reverse() {
			fill := bg
			if fill.A == 0 {
				fill = canvas
			}
			bg = fg
			fg = fill
		}
		s := ui.Span{Text: r.Text, Style: style.Of(style.TextColor(fg), style.Background(bg), style.Italic(style.Resolve(r.Style).Italic()),
			style.Underline(r.Style.Under), style.Strikethrough(r.Style.Strike))}
		if r.Style.Bold {
			s.Weight = 700
		}
		spans = append(spans, s)
	}
	if len(spans) == 0 {
		return []ui.Span{{Text: ""}}
	}
	return spans
}
