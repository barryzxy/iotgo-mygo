package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 那一串字是从 BOM 与 datasheet 上抄下来的，分隔符有四种写法；而这一件最贵的错是数错颗数，
// 所以「读到几颗」与「哪一项读不出」都得留得住。
func TestParallelOhms(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"4.7k, 10k", []string{"4.7k", "10k"}},
		{"10k 22k 4.7k", []string{"10k", "22k", "4.7k"}},
		{"1k;2k;3k", []string{"1k", "2k", "3k"}},
		{" 10k ,, 22k ", []string{"10k", "22k"}},
		{"10k\n22k", []string{"10k", "22k"}},
		{"", nil},
	} {
		got := parallelSplit(tc.in)
		if len(got) != len(tc.want) {
			t.Errorf("parallelSplit(%q) = %q, want %q", tc.in, got, tc.want)
			continue
		}
		for i := range got {
			if got[i] != tc.want[i] {
				t.Errorf("parallelSplit(%q)[%d] = %q, want %q", tc.in, i, got[i], tc.want[i])
			}
		}
	}
	for _, tc := range []struct {
		in   string
		vals []float64
		bad  string
	}{
		{"4.7k, 10k", []float64{4700, 10000}, ""},
		{"10R 4k7", []float64{10, 4700}, ""},
		// 小数逗号在这里只能当分隔符：一项都不许悄悄丢，颗数那行会把误读摊成人看得见的 2。
		{"4,7", []float64{4, 7}, ""},
		{"10k, kk", []float64{10000}, "kk"},
		{"10k, 0", []float64{10000}, "0"},
		{"10k, 10k, xx", []float64{10000, 10000}, "xx"},
		{"", nil, ""},
	} {
		vals, bad := parallelOhms(tc.in)
		if bad != tc.bad {
			t.Errorf("parallelOhms(%q) bad = %q, want %q", tc.in, bad, tc.bad)
		}
		if len(vals) != len(tc.vals) {
			t.Errorf("parallelOhms(%q) = %v, want %v", tc.in, vals, tc.vals)
			continue
		}
		for i := range vals {
			if vals[i] != tc.vals[i] {
				t.Errorf("parallelOhms(%q)[%d] = %v, want %v", tc.in, i, vals[i], tc.vals[i])
			}
		}
	}
}

// 并联走的是倒数和，一颗数错就换一个数量级；两行并排是故意的——只看合计读不出把「或」
// 想成了「与」，串联合计那一行才是方向的对证。
func TestParallelMath(t *testing.T) {
	two := []float64{4700, 10000}
	if got := parallelOf(two); math.Abs(got-3197.278) > 0.01 {
		t.Errorf("parallelOf(4.7k, 10k) = %v, want 3197.28", got)
	}
	if got := seriesOf(two); got != 14700 {
		t.Errorf("seriesOf(4.7k, 10k) = %v, want 14700", got)
	}
	// 一颗不算并联：那一行会印成它自己，看着像「并了一颗也是这个数」。
	if got := parallelOf([]float64{4700}); got != 0 {
		t.Errorf("parallelOf(one) = %v, want 0", got)
	}
	if got := seriesOf([]float64{4700}); got != 4700 {
		t.Errorf("seriesOf(one) = %v, want 4700", got)
	}
	if got := parallelOf(nil); got != 0 {
		t.Errorf("parallelOf(nil) = %v, want 0", got)
	}
	// 合计必然低于最小的那一颗，越接近最小越说明那颗是凑数的；这一条是用户唯一的自检。
	three := []float64{10000, 22000, 4700}
	if got := parallelOf(three); got >= 4700 {
		t.Errorf("parallelOf = %v, want it below the least of them", got)
	}
	// 混进一个 0（宿主自己塞的，输入框那一路读不出 0）就整个不算：一条导线并联出来的
	// 「0 Ω」与「这一列没填」在面板上是同一串字，宁可不给。
	if got := parallelOf([]float64{10000, 0}); got != 0 {
		t.Errorf("parallelOf with a zero = %v, want 0", got)
	}
	if got := seriesOf([]float64{10000, -1}); got != 0 {
		t.Errorf("seriesOf with a negative = %v, want 0", got)
	}
	if got := ohmText(parallelOf(two)); got != "3.197 kΩ" {
		t.Errorf("ohmText of the parallel total = %q, want 3.197 kΩ", got)
	}
	if got := ohmText(seriesOf(two)); got != "14.7 kΩ" {
		t.Errorf("ohmText of the series total = %q, want 14.7 kΩ", got)
	}
}

