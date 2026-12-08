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

// ansiInk maps a plain run to the default ink and no fill.
func TestAnsiInkPlain(t *testing.T) {
	ink, canvas := style.RGB(1, 2, 3), style.RGB(4, 5, 6)
	fg, bg, bold := ansiInk(ansi.Run{Text: "x"}, ink, canvas)
	if !colEq(fg, ink) || bg.A != 0 || bold {
		t.Fatalf("plain ink %+v bg %+v bold %v", fg, bg, bold)
	}
}

// ansiInk turns on bold and keeps an explicit color.
func TestAnsiInkBoldColor(t *testing.T) {
	r := ansi.Run{Text: "x", Style: ansi.Style{Bold: true, FG: style.RGB(9, 8, 7)}}
	fg, _, bold := ansiInk(r, style.RGB(1, 2, 3), style.RGB(4, 5, 6))
	if !bold || !colEq(fg, style.RGB(9, 8, 7)) {
		t.Errorf("bold %v color %+v", bold, fg)
	}
}

// ansiInk swaps ink and canvas when a run is reversed.
func TestAnsiInkReverse(t *testing.T) {
	ink, canvas := style.RGB(1, 2, 3), style.RGB(4, 5, 6)
	r := ansi.Run{Text: "x", Style: ansi.Style{Reverse: true}}
	fg, bg, _ := ansiInk(r, ink, canvas)
	if !colEq(fg, canvas) || !colEq(bg, ink) {
		t.Errorf("reverse ink %+v fill %+v", fg, bg)
	}
}

// ansiInk fades a faint run below full alpha.
func TestAnsiInkFaint(t *testing.T) {
	r := ansi.Run{Text: "x", Style: ansi.Style{Faint: true, FG: style.RGB(9, 8, 7)}}
	fg, _, _ := ansiInk(r, style.RGB(1, 2, 3), style.RGB(4, 5, 6))
	if fg.A >= 255 {
		t.Errorf("faint alpha %d, want below full", fg.A)
	}
}
