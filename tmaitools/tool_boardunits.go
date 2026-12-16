package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 板子上同一段距离有五种名字：画到一半问 0.38 mm 是几密耳、拿到制板厂回话说「最小 4 mil」
// 时又得折回毫米，这两次换算都发生在鼠标与键盘之间，不该占人一次计算器。
//
// 因此那一格吃「数字加单位」的写法，五种单位各读一行。oz 混在其中是有道理的：制板厂说
// 「1 oz 铜」时指的是 35 µm 厚的一层，它是这段距离在工艺里的名字，而不是另一种量。

// boardUnits 是那几种后缀，顺序即优先级：inch 必须排在 in 之前，否则「0.1inches」会被
// 截成「che」。mil 等于千分之一英寸，所以 1000 那个数与 inch 那行共用一个换算。
var boardUnits = []struct {
	suffix string
	mil    float64
}{
	{"mil", 1},
	{"thou", 1},
	{"mm", 1 / 0.0254},
	{"um", 1 / 25.4},
	{"oz", 1.37},
	{"inch", 1000},
	{"in", 1000},
}

// boardUnitOf 从尾巴上摘下一个单位，返回剩下的那串数字与该单位的密耳系数。
func boardUnitOf(t string) (head string, f float64, ok bool) {
	for _, u := range boardUnits {
		if strings.HasSuffix(t, u.suffix) {
			return strings.TrimSuffix(t, u.suffix), u.mil, true
		}
	}
	return "", 1, false
}

// boardMil 把「15mil」「0.38 mm」「2oz」这样的字读成密耳，不带后缀就按密耳算——
// 那是这一格里最常敲的那一种，也是 IPC 表自己的单位。
//
// 后缀之后剩下的那串交 parseNum，于是「15x」落进报错而不是被截成「15」：这一件报的是
// 能画多宽、能量多厚，把打了一半的字读成一个正经数比说「读不出」危险。
func boardMil(text string) (float64, error) {
	t := strings.Join(strings.Fields(text), "")
	t = strings.ToLower(strings.ReplaceAll(t, "µ", "u"))
	t = strings.ReplaceAll(t, ",", ".")
	// 复数只是英文里多出来的一两个字母：原样比一次，比不到再砍掉 s 或 es 比一次。
	// 只砍 s 会把「0.1inches」留在「inche」上——那不是单位，于是它读不出而不是读成英寸。
	for _, cut := range []string{"", "s", "es"} {
		head, f, ok := boardUnitOf(strings.TrimSuffix(t, cut))
		if !ok {
			continue
		}
		if head == "" {
			return 0, fmt.Errorf("tmaitools: %q is not a length", text)
		}
		v, err := parseNum(head)
		if err != nil {
			return 0, err
		}
		return v * f, nil
	}
	v, err := parseNum(t)
	if err != nil {
		return 0, fmt.Errorf("tmaitools: %q is not a length", text)
	}
	return v, nil
}

// boardText 把一个长度写成读数里的字：不小于 1 的走三位小数并削掉抹平的零，更小的走四位
// 有效数字——0.0149606 in 写成「0.00」等于没报，而 381 µm 写成「381.00」像是量出来的。
func boardText(v float64) string {
	if v >= 1 {
		return trimUnit(v)
	}
	return strconv.FormatFloat(v, 'g', 4, 64)
}

// boardComplain 把那一格草稿换成宿主那一句。空着不算错：那是还没开始打字。
func boardComplain(text string, bad string) string {
	if blank(text) {
		return ""
	}
	if _, err := boardMil(text); err != nil {
		return bad
	}
	return ""
}

// BoardUnitsToolOptions 是板上单位那一件的说法位。
type BoardUnitsToolOptions struct {
	// Input 是那一格的标题，五「In」行是同一长度的五种名字。
	Input, Mil, MM, UM, Inch, Oz string
	// Copy 是每行末尾那颗钮的字，Bad 是「这一串读不成一个长度」。
	Copy, Bad string
	// Hint 是那句「oz 是 35 µm 一层铜」的交代，整句由宿主给，留空就不画。
	Hint string
}

// BoardUnitsTool 把一个板上长度摊成密耳、毫米、微米、英寸与铜厚 oz 五种读法。
//
// 那一串字归宿主：单位是人与制板厂之间来回递的那一句，换成另一种就丢了上下文。五行读数
// 全是现算的，也不把规范形态塞回框里——框里写着「0.38」时把它改成「14.9606」是把人
// 已经决定好的那一位数抹掉。
func BoardUnitsTool(label string, text *string, o BoardUnitsToolOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("tmaitools: BoardUnitsTool %q needs a label and a bound pointer", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Length (mil, mm, µm, in or oz)")
	word(&o.Mil, "In mil")
	word(&o.MM, "In millimetres")
	word(&o.UM, "In micrometres")
	word(&o.Inch, "In inches")
	word(&o.Oz, "In copper ounces")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a length (15mil, 0.38mm, 2oz)")

	src := kit.MirrorPtr(text)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	ui.Watch(src.Get, func(v, _ string) { bad.Set(boardComplain(v, o.Bad)) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() { fieldText(src, o.Input) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 读不出长度就五行一起撤：留一行「0」比不留更让人以为那一格填对了。
			ui.Show(func() bool { _, err := boardMil(src.Get()); return err == nil }, func() {
				// 密耳要算五遍（四行换算加它自己），包成闭包才每行现问信号——
				// 存成变量会在装配那一轮冻住，与分压那件同一口径。
				mil := func() float64 { got, _ := boardMil(src.Get()); return got }
				readout(o.Mil, func() string { return boardText(mil()) }, o.Copy)
				readout(o.MM, func() string { return boardText(mil() * 0.0254) }, o.Copy)
				readout(o.UM, func() string { return boardText(mil() * 25.4) }, o.Copy)
				readout(o.Inch, func() string { return boardText(mil() / 1000) }, o.Copy)
				readout(o.Oz, func() string { return boardText(mil() / 1.37) }, o.Copy)
			})
		})
	})
	return root
}
