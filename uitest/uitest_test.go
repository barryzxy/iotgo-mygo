package uitest

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// recorder 收下助手报下的错而不是当场让测试红——助手自己也得被测，否则它静默失效
// （比如把 t.Errorf 写成 t.Logf）就没人知道了。
type recorder struct {
	testing.TB
	errs     []string
	cleanups []func()
}

func (r *recorder) Helper()           {}
func (r *recorder) Cleanup(fn func()) { r.cleanups = append(r.cleanups, fn) }
func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}
func (r *recorder) Fatalf(format string, args ...any) {
	r.Errorf(format, args...)
	runtime.Goexit()
}

// record 把 fn 当成一场测试来跑，跑完再依次执行它登记的 Cleanup。
func record(t *testing.T, fn func(tb testing.TB)) []string {
	r, done := &recorder{TB: t}, make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			for _, c := range r.cleanups {
				c()
			}
		}()
		fn(r)
	}()
	<-done
	return r.errs
}

// reports 要 fn 报出 want 那一条；want 为空则要它什么都不报。
func reports(t *testing.T, want string, fn func(tb testing.TB)) {
	t.Helper()
	errs := record(t, fn)
	if want == "" && len(errs) == 0 || want != "" && len(errs) == 1 && strings.Contains(errs[0], want) {
		return
	}
	t.Errorf("reported %q, want %q", errs, want)
}

// 收尾那四项报告必须真报得出来：全绿的助手等于没有助手。
func TestOpenChecksTheReports(t *testing.T) {
	type model struct{ names []string }
	n, st := ui.NewSignal(0), ui.NewStore(model{names: []string{"a"}})
	open := func(view func()) func(testing.TB) {
		return func(tb testing.TB) { Open(tb, view, 100, 100) }
	}
	reports(t, "", open(func() { ui.Textf("%d", n) }))
	reports(t, "Untracked", open(func() { n.Get() }))
	reports(t, "Untracked", open(func() { ui.Current().Theme() }))
	reports(t, "OwnedWrites", open(func() { n.Set(n.Peek() + 1) }))
	reports(t, "StaticEffects", open(func() { ui.Effect(func() {}) }))
	reports(t, "StoreWrites", func(tb testing.TB) {
		first := st.Field(func(m *model) *string { return &m.names[0] })
		tt := Open(tb, func() { ui.Text(first.Get) }, 100, 100)
		st.Peek().names[0] = "b"
		st.Update(func(*model) {})
		tt.Frame()
	})
}

// Padded 留的那个数要真落到坐标上，否则「点不着」会被当成组件的毛病。
func TestPaddedInsetsTheView(t *testing.T) {
	tt := Open(t, Padded(func() { ui.Text("One"); ui.Text("Two") }), 200, 100)
	one, two := Find(t, tt, "One"), Find(t, tt, "Two")
	if one.X != 10 || one.Y != 10 || two.Y != one.Y+one.H+8 {
		t.Errorf("One at %v, Two at %v, want 10 in and 8 apart", one, two)
	}
}

func TestFindNeedsTheElement(t *testing.T) {
	view := func() { ui.Text("One") }
	reports(t, "", func(tb testing.TB) { Find(tb, Open(tb, view, 100, 100), "One") })
	reports(t, `"Two" not shown in ["One"]`, func(tb testing.TB) { Find(tb, Open(tb, view, 100, 100), "Two") })
}

func TestClick(t *testing.T) {
	clicks := 0
	view := func() { ui.Button("Go").OnClick(func() { clicks++ }) }
	reports(t, "", func(tb testing.TB) { Click(tb, Open(tb, view, 200, 100), "Go") })
	if clicks != 1 {
		t.Errorf("clicks %d, want 1", clicks)
	}
	reports(t, `click "Stop"`, func(tb testing.TB) { Click(tb, Open(tb, view, 200, 100), "Stop") })
}

// Settles 要既抓得住「压根没动」，也抓得住「动起来就停不下来」；Rests 只抓后者。
func TestSettlesAndRests(t *testing.T) {
	still := func() { ui.Text("Still") }
	turn := func(repeat int) func() {
		return func() {
			o := ui.KeyframeOptions{Repeat: repeat}
			ui.Box().Style(style.Size(20, 20), style.Background(style.Palette.Accent), ui.LivePose(ui.AnimatedPose{
				Rotate: ui.Keyframes([]ui.Keyframe{{}, {At: 100 * time.Millisecond, Value: 90}}, o)}))
		}
	}
	settles := func(view func()) func(testing.TB) {
		return func(tb testing.TB) { Settles(tb, Open(tb, view, 100, 100), "view") }
	}
	rests := func(view func()) func(testing.TB) {
		return func(tb testing.TB) { Rests(tb, Open(tb, view, 100, 100), "view") }
	}
	reports(t, "", settles(turn(0)))
	reports(t, "view: no animation", settles(still))
	reports(t, "view: animation never settled", settles(turn(ui.RepeatForever)))
	reports(t, "", rests(still))
	reports(t, "view: animation never settled", rests(turn(ui.RepeatForever)))
}

// Panics 比的是整串消息：换个标点、少个字都得报，否则文案漂移没人知道。
func TestPanics(t *testing.T) {
	bad := func() { panic("uitest: Chip needs a text") }
	reports(t, "", func(tb testing.TB) { Panics(tb, "uitest: Chip needs a text", bad) })
	reports(t, "panic <nil>", func(tb testing.TB) { Panics(tb, "<nil>", func() {}) })
	for _, part := range []string{"needs a text", "uitest: Chip needs a text.", ""} {
		reports(t, fmt.Sprintf("want %q", part), func(tb testing.TB) { Panics(tb, part, bad) })
	}
}

// Cues 从填满的环形历史里对齐出新增的那几声：每一格都得对上，错一格就报。
func TestCues(t *testing.T) {
	check := func(played, want []sound.Cue) func(testing.TB) {
		return func(tb testing.TB) {
			before := Baseline()
			for _, c := range played {
				sound.Play(c)
			}
			Cues(tb, before, want...)
		}
	}
	for _, c := range sound.Cues() {
		reports(t, "", check([]sound.Cue{c, c}, []sound.Cue{c, c}))
		reports(t, "want []", check([]sound.Cue{c}, nil))
	}
	reports(t, "", check(nil, nil))
	reports(t, "cues []", check(nil, []sound.Cue{sound.Tap}))
	reports(t, "cues [tap]", check([]sound.Cue{sound.Tap}, []sound.Cue{sound.Toggle}))
	reports(t, "cues [tap tap]", check([]sound.Cue{sound.Tap, sound.Tap}, []sound.Cue{sound.Tap}))
	reports(t, "no Baseline", func(tb testing.TB) { Cues(tb, Baseline()[1:]) })
}
