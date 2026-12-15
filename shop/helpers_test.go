package shop

import (
	"bytes"
	"image"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func padded(view func()) func() {
	return func() { ui.Column().Style(s.Padding(10), s.Gap(8)).Children(func() { view() }) }
}

func settles(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if tt.Animating() {
		t.Error("animation did not settle")
	}
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
}

func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Warning)
	}
	return sound.Recent()
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Warning {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

func testProduct() Product {
	return Product{Name: "Desk lamp", Price: 80, OldPrice: 100, Stock: 4,
		Image: ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 2, 2)))}
}

func testReviews() []Review {
	return []Review{{Rating: 5, Author: "Ana", Text: "Great", Helpful: 2}, {Rating: 3, Author: "Kai", Text: "Fine"}}
}

// hush parks the pointer, waits for the picture to stop, and returns it.
func hush(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(2 * time.Second)
	a := bytes.Clone(tt.Image().Pix)
	tt.Advance(300 * time.Millisecond)
	if !bytes.Equal(a, tt.Image().Pix) {
		t.Fatal("picture still moving before the host write")
	}
	return a
}

// moved fails when a host write left the picture exactly as it was.
func moved(t *testing.T, tt *ui.Tester, a []byte) {
	t.Helper()
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(2 * time.Second)
	if bytes.Equal(a, tt.Image().Pix) {
		t.Error("picture did not follow the host write")
	}
}
