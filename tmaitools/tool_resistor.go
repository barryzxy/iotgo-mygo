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

// 这一件摆的是 IEC 60062 的色环：数字、倍率、容差三段共用同一张颜色表，读的是同一个数。
//
// 颜色在这里是数据不是装饰——棕环永远是 #8B4513，与用户选的深浅色无关，所以这张表是
// 「不要硬编码色值」那条规矩的例外（与强调色表同样写死在件里）。每道环下面另写一个字，
// 认不出颜色的人靠那一个字照样读数，色环只是给他加快读速。

// resInk 把表里那串十六进制收成一个颜色。写错是本件的编程错误，装不上色环才是，
// 所以它在包初始化时就炸，而不是让人对着一道无色环猜。
func resInk(hex string) s.Color {
	c, err := s.ParseHex(hex)
	if err != nil {
		panic(fmt.Sprintf("tmaitools: bad ring colour %q", hex))
	}
	return c
}

// resDigits 按 IEC 60062 排零到九那十道环，下标即那道环表示的数字。
var resDigits = []s.Color{
	resInk("#000000"), // 黑
	resInk("#8B4513"), // 棕
	resInk("#D32F2F"), // 红
	resInk("#EF6C00"), // 橙
	resInk("#FDD835"), // 黄
	resInk("#2E7D32"), // 绿
	resInk("#1565C0"), // 蓝
	resInk("#6A1B9A"), // 紫
	resInk("#9E9E9E"), // 灰
	resInk("#FFFFFF"), // 白
}

// resGold 与 resSilver 是只有倍率与容差才用得上的那两道：×0.1、×0.01，以及 ±5%。
var (
	resGold   = resInk("#B18A4E")
	resSilver = resInk("#C0C0C0")
)

// resBand 是画上去的那一道环：text 是环下面写的字，ink 是环的本色。
type resBand struct {
	text string
	ink  s.Color
}

// resUnit 认那一个字母位该乘多少，字母表只写在这里一遍——「后面不能再有字母」那条
// 判据也是问它，免得将来加一档时改了这张表却漏了那串字符。
//
// u 是 µ 的 ASCII 写法：本件自己就把 4.7e-4 写成「470 µΩ」，读不回来等于面板不许人
// 抄自己刚读到的那一行。大小写在这里有别——m 是千分之一、M 是百万，与单位制同一条规矩。
func resUnit(b byte) (float64, bool) {
	switch b {
	case 'r', 'R':
		return 1, true
	case 'k', 'K':
		return 1e3, true
	case 'm':
		return 1e-3, true
	case 'M':
		return 1e6, true
	case 'g', 'G':
		return 1e9, true
	case 'u':
		return 1e-6, true
	}
	return 0, false
}

// parseOhms 读一个电阻值的写法，认 IEC 60062 的字母位与末尾单位两种。
//
// 字母站在小数点该站的地方：4R7 是 4.7、4K7 是 4700、0M5 是 0.5 兆欧而 0m5 是 0.5 毫欧
// （分流器上天天写后一种）。所以 0m5 与 0M5 是两个数——这一条最容易记错，故 Hint 那句话
// 由宿主写给用户看。末尾单独一个字母是单位而不是小数点：10K 是 10000、10R 是 10。
//
// 认不出来就报错而不是猜量级：一个把「4k7」读成 4.7 的面板，给出的色环看着完全正经，
// 焊上去才知道阻值差了三个数量级。
func parseOhms(text string) (float64, error) {
	t := strings.Join(strings.Fields(text), "")
	// 逗号按小数点收：抄自欧洲图纸的「4,7」与手敲的「4.7」该落在同一道环上。
	t = strings.ReplaceAll(t, ",", ".")
	t = strings.ReplaceAll(t, "µ", "u")
	for _, unit := range []string{"Ω", "ohm", "Ohm"} {
		t = strings.TrimSuffix(t, unit)
	}
	if t == "" {
		return 0, fmt.Errorf("tmaitools: empty resistance")
	}
	// 逐字节扫是够的：认得的字母全是单字节的，而 µ 在上头已经被换成 u——Ω 多出来的那
	// 两个字节没有落在表里的伙伴，不会被当成字母位。
	at := -1
	for i := 0; i < len(t); i++ {
		if _, ok := resUnit(t[i]); ok {
			at = i
			break
		}
	}
	if at < 0 {
		return numOhms(t, text)
	}
	// 两个字母位（4K7R）说不清谁乘谁，直接拒了比按先后硬算诚实。
	for i := at + 1; i < len(t); i++ {
		if _, ok := resUnit(t[i]); ok {
			return 0, fmt.Errorf("tmaitools: %q has two unit letters", text)
		}
	}
	f, _ := resUnit(t[at])
	if at == len(t)-1 {
		if at == 0 {
			return 0, fmt.Errorf("tmaitools: %q has no number", text)
		}
		v, err := numOhms(t[:at], text)
		if err != nil {
			return 0, err
		}
		return v * f, nil
	}
	head, tail := t[:at], t[at+1:]
	if strings.Contains(head, ".") {
		return 0, fmt.Errorf("tmaitools: %q has two decimal points", text)
	}
	v, err := numOhms(head+"."+tail, text)
	if err != nil {
		return 0, err
	}
	return v * f, nil
}

