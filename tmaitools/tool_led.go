package tmaitools

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算的是灯前面那颗电阻：多余的电压由它扛，流过多少电流由它定。
//
// 三格输入都写纯数字、单位放在标题里——读数里带「V」「mA」这类后缀会把框里正在打的
// 那串字改掉，改一次就多丢一位。色环那一件带后缀是有道理的（字母位正是它要教的写法），
// 这里没有那个理由，就取不打断打字的那一种。

// ledE6、ledE12 与 ledE24 是 IEC 60637 那三档标准值的尾数（乘十的幂即得各量级）。
//
// 摆三档而不是只给 E24：手上有什么料是拣料的人说了算的，老设备上常见的是 E12，
// 粗一档的 E6 也真有人在用；把档位做成读数之一，是为了让「标准值」那一行说的是他手头那一排。
var (
	ledE6  = []float64{1.0, 1.5, 2.2, 3.3, 4.7, 6.8}
	ledE12 = []float64{1.0, 1.2, 1.5, 1.8, 2.2, 2.7, 3.3, 3.9, 4.7, 5.6, 6.8, 8.2}
	ledE24 = []float64{1.0, 1.1, 1.2, 1.3, 1.5, 1.6, 1.8, 2.0, 2.2, 2.4, 2.7, 3.0,
		3.3, 3.6, 3.9, 4.3, 4.7, 5.1, 5.6, 6.2, 6.8, 7.5, 8.2, 9.1}
)

// ledTable 认档位，越界退 E24——那是现在绝大多数贴片料的那一档。
func ledTable(n int) []float64 {
	switch n {
	case 6:
		return ledE6
	case 12:
		return ledE12
	}
	return ledE24
}

// ledSeriesClamp 把宿主的档位收成 6、12、24 之一，零值退 E24。
func ledSeriesClamp(n int) int {
	switch n {
	case 6, 12:
		return n
	}
	return 24
}

// ledUp 取那一档里不小于 v 的最标准值：先定量级，再在尾数里往后找，本档找不到就进一位量级。
//
// 往上取而不是就近：这颗电阻是替灯限流的，取大一点电流只会小一点，灯暗些但活得久；
// 取小一点的「就近」是在替灯过流。少了多少电流由「实际」那一行摊开给人看，不藏着。
func ledUp(table []float64, v float64) float64 {
	if v <= 0 {
		return 0
	}
	exp := math.Floor(math.Log10(v))
	for round := 0; round < 2; round++ {
		base := math.Pow(10, exp+float64(round))
		for _, m := range table {
			if got := m * base; got >= v*(1-1e-9) {
				return got
			}
		}
	}
	// 尾数最大是 9.1，任何数都在这一轮或下一轮里接得住；走到这里只可能是浮点边角，
	// 退成 v 自己而不是回一个 0——报「装不下」对这颗电阻没有意义。
	return v
}

// parseNum 读框里那一串纯数字：空格剥掉、逗号按小数点收（粘贴来的 "1 200" 与欧洲图纸的
// "3,3" 都该落回同一个数），NaN、Inf 与非正数一律拒——三格输入里最小的那个也得是正数，
// 0 mA 的目标电流会算出一颗无穷大的电阻。
func parseNum(text string) (float64, error) {
	t := strings.Join(strings.Fields(text), "")
	t = strings.ReplaceAll(t, ",", ".")
	if t == "" || t == "." {
		return 0, fmt.Errorf("tmaitools: no number")
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, fmt.Errorf("tmaitools: %q is not a number above zero", text)
	}
	return v, nil
}

