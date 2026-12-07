package code

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/ansi"
	"github.com/egoist/mygo/style"
)

// colEq compares colors by channel, ignoring wide fields.
func colEq(a, b style.Color) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B && a.A == b.A
}

// spansFor maps a plain run to the default ink.
func TestSpansForPlain(t *testing.T) {
	ink, canvas := style.RGB(1, 2, 3), style.RGB(4, 5, 6)
	spans := spansFor([]ansi.Run{{Text: "x"}}, ink, canvas)
	if len(spans) != 1 || !colEq(spans[0].Color, ink) || spans[0].Background.A != 0 {
		t.Fatalf("plain span = %+v", spans)
	}
}

// spansFor turns on bold weight and keeps an explicit color.
func TestSpansForBoldColor(t *testing.T) {
	r := ansi.Run{Text: "x", Style: ansi.Style{Bold: true, FG: style.RGB(9, 8, 7)}}
	s := spansFor([]ansi.Run{r}, style.RGB(1, 2, 3), style.RGB(4, 5, 6))[0]
	if s.Weight != 700 || !colEq(s.Color, style.RGB(9, 8, 7)) {
		t.Errorf("bold weight %d color %+v", s.Weight, s.Color)
	}
}

// spansFor swaps ink and canvas when a run is reversed.
func TestSpansForReverse(t *testing.T) {
	ink, canvas := style.RGB(1, 2, 3), style.RGB(4, 5, 6)
	r := ansi.Run{Text: "x", Style: ansi.Style{Reverse: true}}
	s := spansFor([]ansi.Run{r}, ink, canvas)[0]
	if !colEq(s.Color, canvas) || !colEq(s.Background, ink) {
		t.Errorf("reverse color %+v bg %+v", s.Color, s.Background)
	}
}

// spansFor fades a faint run below full alpha.
func TestSpansForFaint(t *testing.T) {
	r := ansi.Run{Text: "x", Style: ansi.Style{Faint: true, FG: style.RGB(9, 8, 7)}}
	s := spansFor([]ansi.Run{r}, style.RGB(1, 2, 3), style.RGB(4, 5, 6))[0]
	if s.Color.A >= 255 {
		t.Errorf("faint alpha %d, want below full", s.Color.A)
	}
}