// numOhms 收那一串已经剥掉单位的纯数字，并挡住三样东西：NaN 与 Inf 能过 ParseFloat，
// 却会顺着 Log10 变成一道不存在的环；零与负数压根不是电阻值，摆不出色环，在这里就拒掉
// 比让下面每一处都补一句「且大于零」诚实。
func numOhms(t, text string) (float64, error) {
	if t == "" || t == "." {
		return 0, fmt.Errorf("tmaitools: %q has no number", text)
	}
	v, err := strconv.ParseFloat(t, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v <= 0 {
		return 0, fmt.Errorf("tmaitools: %q is not a resistance", text)
	}
	return v, nil
}

// ohmText 把一个阻值写成带单位的字，量级由大小定，末尾多余的零削掉。
//
// 用的是同一条字母表：4700 写「4.7 kΩ」而不是「4700 Ω」，因为人会照那串字去翻色环表。
func ohmText(v float64) string {
	switch {
	case v >= 1e9:
		return trimUnit(v/1e9) + " GΩ"
	case v >= 1e6:
		return trimUnit(v/1e6) + " MΩ"
	case v >= 1e3:
		return trimUnit(v/1e3) + " kΩ"
	case v >= 1:
		return trimUnit(v) + " Ω"
	case v >= 1e-3:
		return trimUnit(v*1e3) + " mΩ"
	case v > 0:
		return trimUnit(v*1e6) + " µΩ"
	}
	return "0 Ω"
}

// trimUnit 留三位小数并把抹平的零削掉：4.700 kΩ 该写 4.7 kΩ。
func trimUnit(v float64) string {
	t := strconv.FormatFloat(v, 'f', 3, 64)
	return strings.TrimSuffix(strings.TrimRight(t, "0"), ".")
}

// resistorBands 把阻值摊成一排环，并回给用户一个数：那几道环真正表示的阻值。
//
// 环数决定几位有效数字（四环两位、五环三位），先收拢到那几位再落倍率——996 Ω 在四环下
// 是 1 kΩ，收完位数进了一位，指数得跟着挪一格。倍率是十的幂，指数从 -2（银）到 9（白），
// 越界就报错：那时候该换的是环数或者一个更合适的量级，而不是让工具替你偷偷移小数点。
//
// 容差按环数取经典那一档：四环 ±5%（金）、五环 ±1%（棕）。精密电阻另有 ±0.1% 之类，
// 那是把第五道环让给容差之后的事，本件不替人挑——挑错容差等于挑错一批料。
func resistorBands(v float64, rings int) (float64, []resBand, error) {
	rings = resRingsClamp(rings)
	if v <= 0 {
		return 0, nil, fmt.Errorf("tmaitools: resistance must be above zero")
	}
	sig := 2
	if rings == 5 {
		sig = 3
	}
	exp := math.Floor(math.Log10(v)) - float64(sig-1)
	digits := math.Round(v / math.Pow(10, exp))
	if digits >= math.Pow(10, float64(sig)) {
		digits /= 10
		exp++
	}
	if exp < -2 || exp > 9 {
		return 0, nil, fmt.Errorf("tmaitools: %s does not fit %d rings", ohmText(v), rings)
	}
	out := make([]resBand, 0, rings)
	for i := 0; i < sig; i++ {
		d := int(digits) / int(math.Pow(10, float64(sig-1-i))) % 10
		out = append(out, resBand{strconv.Itoa(d), resDigits[d]})
	}
	coded := digits * math.Pow(10, exp)
	if exp < 0 {
		ink, mark := resGold, "0.1"
		if exp == -2 {
			ink, mark = resSilver, "0.01"
		}
		out = append(out, resBand{mark, ink})
	} else {
		out = append(out, resBand{resMulText(int(exp)), resDigits[int(exp)%10]})
	}
	if rings == 4 {
		out = append(out, resBand{"±5%", resGold})
	} else {
		out = append(out, resBand{"±1%", resDigits[1]})
	}
	return coded, out, nil
}

// resMulText 是倍率环下面那几个字：×1、×10、×100，再往上借同一张字母表缩写。
//
// 环下面那一行只有约两枚字符的宽度可占，「×1000000」会把下一道环的字盖掉。
// 0 到 2 档不必单列：那时 resBig[0] 是空串，同一个式子就写出 ×1、×10、×100。
func resMulText(exp int) string {
	return "×1" + resZeros(exp%3) + resBig[exp/3]
}

// resZeros 把幂次的余数摊成几个零（0 个就是空串）。
func resZeros(mod int) string { return strings.Repeat("0", mod) }

// resBig 是商的那一半：10 的三次、六次、九次幂写作 k、M、G。
var resBig = []string{"", "k", "M", "G"}

// resRingsClamp 把宿主的环数收成 4 或 5，越界退四环——零值该说的那句话。
func resRingsClamp(n int) int {
	if n == 5 {
		return 5
	}
	return 4
}

// resTolerance 是那档环数的容差字，与 resistorBands 末那道环取自同一条规矩。
func resTolerance(rings int) string {
	if resRingsClamp(rings) == 5 {
		return "±1%"
	}
	return "±5%"
}

// resRange 把容差摊成一段区间：±5% 的 4.7 kΩ，万用表上读到的就该落在这两头之间。
//
// 区间是从那几道环表示的数（coded）算的，不是从人敲进去的那一个：四环摆不出 4.73，
// 报一个含 4.73 的区间就是把没算的账算给了用户。
func resRange(v float64, rings int) string {
	f := 0.05
	if resRingsClamp(rings) == 5 {
		f = 0.01
	}
	return ohmText(v*(1-f)) + " – " + ohmText(v*(1+f))
}

// ResistorToolOptions 是色环那一件的说法位。
type ResistorToolOptions struct {
	// Input 是输入框的标题；Rings 两用——既是环数那一排的小标题，也是每道环无障碍名的开头。
	Input, Rings string
	// Four 与 Five 是两档环数钮的脸。
	Four, Five string
	// Value 是阻值那行读数的标签，Tolerance 与 Range 分别是容差与它摊成的区间。
	Value, Tolerance, Range string
	// Copy 是每行末尾那颗钮的字。报错分三处：Bad 是「这串读不出数」，
	// Small 与 Big 是「读得出，但这个量级装不进这几道环」——换环数是唯一的解法，
	// 合成一句人就只会去改那个数。
	Copy, Bad, Small, Big string
	// Hint 是那句「字母站在小数点上，m 与 M 分毫兆」的交代，整句由宿主给，留空就不画。
	Hint string
}

// ResistorTool 把一个阻值摆成一排色环，并给出容差与它摊成的区间。
//
// value 归宿主，存的是欧姆数；框里那串草稿是本件自己的态，只在认得出一个数时才写回宿主
// ——打到「4k」还差着后半截时不该把上一道环冲掉，与色值那件同一条口径。环数也归宿主：
// 它是人的偏好（手上是四环还是五环的料），不是算出来的。
//
// 三行读数报的都是那几道环真能表示的数，而不是人敲进去的那一个：四环上摆出 4.7 kΩ 的环，
// 下面却写着 4.73 kΩ，人就照 4.73 去订货了。
func ResistorTool(label string, value *float64, rings *int, o ResistorToolOptions) ui.Element {
	if label == "" || value == nil || rings == nil {
		panic(fmt.Sprintf("tmaitools: ResistorTool %q needs a label and both bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Resistance")
	word(&o.Rings, "Rings")
	word(&o.Four, "4 rings")
	word(&o.Five, "5 rings")
	word(&o.Value, "Value")
	word(&o.Tolerance, "Tolerance")
	word(&o.Range, "Range")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a resistance (4.7k, 4k7, 10R)")
	word(&o.Small, "too small for these rings")
	word(&o.Big, "too big for these rings")

	*rings = resRingsClamp(*rings)
	ohm := kit.MirrorPtr(value)
	sel := kit.MirrorPtr(rings)
	text := ui.NewSignal(ohmText(*value))
	bad := ui.NewSignal("")
	// live 只为「两路里有一路变了，那一排环重装一次」而存在：环与三行读数都得跟着环数走，
	// 而 DynamicOn 只认一颗信号，把两路并到这一颗上比让环自己猜谁动过干净。
	live := ui.NewSignal(0)
	ui.Watch(ohm.Get, func(v, _ float64) {
		text.Set(ohmText(v))
		// 报错按数而不是按框里那串字问：宿主在别处改了值，框会被上面这条重写，
		// 但那一路没有 OnChange 经过，不在这儿问就没人替它说「装不进」。
		bad.Set(resComplainValue(v, sel.Peek(), o))
		live.Set(live.Peek() + 1)
	})
	ui.Watch(sel.Get, func(_, _ int) {
		bad.Set(resComplain(text.Peek(), sel.Peek(), o))
		live.Set(live.Peek() + 1)
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() {
				in := fieldText(text, o.Input)
				in.OnChange(func() {
					bad.Set(resComplain(text.Peek(), sel.Peek(), o))
					v, err := parseOhms(text.Peek())
					if err != nil {
						return
					}
					// 只写回宿主那一份数：上面那条 Watch 会把规范形态的字放回框里，
					// 于是「4,7K」落回「4.7 kΩ」，读数与复制用的是同一个数。
					ohm.Set(v)
				})
			})
			face(o.Rings, func() {
				picker("tmaitools-resistor-rings", []string{o.Four, o.Five},
					[]int{4, 5}, sel, func(n int) { sel.Set(n) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 装不进这几道环时整排撤掉而不是画几道错的：色环是这件的正文，摆错颜色比不摆
			// 更坑——人照它拣料。上面那句红字已经把「为什么没有」说清了。
			// 这一排重画由 live 驱动（上面两条 Watch 在阻值与环数任一路变动时都会拨它），
			// 所以这里只取当前的数而不必再订阅一次：DynamicOn 的 body 里 Get 到的那颗
			// 不会跟到下一轮，订阅是白订的，还会让人以为换档靠的是 sel。
			ui.DynamicOn(live.Get, func(int) {
				if _, bs, err := resistorBands(ohm.Peek(), sel.Peek()); err == nil {
					resRingRow(o, bs)
				}
			})
			ui.Show(func() bool { _, _, err := resistorBands(ohm.Get(), sel.Get()); return err == nil }, func() {
				readout(o.Value, func() string {
					coded, _, _ := resistorBands(ohm.Get(), sel.Get())
					return ohmText(coded)
				}, o.Copy)
				readout(o.Tolerance, func() string { return resTolerance(sel.Get()) }, o.Copy)
				readout(o.Range, func() string {
					coded, _, _ := resistorBands(ohm.Get(), sel.Get())
					return resRange(coded, sel.Get())
				}, o.Copy)
			})
		})
	})
	return root
}

// resRingRow 是那一排色条：一道竖着的环，下面写着它的字。
//
// 字放在环下面而不是叠在环上，是为了让浅色主题里的白带与深色主题里的黑带同样读得清——
// 叠字就得为每道环挑一次墨色，那比这一排环本身还容易错。
func resRingRow(o ResistorToolOptions, bs []resBand) {
	t := ui.Untrack(ui.Current().Theme)
	ui.Row().Key("tmaitools-resistor-bands").Style(s.Gap(t.Space(1.5)), s.Align(s.Start)).Children(func() {
		for i, b := range bs {
			// 环上只有颜色，所以每道环的名字得是「第几道 + 那个字」：读屏念不出一种颜色，
			// 而念得出「Rings 3 ×100」（图标规范 A 档那条）。
			name := fmt.Sprintf("%s %d %s", o.Rings, i+1, b.text)
			ui.Column().Key(name).Label(name).Tooltip(name).
				Style(s.Shrink(0), s.Gap(t.Space(0.5)), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(t.Space(3)), s.Height(t.Space(9)), s.Shrink(0),
					s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Background(b.ink))
				ui.Text(b.text).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.SingleLine(true))
			})
		}
	})
}

// resComplain 把框里那串字换成宿主给的三句话之一，判据全在 resComplainValue 那一份上。
//
// 空串是「这串没问题」，还没打字的空框也算没问题——给一格空框挂红字会让人以为工具坏了。
func resComplain(text string, rings int, o ResistorToolOptions) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	v, err := parseOhms(text)
	if err != nil {
		return o.Bad
	}
	return resComplainValue(v, rings, o)
}

// resComplainValue 问的是「这个数装不进这几道环吗」，大小不够分两句：换环数是唯一的解法，
// 合成一句人就只会去改那个数。宿主自己把一个 1e12 塞进来时走的是这一句而不是上面那条——
// 只钉住打字那一路，屏上就会静悄悄少一排环，人不知道少了什么。
//
// 零与负数报的是「读不出数」而不是「装不进」：0 Ω 没有色环，换环数也救不了它。宿主忘了
// 给初值（var ohm float64 就是 0）时，屏上那一格写着的正是「0 Ω」，一句红字比一排空白诚实。
func resComplainValue(v float64, rings int, o ResistorToolOptions) string {
	if v <= 0 {
		return o.Bad
	}
	if _, _, err := resistorBands(v, rings); err != nil {
		if v < 1 {
			return o.Small
		}
		return o.Big
	}
	return ""
}
