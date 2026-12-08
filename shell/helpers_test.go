package shell

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// fakeWindow is the part of a window a Frame drives, with the calls recorded.
// 没有 Title()：1.0 的窗口不广播标题改动，FakeWindow 只需记住 SetTitle 收到的那个。
type fakeWindow struct {
	minimized int
	toggles   int
	closed    int
	title     string
	maximal   bool
}

func (w *fakeWindow) Minimize() { w.minimized++ }
func (w *fakeWindow) ToggleMaximize() {
	w.toggles++
	w.maximal = !w.maximal
}
func (w *fakeWindow) IsMaximized() bool     { return w.maximal }
func (w *fakeWindow) Close()                { w.closed++ }
func (w *fakeWindow) SetTitle(title string) { w.title = title }

func fixture(o SidebarOptions) (*Frame, *fakeWindow) {
	if o.Side == nil {
		o.Side = func() { ui.Text("Navigation") }
	}
	if o.Content == nil {
		o.Content = func() { ui.Text("Document") }
	}
	f := newFrame(o)
	w := &fakeWindow{}
	f.host = w
	return f, w
}

// still runs frames until the chrome stops moving.
func still(tt *ui.Tester) {
	for range 12 {
		tt.Advance(time.Second)
	}
}

func click(t *testing.T, tt *ui.Tester, s string) {
	t.Helper()
	if err := tt.Click(s); err != nil {
		t.Fatal(err)
	}
}

func has(tt *ui.Tester, s string) bool {
	_, ok := tt.Find(s)
	return ok
}

// pt 把一对坐标变成测试器要的 Point。1.0 的 Press/MoveTo/Release 只收 Point，
// 而拖拽的用例要写十几对坐标，包一层比到处 ui.Point{X:, Y:} 好读。
func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func pressXY(tt *ui.Tester, x, y float32)   { tt.Press(pt(x, y), 0) }
func moveXY(tt *ui.Tester, x, y float32)    { tt.MoveTo(pt(x, y)) }
func releaseXY(tt *ui.Tester, x, y float32) { tt.Release(pt(x, y)) }

// quiet checks the three things 1.0 makes a view pay for: reads that never
// update, effects that never run again, and writes made where they belong to
// a handler.
func quiet(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) != 0 {
		t.Errorf("untracked reads: %v", got)
	}
	if got := tt.StaticEffects(); len(got) != 0 {
		t.Errorf("effects that never run again: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Errorf("writes to signals not owned: %v", got)
	}
}

// baseline fills Recent with Swipe, which the shell never plays.
func baseline() []sound.Cue {
	for range 32 {
		sound.Play(sound.Swipe)
	}
	return sound.Recent()
}

// cues checks what the shell played since baseline, oldest first.
func cues(t *testing.T, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	var got []sound.Cue
	if len(before) == 32 && !slices.Equal(before, after) {
		i := 0
		for i < len(after) && after[i] == sound.Swipe {
			i++
		}
		got = after[i:]
	}
	if !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}
