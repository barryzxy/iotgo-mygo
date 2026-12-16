package tmaitools

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 字母位是这一串字里最容易读错的一处：它站在小数点该站的地方，而它自身带的量级
// 又随大小写变（0m5 是毫欧、0M5 是兆欧）。逗号按小数点收、单位可以跟在末尾也可以
// 省掉，几种写法各有一句要紧的话；两个字母位与两处小数点必须报错而不是硬算。
func TestParseOhms(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want float64
	}{
		{"4700", 4700},
		{"4.7k", 4700},
		{"4K7", 4700},
		{"4,7 k", 4700},
		{"4.7 kΩ", 4700},
		{"4700 ohm", 4700},
		{"10R", 10},
		{"10 R", 10},
		{"4R7", 4.7},
		{"R47", 0.47},
		{"0m5", 5e-4},
		{"0M5", 5e5},
		{"470µ", 4.7e-4},
		{"470 µΩ", 4.7e-4},
		{"1e3", 1000},
		{"0.1", 0.1},
		{"2R2", 2.2},
	} {
		got, err := parseOhms(tc.in)
		if err != nil {
			t.Errorf("parseOhms(%q): %v", tc.in, err)
			continue
		}
		if got < tc.want*0.999 || got > tc.want*1.001 {
			t.Errorf("parseOhms(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
	// 猜量级是最坏的答案：4k7 读成 4.7 会摆出一排看着完全正经的环。
	for _, bad := range []string{
		"", "   ", "zz", "4k7r", "1R5M", "4.7K.5", "R", "k", "0", "-100", "NaN", "Inf", "1.2.3",
	} {
		if got, err := parseOhms(bad); err == nil {
			t.Errorf("parseOhms(%q) = %v, want an error", bad, got)
		}
	}
}

// 读数与输入用的是同一张字母表：写回框里的那串字必须还能被 parseOhms 读回来，
// 否则面板不许人抄自己刚读到的那一行。三位小数抹平后末尾的零要削掉。
func TestOhmText(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		want string
	}{
		{4700, "4.7 kΩ"},
		{4700000, "4.7 MΩ"},
		{1e9, "1 GΩ"},
		{1000, "1 kΩ"},
		{100, "100 Ω"},
		{996, "996 Ω"},
		{0.47, "470 mΩ"},
		{4.7e-4, "470 µΩ"},
		{0, "0 Ω"},
		{4716.9811, "4.717 kΩ"},
	} {
		if got := ohmText(tc.v); got != tc.want {
			t.Errorf("ohmText(%v) = %q, want %q", tc.v, got, tc.want)
		}
		if tc.v > 0 {
			if back, err := parseOhms(tc.want); err != nil || back < tc.v*0.999 || back > tc.v*1.001 {
				t.Errorf("parseOhms(%q) = %v/%v, want it to read back %v", tc.want, back, err, tc.v)
			}
		}
	}
}

// 环数是这一件的分岔：四环两位、五环三位，收拢位数时进了一位就得把指数挪一格
// （996 Ω 在四环下是 1 kΩ 而不是 99 6），倍率超出金与银那两头要报错而不是偷偷移小数点。
// 三行读数报的都得是那几道环真能表示的数。
func TestResistorBands(t *testing.T) {
	for _, tc := range []struct {
		v     float64
		rings int
		coded float64
		bands string
	}{
		{4700, 4, 4700, "4 7 ×100 ±5%"},
		{4700, 5, 4700, "4 7 0 ×10 ±1%"},
		{47000, 4, 47000, "4 7 ×1k ±5%"},
		{996, 4, 1000, "1 0 ×100 ±5%"},
		{9960, 4, 10000, "1 0 ×1k ±5%"},
		{999, 5, 999, "9 9 9 ×1 ±1%"},
		{999.6, 5, 1000, "1 0 0 ×10 ±1%"},
		{100, 4, 100, "1 0 ×10 ±5%"},
		{4.7, 4, 4.7, "4 7 0.1 ±5%"},
		{0.47, 4, 0.47, "4 7 0.01 ±5%"},
		{0.5, 4, 0.5, "5 0 0.01 ±5%"},
		{1500, 5, 1500, "1 5 0 ×10 ±1%"},
		{1e10, 4, 1e10, "1 0 ×1G ±5%"},
		{22, 4, 22, "2 2 ×1 ±5%"},
	} {
		coded, bs, err := resistorBands(tc.v, tc.rings)
		if err != nil {
			t.Errorf("resistorBands(%v, %d): %v", tc.v, tc.rings, err)
			continue
		}
		if coded < tc.coded*0.999 || coded > tc.coded*1.001 {
			t.Errorf("resistorBands(%v, %d) coded = %v, want %v", tc.v, tc.rings, coded, tc.coded)
		}
		var got []string
		for _, b := range bs {
			got = append(got, b.text)
		}
		if strings.Join(got, " ") != tc.bands {
			t.Errorf("resistorBands(%v, %d) bands = %q, want %q", tc.v, tc.rings, strings.Join(got, " "), tc.bands)
		}
	}
	// 越界分两头，且必须是报错而不是补一道不存在的环：0.047 四环要 ×0.001，
	// 而色环最短只到银的 ×0.01；五环多一位有效数字，同一个数反而更装不下。
	for _, tc := range []struct {
		v     float64
		rings int
	}{
		{0.047, 4}, {0.047, 5}, {0.5, 5}, {1e11, 4}, {1e12, 5}, {0, 4}, {-100, 4},
	} {
		if _, bs, err := resistorBands(tc.v, tc.rings); err == nil {
			t.Errorf("resistorBands(%v, %d) = %v, want an error", tc.v, tc.rings, bs)
		}
	}
	// 环数越界退四环，与其余各件对越界档位同一条口径。
	if got := resRingsClamp(9); got != 4 {
		t.Errorf("resRingsClamp(9) = %d, want 4", got)
	}
	_, bs, err := resistorBands(4700, 7)
	if err != nil || len(bs) != 4 {
		t.Errorf("resistorBands(4700, 7) = %v/%v, want the four-ring bands", bs, err)
	}
}

// 容差与区间是同一件事的两种写法：区间从环表示的那个数算，不是从人敲进去的那一个——
// 四环摆不出 4.73，报一个含 4.73 的区间就是把没算的账算给用户。
func TestResReadings(t *testing.T) {
	if got := resTolerance(4); got != "±5%" {
		t.Errorf("resTolerance(4) = %q", got)
	}
	if got := resTolerance(5); got != "±1%" {
		t.Errorf("resTolerance(5) = %q", got)
	}
	if got := resRange(4700, 4); got != "4.465 kΩ – 4.935 kΩ" {
		t.Errorf("resRange(4700, 4) = %q", got)
	}
	if got := resRange(1000, 5); got != "990 Ω – 1.01 kΩ" {
		t.Errorf("resRange(1000, 5) = %q", got)
	}
	// 996 Ω 在四环下摆的是 1 kΩ，区间就该围着 1 kΩ 而不是围着 996。
	if got := resRange(mustCoded(t, 996, 4), 4); got != "950 Ω – 1.05 kΩ" {
		t.Errorf("the four-ring range for 996 Ω = %q, want it centred on 1 kΩ", got)
	}
}

// mustCoded 取那几道环真正表示的数，测试里用它把「人敲的」与「环摆的」分开。
func mustCoded(t *testing.T, v float64, rings int) float64 {
	t.Helper()
	coded, _, err := resistorBands(v, rings)
	if err != nil {
		t.Fatalf("resistorBands(%v, %d): %v", v, rings, err)
	}
	return coded
}

// 三句报错各指一处：读不出数、太小、太大——换环数是后两句唯一的解法，合成一句
// 人就只会去改那个数。空框不是错，0 是错（宿主忘了给初值时屏上正写着「0 Ω」）。
func TestResComplain(t *testing.T) {
	o := ResistorToolOptions{Bad: "B", Small: "S", Big: "G"}
	for _, tc := range []struct {
		in    string
		rings int
		want  string
	}{
		{"", 4, ""},
		{"4k7", 4, ""},
		{"4,7", 4, ""},
		{"zz", 4, "B"},
		{"4k7r", 4, "B"},
		{"0.047", 4, "S"},
		{"0.5", 5, "S"},
		{"1e11", 4, "G"},
		{"-100", 4, "B"},
	} {
		if got := resComplain(tc.in, tc.rings, o); got != tc.want {
			t.Errorf("resComplain(%q, %d) = %q, want %q", tc.in, tc.rings, got, tc.want)
		}
	}
	if got := resComplainValue(0, 4, o); got != "B" {
		t.Errorf("resComplainValue(0) = %q, want the host's zero to be complained about", got)
	}
	// 换环数会重问一遍：0.5 在四环装得下，在五环装不下。
	if got := resComplainValue(0.5, 4, o); got != "" {
		t.Errorf("resComplainValue(0.5, 4) = %q, want it to fit four rings", got)
	}
}

// 敲进去的那串要归成一个数交给宿主，框里换回规范形态；打歪了的那串不许动宿主。
// 换环数重装那一排环并把容差一起换掉；装不进时整排撤掉并说一句为什么。
func TestResistorTool(t *testing.T) {
	ohm, rings := 4700.0, 4
	tt := ui.NewTester(func() {
		ResistorTool("res", &ohm, &rings, ResistorToolOptions{Hint: "The letter stands where the point goes."})
	}, 560, 620)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "Rings 1 4")
	find(t, tt, "Rings 2 7")
	find(t, tt, "Rings 3 ×100")
	find(t, tt, "Rings 4 ±5%")
	find(t, tt, "The letter stands where the point goes.")
	click(t, tt, "Value Copy")
	if got := tt.Clipboard(); got != "4.7 kΩ" {
		t.Errorf("clipboard = %q, want the coded value", got)
	}
	click(t, tt, "Tolerance Copy")
	if got := tt.Clipboard(); got != "±5%" {
		t.Errorf("clipboard = %q, want the four-ring tolerance", got)
	}
	click(t, tt, "Range Copy")
	if got := tt.Clipboard(); got != "4.465 kΩ – 4.935 kΩ" {
		t.Errorf("clipboard = %q, want the tolerance spread", got)
	}
	// 换五环：多一位有效数字，第五道环是容差，那一排得整个重装。
	click(t, tt, "5 rings")
	if rings != 5 {
		t.Errorf("host rings = %d, want it written back", rings)
	}
	find(t, tt, "Rings 3 0")
	find(t, tt, "Rings 4 ×10")
	find(t, tt, "Rings 5 ±1%")
	missing(t, tt, "Rings 3 ×100")
	click(t, tt, "Tolerance Copy")
	if got := tt.Clipboard(); got != "±1%" {
		t.Errorf("clipboard = %q, want the five-ring tolerance", got)
	}
	// 敲一串别的写法：归成同一个数交给宿主，读数与它对齐（输入框里那串草稿不作检查——
	// 测试器看不到输入缓冲，能看到的只有宿主那一份数与三行读数）。
	click(t, tt, "Resistance")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4,7K")
	tt.Frame()
	if ohm != 4700 {
		t.Errorf("host value = %v, want 4700", ohm)
	}
	click(t, tt, "Value Copy")
	if got := tt.Clipboard(); got != "4.7 kΩ" {
		t.Errorf("clipboard = %q, want the reading to follow the typed value", got)
	}
	find(t, tt, "Rings 3 0")
	// 打歪的那串：报一句，且不许动宿主——把人刚算出来的阻值抹成 0 是最坏的答案。
	click(t, tt, "Resistance")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("4k7r")
	tt.Frame()
	find(t, tt, "not a resistance (4.7k, 4k7, 10R)")
	if ohm != 4700 {
		t.Errorf("host value = %v after a bad draft, want it left alone", ohm)
	}
	// 环还在：报的是框里那串字读不出，不是上一份数没了。
	find(t, tt, "Rings 4 ×10")
	// 宿主自己换一个装不进五环的数：那一路没有 OnChange 经过，报错得由 Watch 那一条问出来，
	// 否则屏上只是静悄悄少一排环，人不知道少了什么。
	ohm = 0.5
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "too small for these rings")
	missing(t, tt, "Rings 1 5")
	missing(t, tt, "Value Copy")
	// 换回四环就装得下了：换档要重问一次，而不是等用户再敲一遍。
	click(t, tt, "4 rings")
	missing(t, tt, "too small for these rings")
	find(t, tt, "Rings 1 5")
	find(t, tt, "Rings 3 0.01")
	click(t, tt, "Value Copy")
	if got := tt.Clipboard(); got != "500 mΩ" {
		t.Errorf("clipboard = %q, want 0.5 Ω back", got)
	}
	// 读数写不回宿主：这一件改值只有框里那一条路。
	if ohm != 0.5 {
		t.Errorf("host value = %v, want the readings not to write back", ohm)
	}
}