// 空着不算错：那是还没开始写。有一项读不出时先报那一句——「至少两颗」会把人往逗号那边
// 支走，而该改的是那个词。
func TestParallelComplain(t *testing.T) {
	o := ParallelToolOptions{Bad: "B", Few: "F"}
	for _, tc := range []struct {
		in, want string
	}{
		{"4.7k, 10k", ""},
		{"10k, 22k, 4.7k", ""},
		{"", ""},
		{"   ", ""},
		{"10k", "F"},
		{"10k, kk", "B"},
		{"kk", "B"},
		{"10k, 0", "B"},
	} {
		if got := parallelComplain(tc.in, o); got != tc.want {
			t.Errorf("parallelComplain(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 面板那一路要钉的是：三行读数报的是同一次解析，那颗坏项要把整块压掉（半列合计看着最像
// 一个真数），以及宿主在别处改了单子时读数跟上。
func TestParallelTool(t *testing.T) {
	list := "4.7k, 10k"
	tt := ui.NewTester(func() {
		ParallelTool("par", &list, ParallelToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Parallel Copy")
	if got := tt.Clipboard(); got != "3.197 kΩ" {
		t.Errorf("parallel = %q, want 4.7k ∥ 10k", got)
	}
	click(t, tt, "Series total Copy")
	if got := tt.Clipboard(); got != "14.7 kΩ" {
		t.Errorf("series = %q, want 4.7k + 10k", got)
	}
	click(t, tt, "Resistors read Copy")
	if got := tt.Clipboard(); got != "2" {
		t.Errorf("read = %q, want two items", got)
	}
	// 一颗：并联没有对象，三行一起撤掉，只留那一句「至少两颗」。
	click(t, tt, "Resistances")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("10k")
	tt.Frame()
	find(t, tt, "write at least two resistances")
	missing(t, tt, "Parallel Copy")
	missing(t, tt, "Resistors read Copy")
	// 混进一颗读不出的：报那一句，且三行一起撤——留着会让人抄走一个少了项的合计。
	click(t, tt, "Resistances")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("10k, kk, 22k")
	tt.Frame()
	find(t, tt, "not a resistance (4.7k, 4k7, 10R)")
	missing(t, tt, "Parallel Copy")
	if list != "10k, kk, 22k" {
		t.Errorf("host list = %q, want the typed text kept", list)
	}
	// 小数逗号被读成两颗：颗数那一行是唯一看得见的证据，所以它必须跟着改。
	click(t, tt, "Resistances")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4,7")
	tt.Frame()
	click(t, tt, "Resistors read Copy")
	if got := tt.Clipboard(); got != "2" {
		t.Errorf("read = %q for \"4,7\", want the misread to show up as two items", got)
	}
	click(t, tt, "Parallel Copy")
	if got := tt.Clipboard(); got != "2.545 Ω" {
		t.Errorf("parallel = %q, want 4 ∥ 7", got)
	}
	// 宿主在别处换了一整列：读数跟上，且这一件一个字都不往宿主那串里写。
	list = "1k, 2k, 3k"
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Parallel Copy")
	if got := tt.Clipboard(); got != "545.455 Ω" {
		t.Errorf("parallel = %q, want 1k ∥ 2k ∥ 3k", got)
	}
	click(t, tt, "Series total Copy")
	if got := tt.Clipboard(); got != "6 kΩ" {
		t.Errorf("series = %q, want 6 kΩ", got)
	}
	if list != "1k, 2k, 3k" {
		t.Errorf("host list = %q, want the readings not to write back", list)
	}
}