// numEcho 把一个数原样写回输入框：FormatFloat 的最短可回环形态，不多补零也不截位，
// 所以「3.30」这类草稿在数没变时不会被这一件改写。
func numEcho(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// ledOhms 是那道欧姆定律：电阻吃掉供电与灯压之差，阻值由目标电流定。
//
// 供电不高于灯压时报错而不是给一个负数：那时候要改的是电路（少串几只、换一个供电），
// 不是让工具替人算出一个买不到的电阻。三个数一律要正的——0 V 压降意味着那一格填错了
// 或者压根没有灯，而纯限流不是这一件事（与 parseNum 同一口径，谁都不用再补一句「0 除外」）。
func ledOhms(supply, forward, milli float64) (float64, error) {
	switch {
	case !aboveZero(supply), !aboveZero(forward), !aboveZero(milli):
		return 0, fmt.Errorf("tmaitools: supply, LED drop and current must each be above zero")
	case supply <= forward:
		return 0, fmt.Errorf("tmaitools: supply is not above the LED drop")
	}
	return (supply - forward) / (milli * 1e-3), nil
}

// aboveZero 认「能进那条算式的数」：0 与负数既不是电压也不是电流，NaN 过不了 x > 0，
// 而 +Inf 过得去却算不出任何买得到的电阻——三样都挡。输入框那一路 parseNum 已经把
// NaN 与 Inf 拒在外面，这一条挡的是宿主自己塞进来的数。
func aboveZero(v float64) bool { return v > 0 && !math.IsInf(v, 0) }

// twoText 写成最多两位小数并把末尾的零削掉：万用表读不出第六位，
// 多写的那几位会让人以为那颗标准电阻真能凑出目标电流。
//
// 先按小数点收口再削零：只对 "2.00" 削一个零会得到 "2.0"，看着像是量出来的。
func twoText(v float64) string {
	t := strings.TrimRight(strconv.FormatFloat(v, 'f', 2, 64), "0")
	return strings.TrimSuffix(t, ".")
}

// siText 按 SI 前缀把一个数写成带单位的字，让尾数落在 1 到 1000 之间。
//
// 只用这几件会用到的那几档（p、n、µ、m、原值、k、M、G）：阻值另有一套带 Ω 的写法，走 ohmText，
// 两处共用一个函数反而会把「470 mΩ」与「470 mA」这种同形不同义的字混到一起。G 与 n 两档是
// RC 那件要的——1 kΩ 配 0.1 pF 的拐角是 1.6 GHz，缺了 G 会印成「1591.55 MHz」；而 10 kΩ 配
// 10 pF 的时间常数是 100 ns，缺了 n 就只剩「0 s」，那说的是没接电容。
//
// 负号先摘掉再挑档：4-20 mA 那件读到反向电流时该写「-1 V」，而按大小挑档会把负数一路落到
// 末行、报成「0 V」——那说的是取样电阻上没电压，与「读到的是负数」完全两件事。
func siText(v float64, unit string) string {
	if v < 0 {
		return "-" + siText(-v, unit)
	}
	switch {
	case v >= 1e9:
		return twoText(v/1e9) + " G" + unit
	case v >= 1e6:
		return twoText(v/1e6) + " M" + unit
	case v >= 1e3:
		return twoText(v/1e3) + " k" + unit
	case v >= 1:
		return twoText(v) + " " + unit
	case v >= 1e-3:
		return twoText(v*1e3) + " m" + unit
	case v >= 1e-6:
		return twoText(v*1e6) + " µ" + unit
	case v >= 1e-9:
		return twoText(v*1e9) + " n" + unit
	case v > 0:
		return twoText(v*1e12) + " p" + unit
	}
	return "0 " + unit
}

// LedToolOptions 是限流电阻那一件的说法位。
type LedToolOptions struct {
	// Supply、Forward 与 Current 是三格输入的标题（单位写在这三个标题里，框里只放数字）。
	// Series 是档位那一排的名字，E6/E12/E24 是三颗钮的脸——那是标准号，宿主一般不译。
	Supply, Forward, Current, Series, E6, E12, E24 string
	// Needed 是要买的那个阻值，Standard 是档位里取到的那颗，Actual 是装上之后的电流，
	// Power 是它要扛的功耗。四行都是现算的读数。
	Needed, Standard, Actual, Power string
	// Copy 是每行末尾那颗钮的字。两句报错各指一处：Bad 是「这格读不出一个正数」，
	// Low 是「读得出来，但供电没高过灯压」——前者改框里的字，后者改电路。
	Copy, Bad, Low string
	// Hint 是那句「往上取，灯暗些但活得久」的交代，整句由宿主给，留空就不画。
	Hint string
}

// LedTool 按供电、灯压与目标电流算限流电阻，并在所选的 E 档里取一颗买得到的标准值。
//
// 三格输入与档位都归宿主：那是人手边那一串灯的参数，换一页也该还在。四行读数全是现算的，
// 不写回任何一格——把「220 Ω」塞回目标电流那格是最蠢的一种自动纠正。
//
// 「实际」与「功耗」都按取到的那颗标准电阻算，不按目标电流：目标 20 mA 装上 E24 的 270 Ω
// 可能只剩 18.5 mA，而选封装要的是那 18.5 mA 的功耗，不是想象中的那一份。
func LedTool(label string, supply, forward, current *float64, series *int, o LedToolOptions) ui.Element {
	if label == "" || supply == nil || forward == nil || current == nil || series == nil {
		panic(fmt.Sprintf("tmaitools: LedTool %q needs a label and four bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Supply, "Supply (V)")
	word(&o.Forward, "LED drop (V)")
	word(&o.Current, "Target (mA)")
	word(&o.Series, "Series")
	word(&o.E6, "E6")
	word(&o.E12, "E12")
	word(&o.E24, "E24")
	word(&o.Needed, "Needed")
	word(&o.Standard, "Standard")
	word(&o.Actual, "Actual")
	word(&o.Power, "Power")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number above zero")
	word(&o.Low, "supply is not above the LED drop")

	*series = ledSeriesClamp(*series)
	sup := kit.MirrorPtr(supply)
	drop := kit.MirrorPtr(forward)
	mil := kit.MirrorPtr(current)
	sel := kit.MirrorPtr(series)
	// 三格草稿是本件自己的态：那是「正在打的那串字」，不该在每敲一个字时都写回宿主。
	supT := ui.NewSignal(numEcho(*supply))
	dropT := ui.NewSignal(numEcho(*forward))
	milT := ui.NewSignal(numEcho(*current))
	bad := ui.NewSignal("")

	// typeIn 是那一格唯一的写回口：认得出一个数才写宿主，认不出只报一句，
	// 把人刚敲到一半的那串字留着——清掉它等于不许人继续打。
	typeIn := func(draft *ui.Signal[string], num *ui.Signal[float64]) func() {
		return func() {
			bad.Set(ledComplain(supT.Peek(), dropT.Peek(), milT.Peek(), o))
			if v, err := parseNum(draft.Peek()); err == nil {
				num.Set(v)
			}
		}
	}
	// 宿主在别处改了数才重写那一格：框里那串字若已经指的不是这个数，说明它是从别处来的；
	// 若本来就是同一个数，就不许动它——「3,」被改写成「3」会丢掉那位小数点。
	hostIn := func(draft *ui.Signal[string], num *ui.Signal[float64]) func(v, _ float64) {
		return func(v, _ float64) {
			if got, err := parseNum(draft.Peek()); err != nil || got != v {
				draft.Set(numEcho(v))
			}
			bad.Set(ledComplain(supT.Peek(), dropT.Peek(), milT.Peek(), o))
		}
	}
	ui.Watch(sup.Get, hostIn(supT, sup))
	ui.Watch(drop.Get, hostIn(dropT, drop))
	ui.Watch(mil.Get, hostIn(milT, mil))

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Supply, func() { fieldText(supT, o.Supply).OnChange(typeIn(supT, sup)) })
			face(o.Forward, func() { fieldText(dropT, o.Forward).OnChange(typeIn(dropT, drop)) })
			face(o.Current, func() { fieldText(milT, o.Current).OnChange(typeIn(milT, mil)) })
			face(o.Series, func() {
				picker("tmaitools-led-series", []string{o.E6, o.E12, o.E24},
					[]int{6, 12, 24}, sel, func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 算不出来就四行一起撤掉：留三行空值比不留更让人以为工具坏了（与压缩 BCD 那件
			// 同一条口径）。档位在这里必须 Get——换档要重算标准值那一行与实际电流。
			ui.Show(func() bool { _, err := ledOhms(sup.Get(), drop.Get(), mil.Get()); return err == nil }, func() {
				// 取到的那颗电阻要算三遍（标准值、实际电流、功耗），但它不是跨帧的态：
				// 存成变量会在装配那一轮冻住，包成闭包才每行都从四个信号现问。
				std := func() float64 { return ledStd(sup.Get(), drop.Get(), mil.Get(), sel.Get()) }
				readout(o.Needed, func() string {
					v, _ := ledOhms(sup.Get(), drop.Get(), mil.Get())
					return ohmText(v)
				}, o.Copy)
				readout(o.Standard, func() string { return ohmText(std()) }, o.Copy)
				readout(o.Actual, func() string { return siText(ledMilli(sup.Get(), drop.Get(), std())*1e-3, "A") }, o.Copy)
				readout(o.Power, func() string { return siText(ledWatt(sup.Get(), drop.Get(), std()), "W") }, o.Copy)
			})
		})
	})
	return root
}

// ledStd 是取到的那颗标准电阻：先算该要多少，再到所选档位里往上取一颗。
//
// 算不出来的时候（供电没高过灯压）回 0，调用方都在 ui.Show 那一段里，不会拿它去除。
func ledStd(supply, forward, milli float64, series int) float64 {
	v, err := ledOhms(supply, forward, milli)
	if err != nil {
		return 0
	}
	return ledUp(ledTable(ledSeriesClamp(series)), v)
}

// ledMilli 与 ledWatt 都按那颗买得到的标准电阻算，不按目标电流：选封装要的是它真会发出来的
// 那点儿热，而「实际电流」那一行正是让人看清往上取少了多少。
func ledMilli(supply, forward, std float64) float64 {
	if std <= 0 {
		return 0
	}
	return (supply - forward) / std * 1e3
}

// ledWatt 是那颗电阻要扛的功率：P = U×I，U 是它吃掉的那一份电压。
func ledWatt(supply, forward, std float64) float64 {
	if std <= 0 {
		return 0
	}
	i := ledMilli(supply, forward, std) * 1e-3
	return (supply - forward) * i
}

// ledComplain 把三格草稿换成宿主给的两句话之一：先问读不读得出数，再问供电够不够。
//
// 顺序是有讲究的——「3,3」那串还没打完时供电可能读成 0，这时候说「供电没高过灯压」是把人
// 往电路那边支走，而该说的只有「这格读不出数」。空草稿不算错：那只是一格还没打字。
func ledComplain(supply, forward, current string, o LedToolOptions) string {
	nums := make([]float64, 0, 3)
	for _, text := range [3]string{supply, forward, current} {
		if strings.TrimSpace(text) == "" {
			return ""
		}
		v, err := parseNum(text)
		if err != nil {
			return o.Bad
		}
		nums = append(nums, v)
	}
	// 到这里三格都读得出正数了，只剩那一种要改电路的情形：供电没高过灯压。
	// 分成两句说是必要的——Bad 让人去改框里的字，Low 让人去改那串灯。
	if nums[0] <= nums[1] {
		return o.Low
	}
	return ""
}
