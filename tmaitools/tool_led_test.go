package tmaitools

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 三格输入都靠 parseNum 收，而人会敲的比「12」多得多：粘贴来的 "1 200"、欧洲图纸的
// "3,3"、只打了一个小数点的 "3,"。最后那一串必须报错而不是读成 3——把 "3," 认成 3
// 会在人正要输入 3.3 的那一瞬把供电改小一档。
func TestParseNum(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
	}{
		{"12", 12},
		{"3.3", 3.3},
		{"3,3", 3.3},
		{"1 200", 1200},
		{"  20 ", 20},
		{"0.02", 0.02},
		{".5", 0.5},
		{"2e3", 2000},
	} {
		got, err := parseNum(tc.in)
		if err != nil {
			t.Errorf("parseNum(%q): %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseNum(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	// 0 与负数在这一件里一律不是合法输入：0 mA 的目标电流会算出一颗无穷大的电阻，
	// 0 V 的灯压意味着那一格填错了（或者根本没有灯）。
	for _, bad := range []string{"", "   ", ".", "0", "-1", "abc", "NaN", "Inf", "1.2.3", "1e999"} {
		if got, err := parseNum(bad); err == nil {
			t.Errorf("parseNum(%q) = %v, want an error", bad, got)
		}
	}
	// "3," 读成 3 而不是报错：那正是人刚敲到一半的那串字，报一句红字会把「打错了」
	// 说给一个没打错的人听。它也不该被改写——typeIn 之后 hostIn 见数相同就不动那一格。
	if got, err := parseNum("3,"); err != nil || got != 3 {
		t.Errorf("parseNum(\"3,\") = %v/%v, want 3", got, err)
	}
	// 写回框里的那串字必须还能被读回来，否则宿主改过一次之后那一格就再也认不得自己。
	for _, v := range []float64{12, 3.3, 0.02, 1200, 2e6} {
		back, err := parseNum(numEcho(v))
		if err != nil || back != v {
			t.Errorf("parseNum(numEcho(%v)) = %v/%v, want it to read back", v, back, err)
		}
	}
}

// 档位决定拣得到哪些数，而「取哪一颗」只有一条不许商量的规矩：只能往上取。
// 往下取那一点「就近」是在替灯过流。跨量级（950 → 1000）与正好落在标准值上（1000 → 1000）
// 是两个最容易写反的边角。
func TestLedUp(t *testing.T) {
	for _, tc := range []struct {
		n    int
		v    float64
		want float64
	}{
		{24, 500, 510},
		{24, 260, 270},
		{24, 510, 510},
		{24, 950, 1000},
		{24, 1000, 1000},
		{24, 47, 47},
		{24, 47.1, 51},
		{24, 0.47, 0.47},
		{24, 0.48, 0.51},
		{12, 500, 560},
		{12, 300, 330},
		{12, 820, 820},
		{6, 500, 680},
		{6, 6.8, 6.8},
		{6, 6.9, 10},
	} {
		got := ledUp(ledTable(tc.n), tc.v)
		if got < tc.want*0.999999 || got > tc.want*1.000001 {
			t.Errorf("ledUp(E%d, %v) = %v, want %v", tc.n, tc.v, got, tc.want)
		}
		if got < tc.v*(1-1e-9) {
			t.Errorf("ledUp(E%d, %v) = %v, want it not to round down", tc.n, tc.v, got)
		}
	}
	// 越界的档位退 E24，0 与负数回 0（调用方都在算不出来的那一段里）。
	if got := ledSeriesClamp(0); got != 24 {
		t.Errorf("ledSeriesClamp(0) = %d, want 24", got)
	}
	if got := ledSeriesClamp(5); got != 24 {
		t.Errorf("ledSeriesClamp(5) = %d, want 24", got)
	}
	if len(ledTable(3)) != len(ledE24) {
		t.Errorf("ledTable(3) has %d values, want the E24 set", len(ledTable(3)))
	}
	if got := ledUp(ledE24, 0); got != 0 {
		t.Errorf("ledUp(E24, 0) = %v, want 0", got)
	}
	if got := ledUp(ledE24, -100); got != 0 {
		t.Errorf("ledUp(E24, -100) = %v, want 0", got)
	}
}

// 供电没高过灯压时不许给一个负数阻值——那一档要改的是电路。零与负数、NaN 都得挡住：
// 它们能过 ParseFloat，却会顺着 Log10 变成一颗买不到的电阻。
func TestLedOhms(t *testing.T) {
	for _, tc := range []struct {
		supply, forward, milli float64
		want                   float64
	}{
		{12, 2, 20, 500},
		{5, 2, 20, 150},
		{9, 3, 10, 600},
		{3.3, 2, 5, 260},
	} {
		got, err := ledOhms(tc.supply, tc.forward, tc.milli)
		if err != nil {
			t.Errorf("ledOhms(%v, %v, %v): %v", tc.supply, tc.forward, tc.milli, err)
			continue
		}
		// 1e-9 是浮点的账，不是这一件的账：0.02 存进来就是 0.020000000000000004。
		if math.Abs(got-tc.want) > tc.want*1e-9 {
			t.Errorf("ledOhms(%v, %v, %v) = %v, want %v", tc.supply, tc.forward, tc.milli, got, tc.want)
		}
	}
	for _, tc := range []struct{ supply, forward, milli float64 }{
		{2, 2, 20}, {1.8, 2, 20}, {0, 2, 20}, {-12, 2, 20},
		{12, 0, 20}, {12, -2, 20}, {12, 2, 0}, {12, 2, -20},
		{math.NaN(), 2, 20}, {12, math.NaN(), 20}, {12, 2, math.NaN()},
		{math.Inf(1), 2, 20},
	} {
		if got, err := ledOhms(tc.supply, tc.forward, tc.milli); err == nil {
			t.Errorf("ledOhms(%v, %v, %v) = %v, want an error", tc.supply, tc.forward, tc.milli, got)
		}
	}
}

// 三行读数是同一条欧姆定律的三种问法，它们必须互相咬合：实际电流永远不许超过目标
// （那正是「往上取」存在的理由），功耗必须等于那颗电阻上的电压乘以同一个电流。
func TestLedReadings(t *testing.T) {
	for _, series := range []int{6, 12, 24} {
		for _, tc := range [][3]float64{{12, 2, 20}, {5, 2, 20}, {24, 12, 10}, {3.3, 2, 5}, {9, 3, 2}} {
			std := ledStd(tc[0], tc[1], tc[2], series)
			if std <= 0 {
				t.Errorf("ledStd(%v, E%d) = %v, want a real resistor", tc, series, std)
				continue
			}
			milli := ledMilli(tc[0], tc[1], std)
			// 容差是给浮点的，不是给「就近」留后门：往下取一颗会多出毫安，那才是这条要拦的。
			if milli > tc[2]*(1+1e-9) {
				t.Errorf("E%d with %v V: std %v Ω draws %v mA, over the %v mA target", series, tc[0], std, milli, tc[2])
			}
			want := (tc[0] - tc[1]) / std * 1e3
			if math.Abs(milli-want) > 1e-9 {
				t.Errorf("ledMilli(%v, %v, %v) = %v, want %v", tc[0], tc[1], std, milli, want)
			}
			watt := ledWatt(tc[0], tc[1], std)
			if math.Abs(watt-(tc[0]-tc[1])*milli*1e-3) > 1e-9 {
				t.Errorf("ledWatt(%v, %v, %v) = %v, want U×I", tc[0], tc[1], std, watt)
			}
		}
	}
	// 那颗数是照档位取的，不是照目标凑的：12 V 串一只 2 V 的灯要 20 mA，E24 上是 510 Ω。
	// 比的是尾数——5.1×100 落进 float64 是 509.99999999999994，读数那几件自己会抹平。
	if got := ledStd(12, 2, 20, 24); math.Abs(got-510) > 510*1e-9 {
		t.Errorf("ledStd(12, 2, 20, 24) = %v, want 510", got)
	}
	if got := ledStd(12, 2, 20, 12); math.Abs(got-560) > 560*1e-9 {
		t.Errorf("ledStd(12, 2, 20, 12) = %v, want 560", got)
	}
	// 档位越界退 E24，与 ledTable 同一条口径；算不出来时回 0 而不是负数。
	if got := ledStd(12, 2, 20, 0); math.Abs(got-510) > 510*1e-9 {
		t.Errorf("ledStd(12, 2, 20, 0) = %v, want the E24 pick", got)
	}
	if got := ledStd(2, 3, 20, 24); got != 0 {
		t.Errorf("ledStd(2, 3, 20, 24) = %v, want 0 when the supply is too low", got)
	}
	if got := ledMilli(12, 2, 0); got != 0 {
		t.Errorf("ledMilli with no resistor = %v, want 0 rather than a divide by zero", got)
	}
	if got := ledWatt(12, 2, 0); got != 0 {
		t.Errorf("ledWatt with no resistor = %v, want 0", got)
	}
}

// 读数是要抄进笔记的：单位前缀挑错一档，0.0196 A 就成了 19600 mA，而 196 mW 那颗电阻
// 会被人选成 0.25 W 的封装烧掉。末尾的零也要削掉——"2.0 W" 看着像是量出来的。
func TestLedTexts(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		unit string
		want string
	}{
		{0.0196078, "A", "19.61 mA"},
		{0.196078, "W", "196.08 mW"},
		{5e-4, "A", "500 µA"},
		{820, "V", "820 V"},
		{1500, "W", "1.5 kW"},
		{2e6, "W", "2 MW"},
		{1, "A", "1 A"},
		{0, "W", "0 W"},
	} {
		if got := siText(tc.v, tc.unit); got != tc.want {
			t.Errorf("siText(%v, %q) = %q, want %q", tc.v, tc.unit, got, tc.want)
		}
	}
	for _, tc := range []struct {
		v    float64
		want string
	}{
		{2, "2"}, {1.5, "1.5"}, {100, "100"}, {19.6078, "19.61"}, {0.126, "0.13"}, {0, "0"},
	} {
		if got := twoText(tc.v); got != tc.want {
			t.Errorf("twoText(%v) = %q, want %q", tc.v, got, tc.want)
		}
	}
}

// 两句报错各指一处：Bad 让人改框里的字，Low 让人改那串灯。合成一句，人就只会在电阻
// 与电流之间来回改。空草稿不是错——那只是一格还没打字，报一句红字等于不许人打。
func TestLedComplain(t *testing.T) {
	o := LedToolOptions{Bad: "B", Low: "L"}
	for _, tc := range []struct {
		supply, forward, current string
		want                     string
	}{
		{"12", "2", "20", ""},
		{"3.3", "2", "20", ""},
		{"12", "3,3", "20", ""},
		{" 12 ", "2", "20", ""},
		{"", "", "", ""},
		{"12", "2", "", ""},
		{" ", "2", "20", ""},
		{"ab", "2", "20", "B"},
		{"12", "2", "0", "B"},
		{"0", "2", "20", "B"},
		{"2", "3", "20", "L"},
		{"3", "3", "20", "L"},
	} {
		if got := ledComplain(tc.supply, tc.forward, tc.current, o); got != tc.want {
			t.Errorf("ledComplain(%q, %q, %q) = %q, want %q", tc.supply, tc.forward, tc.current, got, tc.want)
		}
	}
}

// 面板那条路要钉的是四件事：四行读数报的是同一次计算，换档位只重算依赖它的那两行，
// 供电读不出时四行一起撤掉，以及宿主在别处改数时读数跟上。
func TestLedTool(t *testing.T) {
	sup, drop, mil, series := 12.0, 2.0, 20.0, 24
	tt := ui.NewTester(func() {
		LedTool("led", &sup, &drop, &mil, &series, LedToolOptions{Hint: "Rounds up: dimmer LEDs live longer."})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "Rounds up: dimmer LEDs live longer.")
	click(t, tt, "Needed Copy")
	if got := tt.Clipboard(); got != "500 Ω" {
		t.Errorf("needed = %q, want the raw ohm's law", got)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "510 Ω" {
		t.Errorf("standard = %q, want the E24 pick", got)
	}
	click(t, tt, "Actual Copy")
	if got := tt.Clipboard(); got != "19.61 mA" {
		t.Errorf("actual = %q, want the current through 510 Ω", got)
	}
	click(t, tt, "Power Copy")
	if got := tt.Clipboard(); got != "196.08 mW" {
		t.Errorf("power = %q, want U×I on the picked resistor", got)
	}
	// 换 E12：只有依赖档位的那两行动，「该要多少」还是同一个数。
	click(t, tt, "E12")
	if series != 12 {
		t.Errorf("host series = %d, want it written back", series)
	}
	click(t, tt, "Needed Copy")
	if got := tt.Clipboard(); got != "500 Ω" {
		t.Errorf("needed = %q after switching series, want it unchanged", got)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "560 Ω" {
		t.Errorf("standard = %q, want the E12 pick", got)
	}
	click(t, tt, "Actual Copy")
	if got := tt.Clipboard(); got != "17.86 mA" {
		t.Errorf("actual = %q, want the current through 560 Ω", got)
	}
	// 敲一格新的供电：三格草稿各归各的读数，档位留着不动。
	click(t, tt, "Supply (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("9")
	tt.Frame()
	if sup != 9 {
		t.Errorf("host supply = %v, want 9", sup)
	}
	click(t, tt, "Needed Copy")
	if got := tt.Clipboard(); got != "350 Ω" {
		t.Errorf("needed = %q, want (9-2)/0.02", got)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "390 Ω" {
		t.Errorf("standard = %q, want the E12 pick for 350 Ω", got)
	}
	// 宿主在别处改了灯压：那一路没有 OnChange 经过，读数得由镜像那条 Watch 问出来。
	drop = 3
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Needed Copy")
	if got := tt.Clipboard(); got != "300 Ω" {
		t.Errorf("needed = %q after the host changed the drop, want (9-3)/0.02", got)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "330 Ω" {
		t.Errorf("standard = %q, want the E12 pick for 300 Ω", got)
	}
	// 一串读不出数的草稿：报那句改字的，且不许动宿主——把人刚算出来的供电抹成 0 是最坏的答案。
	click(t, tt, "Supply (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ab")
	tt.Frame()
	find(t, tt, "not a number above zero")
	missing(t, tt, "supply is not above the LED drop")
	if sup != 9 {
		t.Errorf("host supply = %v after a bad draft, want it left alone", sup)
	}
	// 供电低于灯压：读数撤掉并说那句改电路的。留一行「-50 Ω」只会让人去查工具是不是坏了。
	click(t, tt, "Supply (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2.5")
	tt.Frame()
	find(t, tt, "supply is not above the LED drop")
	missing(t, tt, "Needed Copy")
	missing(t, tt, "Power Copy")
	if sup != 2.5 {
		t.Errorf("host supply = %v, want the typed number to reach the host", sup)
	}
	// 清空那一格不是错：那只是还没打字，红字会把人支去改另一格。
	click(t, tt, "Supply (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type(" ")
	tt.Frame()
	missing(t, tt, "not a number above zero")
	missing(t, tt, "supply is not above the LED drop")
	// 读数不回写宿主：这一件改值只有那三格输入。
	if sup != 2.5 || drop != 3 || mil != 20 {
		t.Errorf("host values = %v/%v/%v, want the readings not to write back", sup, drop, mil)
	}
}

// 一位一位敲一个数（每敲一个过一帧，那才是真人的节奏）：这一件的三格输入都写纯数字，
// 为的就是这一步不许被打断——敲 "3.3" 要落在 3.3，不能停在 3 或者窜成 33。
func TestLedToolTyping(t *testing.T) {
	sup, drop, mil, series := 12.0, 2.0, 20.0, 24
	tt := ui.NewTester(func() {
		LedTool("ledtype", &sup, &drop, &mil, &series, LedToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "LED drop (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "3.3" {
		tt.Type(string(r))
	}
	if drop != 3.3 {
		t.Errorf("host drop = %v, want 3.3", drop)
	}
	click(t, tt, "Target (mA)")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "1200" {
		tt.Type(string(r))
	}
	if mil != 1200 {
		t.Errorf("host current = %v, want 1200", mil)
	}
	// 9 - 3.3 除以 1.2 A 是 4.75 Ω：读数量级掉到个位，档位照取。
	click(t, tt, "Supply (V)")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("9")
	tt.Frame()
	click(t, tt, "Needed Copy")
	if got := tt.Clipboard(); got != "4.75 Ω" {
		t.Errorf("needed = %q, want (9-3.3)/1.2", got)
	}
	click(t, tt, "Standard Copy")
	if got := tt.Clipboard(); got != "5.1 Ω" {
		t.Errorf("standard = %q, want the E24 pick for 4.75 Ω", got)
	}
}
