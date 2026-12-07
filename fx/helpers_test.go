package fx

import (
	"hash/fnv"
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func find(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q not shown in %q", s, tt.Texts())
	}
	return r
}

func panics(t *testing.T, what string, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", what)
		}
	}()
	fn()
}

func render(view func()) { ui.Render(view, 200, 200, 1) }

// shot hashes the last frame.
func shot(tt *ui.Tester) uint64 {
	h := fnv.New64a()
	h.Write(tt.Image().Pix)
	return h.Sum64()
}

// moves checks the frame changes soon and keeps changing.
func moves(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	a, changed := shot(tt), false
	for range 8 {
		tt.Advance(500 * time.Millisecond)
		changed = changed || shot(tt) != a
	}
	tt.Advance(3 * time.Second)
	if !tt.FrameRequested() {
		t.Errorf("%s: animation not requesting frames", what)
	}
	if !changed {
		tt.Advance(8 * time.Second)
		changed = shot(tt) != a
	}
	if !changed {
		t.Errorf("%s: frame hash did not change", what)
	}
}

// holds checks reduced motion stops the frames and the picture.
func holds(t *testing.T, tt *ui.Tester, what string) {
	t.Helper()
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	a := shot(tt)
	tt.Advance(time.Second)
	if tt.FrameRequested() || shot(tt) != a {
		t.Errorf("%s: moves under reduced motion", what)
	}
}

// count is how many pixels in r are exactly k.
func count(tt *ui.Tester, r ui.Rect, k style.Color) int {
	img, n := tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R == k.R && p.G == k.G && p.B == k.B {
				n++
			}
		}
	}
	return n
}

// ink counts pixels in r off the background.
func ink(tt *ui.Tester, r ui.Rect) int {
	bg, img, n := ui.LightTheme().Background, tt.Image(), 0
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if p := img.RGBAAt(x, y); p.R != bg.R || p.G != bg.G || p.B != bg.B {
				n++
			}
		}
	}
	return n
}

// baseline fills Recent with Error, which fx never plays.
func baseline() []sound.Cue {
	sound.ResetRecent()
	for range 31 {
		sound.Play(sound.Error)
	}
	return sound.Recent()
}

func appended(before []sound.Cue, want ...sound.Cue) bool {
	if len(before) != 31 {
		return false
	}
	filler := before[0]
	for _, cue := range before {
		if cue != filler {
			return false
		}
	}
	for _, cue := range want {
		if cue == filler {
			return false
		}
	}
	after := sound.Recent()
	if slices.Equal(before, after) {
		return len(want) == 0
	}
	start := 0
	for start < len(after) && after[start] == filler {
		start++
	}
	added := after[start:]
	if len(want) == 0 {
		return len(added) == 0
	}
	matched := 0
	for _, cue := range added {
		if matched < len(want) && cue == want[matched] {
			matched++
		}
	}
	return matched == len(want)
}

func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	if !appended(before, want...) {
		t.Errorf("cues %v after %v, want %v", sound.Recent(), before, want)
	}
}