// 一位一位敲一个数（每敲一个过一帧，那才是真人的节奏）：面板把数归成规范形态写回框里，
// 这一步不许把光标挤到后缀后面去——否则敲「4700」会停在 4，敲「4.7」会窜成 47。
func TestResistorToolTyping(t *testing.T) {
	ohm, rings := 1000.0, 4
	tt := ui.NewTester(func() {
		ResistorTool("restype", &ohm, &rings, ResistorToolOptions{})
	}, 560, 620)
	tt.Advance(300 * time.Millisecond)
	click(t, tt, "Resistance")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "4700" {
		tt.Type(string(r))
	}
	if ohm != 4700 {
		t.Errorf("host value = %v after typing 4700 one digit at a time, want 4700", ohm)
	}
	find(t, tt, "Rings 3 ×100")
	// 带小数点的那一种：小数点后的两个零不该把数抬到 470，也不该被那个「 Ω」吞掉。
	click(t, tt, "Resistance")
	tt.Key(ui.Cmd, ui.KeyA)
	for _, r := range "4.700" {
		tt.Type(string(r))
	}
	if ohm != 4.7 {
		t.Errorf("host value = %v after typing 4.700, want 4.7", ohm)
	}
	find(t, tt, "Rings 3 0.1")
}

// 宿主给的字可以换，说明句不给就不画；环数越界在装配时被收成四环而不是画一排怪环。
func TestResistorToolWords(t *testing.T) {
	ohm, rings := 220.0, 9
	tt := ui.NewTester(func() {
		ResistorTool("resw", &ohm, &rings, ResistorToolOptions{
			Input: "Target",
			Value: "Coded",
			Copy:  "Grab",
			Big:   "out of reach",
			Small: "below the shortest",
		})
	}, 560, 620)
	tt.Advance(300 * time.Millisecond)
	if rings != 4 {
		t.Errorf("host rings = %d, want the out-of-range value clamped", rings)
	}
	find(t, tt, "Coded Grab")
	missing(t, tt, "Value Copy")
	click(t, tt, "Coded Grab")
	if got := tt.Clipboard(); got != "220 Ω" {
		t.Errorf("clipboard = %q, want 220 Ω", got)
	}
	// 没给 Hint 就不摆那一行；每道环的名字跟着 Rings 那一档走。
	missing(t, tt, "The letter stands where the point goes.")
	find(t, tt, "Rings 1 2")
	find(t, tt, "Target")
	missing(t, tt, "Resistance")
	// 大到装不进时报的是宿主那句，不是默认的「too big…」。
	ohm = 1e11
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "out of reach")
	missing(t, tt, "too big for these rings")
}

// 没给标签或没给绑定，就装不出一个能改的色环面板。
func TestResistorToolNeeds(t *testing.T) {
	ohm, rings := 1000.0, 4
	panics(t, "no label", func() {
		render(func() { ResistorTool("", &ohm, &rings, ResistorToolOptions{}) })
	})
	panics(t, "no value", func() {
		render(func() { ResistorTool("res", nil, &rings, ResistorToolOptions{}) })
	})
	panics(t, "no rings", func() {
		render(func() { ResistorTool("res", &ohm, nil, ResistorToolOptions{}) })
	})
}
