package ansi

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

// same reports whether two colors match channel-wise.
func same(a, b s.Color) bool {
	return a.R == b.R && a.G == b.G && a.B == b.B && a.A == b.A
}

// Parse keeps plain text as one unstyled run.
func TestParsePlain(t *testing.T) {
	runs := Parse("hello", Default())
	if len(runs) != 1 || runs[0].Text != "hello" || runs[0].Style.FG.A != 0 {
		t.Fatalf("plain = %+v", runs)
	}
}

// Parse colors a run by SGR 31 and resets after.
func TestParseColor(t *testing.T) {
	runs := Parse("\x1b[31mred\x1b[0m plain", Default())
	if len(runs) != 2 {
		t.Fatalf("want 2 runs, got %d", len(runs))
	}
	if !same(runs[0].Style.FG, s.RGB(205, 0, 0)) || runs[0].Text != "red" {
		t.Errorf("red run = %+v", runs[0])
	}
	if runs[1].Style.FG.A != 0 || runs[1].Text != " plain" {
		t.Errorf("reset run = %+v", runs[1])
	}
}

// Parse reads 256-color and truecolor foregrounds.
func TestParseExtended(t *testing.T) {
	c256 := Parse("\x1b[38;5;196mX", Default())[0].Style.FG
	rgb := Parse("\x1b[38;2;12;34;56mX", Default())[0].Style.FG
	if !same(c256, s.RGB(255, 0, 0)) || !same(rgb, s.RGB(12, 34, 56)) {
		t.Errorf("256 %v true %v", c256, rgb)
	}
}

// Parse maps bright codes and sets bold and underline.
func TestParseBrightAndAttrs(t *testing.T) {
	run := Parse("\x1b[1;4;91mX", Default())[0]
	if !run.Style.Bold || !run.Style.Under || !same(run.Style.FG, s.RGB(255, 0, 0)) {
		t.Errorf("bright bold = %+v", run.Style)
	}
}

// Parse drops cursor and OSC sequences, keeping text.
func TestParseSkipsControls(t *testing.T) {
	clr := Parse("\x1b[2Kclean", Default())
	oscr := Parse("\x1b]0;title\x07rest", Default())
	if len(clr) != 1 || clr[0].Text != "clean" || len(oscr) != 1 || oscr[0].Text != "rest" {
		t.Errorf("skip = %+v then %+v", clr, oscr)
	}
}
