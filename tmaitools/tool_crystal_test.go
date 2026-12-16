package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 每颗到地那个数必须是「两倍」而不是「一倍」：两颗串联着看进晶振，把 2 漏掉会得到一颗
// 差一倍的电容，装上后频率偏得出来却没人知道为什么。Cl 没高过杂散时要报错而不是给一个
// 负数——那说的是这块板杂散太大，不是要焊一颗负电容。
func TestCrystalMath(t *testing.T) {
	for _, tc := range []struct {
		load, stray, want float64
	}{
		{18, 5, 26}, {12, 6, 12}, {20, 7, 26}, {5, 5, math.NaN()}, {5, 6, math.NaN()},
		{0, 5, math.NaN()}, {-18, 5, math.NaN()}, {18, 0, math.NaN()},
	} {
		got := cryEach(tc.load, tc.stray)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("cryEach(%v, %v) = %v, want %v", tc.load, tc.stray, got, tc.want)
		}
	}
	// 反算那条式子要与之闭合：装 27 pF、杂散 5 pF，晶振看到的仍是 18.5 pF。
	for _, tc := range []struct {
		c, stray, want float64
	}{{27, 5, 18.5}, {22, 5, 16}, {33, 7, 23.5}, {0, 5, math.NaN()}, {27, 0, math.NaN()}} {
		got := cryLoad(tc.c, tc.stray)
		if math.IsNaN(tc.want) != math.IsNaN(got) || (!math.IsNaN(tc.want) && math.Abs(got-tc.want) > 1e-9) {
			t.Errorf("cryLoad(%v, %v) = %v, want %v", tc.c, tc.stray, got, tc.want)
		}
	}
	// 皮法要停在「p」这一档：siText 收的是法拉，忘了换算会把 26 pF 印成「26 F」。
	for _, tc := range []struct {
		in   float64
		want string
	}{{26, "26 pF"}, {18.5, "18.5 pF"}, {0.5, "0.5 pF"}, {1500, "1.5 nF"}} {
		if got := capText(tc.in); got != tc.want {
			t.Errorf("capText(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if got := capText(math.NaN()); got != "—" {
		t.Errorf("capText(NaN) = %q, want a dash", got)
	}
	// 取到的正好是那一档时写「±0 pF」而不是「0 F」，也不把零抹成没答案；差值必须带符号，
	// 少一皮法与多一皮法把频率往两个方向拉。
	for _, tc := range []struct {
		load, stray, std float64
		want             string
	}{
		{18, 5, 26, "±0 pF"}, {18, 5, 27, "0.5 pF"}, {18, 5, 22, "-2 pF"}, {18, 5, 0, "—"},
	} {
		if got := cryDiff(tc.load, tc.stray, tc.std); got != tc.want {
			t.Errorf("cryDiff(%v, %v, %v) = %q, want %q", tc.load, tc.stray, tc.std, got, tc.want)
		}
	}
}

// 先问读不读得出数，再问 Cl 高没高过杂散：那一格才打到一半时可能读成 0，这时候说
// 「没高过杂散」是把人往板子上支走，而该说的只有「这格读不出一个数」。
func TestCrystalComplain(t *testing.T) {
	o := CrystalToolOptions{Bad: "B", Under: "U"}
	for _, tc := range []struct {
		load, stray, want string
	}{
		{"18", "5", ""},
		{"18", "18", "U"},
		{"5", "18", "U"},
		{"", "5", ""},
		{"18", "", ""},
		{"1,8", "5", "U"},
		{"18,5", "5", ""},
		{"ab", "5", "B"},
		{"18", "-5", "B"},
		{"18", "5°F", "B"},
	} {
		if got := cryComplain(tc.load, tc.stray, o); got != tc.want {
			t.Errorf("cryComplain(%q, %q) = %q, want %q", tc.load, tc.stray, got, tc.want)
		}
	}
}

// 面板那一路要钉的是换档会连着改三行读数、坏草稿不许把已有的读数撤干净，以及宿主改了
// 杂散时框里那串字要跟着回写——只问宿主会让面板顶着一句没人敲过的「5」。
func TestCrystalTool(t *testing.T) {
	load, stray, series := 18.0, 5.0, 12
	tt := ui.NewTester(func() {
		CrystalTool("xtal", &load, &stray, &series, CrystalToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Each to ground Copy")
	if got := tt.Clipboard(); got != "26 pF" {
		t.Errorf("each = %q, want twice the 13 pF left after the stray", got)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "27 pF" {
		t.Errorf("standard = %q, want the E12 step above 26", got)
	}
	click(t, tt, "Actual Cl Copy")
	if got := tt.Clipboard(); got != "18.5 pF" {
		t.Errorf("actual = %q, want half of 27 plus the 5 pF stray", got)
	}
	click(t, tt, "Off target Copy")
	if got := tt.Clipboard(); got != "0.5 pF" {
		t.Errorf("off = %q, want it short of the datasheet's 18 pF", got)
	}
	// 换到 E6：买得到的是 22 而不是 27，实际负载掉到 16 pF，那一行差值翻成负数。
	click(t, tt, "E6")
	if series != 6 {
		t.Errorf("host series = %v, want the picker to write back", series)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "22 pF" {
		t.Errorf("standard = %q, want the E6 step below 26", got)
	}
	click(t, tt, "Off target Copy")
	if got := tt.Clipboard(); got != "-2 pF" {
		t.Errorf("off = %q, want the undershoot kept signed", got)
	}
	// 杂散敲成 20：比 Cl 还大，四行一起撤掉并说清是电路的事不是字的事。
	click(t, tt, "Stray capacitance (pF)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("20")
	tt.Frame()
	find(t, tt, "Cl is not above the stray capacitance")
	missing(t, tt, "Each to ground Copy")
	missing(t, tt, "Off target Copy")
	// 那格打到一半：报的是「读不出一个数」，宿主不动，四行也不该被一串没敲完的字抹掉。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ab")
	tt.Frame()
	find(t, tt, "not a number above zero")
	if stray != 20 {
		t.Errorf("host stray = %v after a bad draft, want it left alone", stray)
	}
	// 补回一个真数并把杂散交回宿主改：面板顶着一个「ab」或「20」都不行，得回写成规范形态。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("5")
	tt.Frame()
	stray = 6
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Actual Cl Copy")
	if got := tt.Clipboard(); got != "17 pF" {
		t.Errorf("actual = %q, want the host's 6 pF stray used, got %v", got, stray)
	}
	// 读数不回写：这一件改值只有那两格与那一排档。
	if load != 18 || series != 6 {
		t.Errorf("host = %v/%v, want the readings not to write back", load, series)
	}
}

// 缺 label 或漏绑一个指针是「面板永远答不上话」那一类错：它不崩，只是安静地什么都不算，
// 所以在装配期就 panic，而不是让人带着一个假数去焊板。
func TestCrystalToolGuards(t *testing.T) {
	load, stray, series := 18.0, 5.0, 12
	panics(t, "CrystalTool without a label", func() {
		render(func() { CrystalTool("", &load, &stray, &series, CrystalToolOptions{}) })
	})
	panics(t, "CrystalTool without a bound pointer", func() {
		render(func() { CrystalTool("xtal", &load, nil, &series, CrystalToolOptions{}) })
	})
	// 认不得的档位退回最密的 E24，并且把夹好的数写回宿主：那一排钮总会有一颗亮着，不能让
	// 宿主顶着一个 9 而脸上一颗都没亮。
	series = 9
	tt := ui.NewTester(func() {
		CrystalTool("xtal", &load, &stray, &series, CrystalToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	if series != 24 {
		t.Errorf("host series = %v, want an unknown step clamped to E24", series)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "27 pF" {
		t.Errorf("standard = %q, want the clamped step used", got)
	}
}
