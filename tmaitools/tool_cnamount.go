package tmaitools

// 数字转中文大写：一件把数写成「壹佰贰拾叁元肆角伍分」那种大写金额，
// 顺带把同样的字逐位写成「壹贰叁点肆伍」给编号、电话那类场合用。
//
// 这一件与进制、CRC 那些件不同：输出的那串字本来就是中文，不是界面文案，
// 所以它不过宿主的译法钩子（口径同 ASCII、IEEE 754 那些专名）。换成英文界面，
// 要的还是这串「壹贰叁」——票据、合同、发票上写的就是它。界面里的每一句话
// （输入框标题、两行读数的标签、报错句）照旧由 Options 交回宿主。

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cnNumeral 是那十个大写数字，下标即数值。
var cnNumeral = [10]rune{'零', '壹', '贰', '叁', '肆', '伍', '陆', '柒', '捌', '玖'}

// cnTiny 是节内从右数第二起的位置字，下标 0 是个位——个位不写单位，所以那格是空串
// 而不是 rune(0)：往串里写一个 NUL 会让复制出去的那份带上看不见字符。
var cnTiny = [4]string{"", "拾", "佰", "仟"}

// cnBig 是每节的大单位，下标是节序（从低位起每四位一节）。
//
// 只排到「亿」，因为本件把整数部分封顶在十二位（见 cnMaxDigits）：再往上「万亿」与
// 「亿亿」两种读法开始分岔，而票据上不会出现那么大的数，宁可报错也不替人猜一种。
var cnBig = [3]string{"", "万", "亿"}

// cnMaxDigits 是整数部分允许的最多位数，与 cnBig 的长度对上。
const cnMaxDigits = 12

// cnGroup 把一节（一到四位数字）写成大写，丢掉前导零、把节内的连零收成一颗。
//
// 节尾的零不写：「1200」是壹仟贰佰而不是壹仟贰佰零零。节中的零要写且只写一颗：
// 「1005」是壹仟零伍。z 是「等下一位非零数出现就补一颗零」的待定标记，
// 它随节清零，跨节的零由 cnInteger 另外补。
func cnGroup(digits string) string {
	var b strings.Builder
	z := false
	for i, r := range digits {
		if r < '0' || r > '9' {
			continue
		}
		pos := len(digits) - 1 - i
		if r == '0' {
			// 只有已经写出过数才谈得上补零：前导零是该缩掉的，不是该念成的。
			z = z || b.Len() > 0
			continue
		}
		if z {
			b.WriteRune(cnNumeral[0])
			z = false
		}
		b.WriteRune(cnNumeral[r-'0'])
		if pos < len(cnTiny) {
			b.WriteString(cnTiny[pos])
		}
	}
	return b.String()
}

// cnInteger 把一串整数位写成大写读法，按四位一节挂上「万」「亿」。
//
// 跨节的零是最容易写错的一处，规则是「这一节开头有零，或前面有整节空掉」才补一颗零：
// 100000001 是壹亿零壹（中间那节整节为零），100012345 是壹亿零壹万贰仟叁佰肆拾伍
// （第二节本身以零开头），而 123456789 一节零都不补。空掉的整节连单位也不写：
// 10000 是壹万，不是壹万万。
func cnInteger(digits string) string {
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return string(cnNumeral[0])
	}
	// 从低位补齐到四位的整倍数，好让每节都能按下标直接取大单位。
	padded := strings.Repeat("0", (4-len(digits)%4)%4) + digits
	sections := len(padded) / 4
	var b strings.Builder
	// pending 是「前面空掉了整节，欠读者一颗零」，等下一节真出现数时才还。
	pending := false
	for i := 0; i < sections; i++ {
		sec := padded[i*4 : i*4+4]
		group := cnGroup(sec)
		if group == "" {
			pending = true
			continue
		}
		if b.Len() > 0 && (pending || sec[0] == '0') {
			b.WriteRune(cnNumeral[0])
		}
		pending = false
		b.WriteString(group)
		b.WriteString(cnBig[sections-1-i])
	}
	return b.String()
}

// incDigits 把一串十进制整数加一，按竖式的进位走。
//
// 只要「加一」这一种运算就够：四舍五入最多让角分从 99 进到 100，
// 那时给元加一。写成整数加法要先把可能十二位的数塞进 int64，
// 而这里是字符串进位，长度上限只由 cnMaxDigits 管一处。
func incDigits(digits string) string {
	b := []byte(digits)
	for i := len(b) - 1; i >= 0; i-- {
		if b[i] != '9' {
			b[i]++
			return string(b)
		}
		b[i] = '0'
	}
	return "1" + string(b)
}

// splitAmount 把一段字读成「符号 + 元 + 分」三样，只在这一处解析。
//
// 容得下千分位与首尾空格（人会从表格里连逗号一起贴过来），小数点前可以省略
// （".5" 就是五角）。角分四舍五入到最接近的一分：第三位是 5 就进，进满一元时
// 给整数部分加一，所以 9.999 是壹拾元整而不是壹拾元玖角玖分。
// 整数位超过 cnMaxDigits 报错而不是截断：把十二位以外的数写成大写，读的人会当成准数。
func splitAmount(text string) (neg bool, yuan string, cents int, err error) {
	t := strings.Join(strings.Fields(text), "")
	// 千分位与中文输入法那个句号小数点都在这一处收掉：先换成 ASCII 的 '.'，
	// 下面才谈得上按字节切分（'。' 是三字节，IndexByte 装不下）。
	t = strings.NewReplacer(",", "", "_", "", "，", "", "。", ".").Replace(t)
	if t == "" {
		return false, "", 0, fmt.Errorf("tmaitools: no digits")
	}
	if t[0] == '-' {
		neg, t = true, t[1:]
	} else if t[0] == '+' {
		t = t[1:]
	}
	ip, fp := t, ""
	if i := strings.IndexByte(t, '.'); i >= 0 {
		ip, fp = t[:i], t[i+1:]
	}
	// 第二个点或是科学计数法（1e5）都直接报错：那一串到底是多少，各人读法不同，
	// 而本件是给单据抄的，宁可答「读不出」也不猜。
	if strings.ContainsAny(ip+fp, ".eE") {
		return false, "", 0, fmt.Errorf("tmaitools: %q is not a plain decimal", text)
	}
	if ip == "" && fp == "" {
		return false, "", 0, fmt.Errorf("tmaitools: no digits")
	}
	for _, r := range ip + fp {
		if r < '0' || r > '9' {
			return false, "", 0, fmt.Errorf("tmaitools: %q is not a number", text)
		}
	}
	// 先缩掉前导零再数位数：人手打的「0000000000001」是壹元，不是超限。
	ip = strings.TrimLeft(ip, "0")
	if len(ip) > cnMaxDigits {
		return false, "", 0, fmt.Errorf("tmaitools: %d digits is past the %d this tool reads", len(ip), cnMaxDigits)
	}
	// 小数位补到三位再看要不要进；更低的位翻不上来（第三位是 4 时后面再多是舍）。
	for len(fp) < 3 {
		fp += "0"
	}
	cents = int(fp[0]-'0')*10 + int(fp[1]-'0')
	if fp[2] >= '5' {
		if cents++; cents == 100 {
			cents, ip = 0, incDigits(ip)
			if len(ip) > cnMaxDigits {
				return false, "", 0, fmt.Errorf("tmaitools: %d digits is past the %d this tool reads", len(ip), cnMaxDigits)
			}
		}
	}
	if ip == "" {
		ip = "0"
	}
	return neg, ip, cents, nil
}

// cnAmount 把一段字写成大写金额，规则按票据上那一套来。
//
// 三处容易写歪的：整元加「整」（壹佰元整）；到角为止也要「整」（壹佰元伍角整）；
// 有分无角要补一颗零（壹佰元零伍分），否则读的人把 05 分听成 5 角。
// 不足一元就不写「零元」：票据上是「伍分」而不是「零元伍分」，
// 全零才是「零元整」。负数在最前头挂一个「负」，零本身不挂（负零没有金额可指）。
func cnAmount(text string) (string, error) {
	neg, yuan, cents, err := splitAmount(text)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	zero := yuan == "" || strings.TrimLeft(yuan, "0") == ""
	if neg && !(zero && cents == 0) {
		b.WriteString("负")
	}
	if !(zero && cents > 0) {
		b.WriteString(cnInteger(yuan))
		b.WriteString("元")
	}
	jiao, fen := cents/10, cents%10
	switch {
	case cents == 0:
		b.WriteString("整")
	case fen == 0:
		b.WriteRune(cnNumeral[jiao])
		b.WriteString("角整")
	case jiao == 0:
		if !zero {
			b.WriteString("零")
		}
		b.WriteRune(cnNumeral[fen])
		b.WriteString("分")
	default:
		b.WriteRune(cnNumeral[jiao])
		b.WriteString("角")
		b.WriteRune(cnNumeral[fen])
		b.WriteString("分")
	}
	return b.String(), nil
}

// cnDigits 把一串字逐位换成大写数字：小数点写成「点」，负号写成「负」，其余原样留着。
//
// 这一档不解析数值，所以「007」还是「零零柒」而不会缩成「柒」——发票号、序列号、电话
// 那类要的就是逐位对照，缩掉一位就对不回格子。也正是因为它不解析，输入框里写着
// 什么都答得出，报错那一行只在金额档出现。
func cnDigits(text string) string {
	var b strings.Builder
	for _, r := range text {
		switch {
		case r >= '0' && r <= '9':
			b.WriteRune(cnNumeral[r-'0'])
		case r == '.' || r == '。':
			b.WriteString("点")
		case r == '-':
			b.WriteString("负")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// CNAmountToolOptions 是数字转大写那一件的说法位。
type CNAmountToolOptions struct {
	// Input 是输入框的标题；Amount 是「大写金额」那行的标签，Digits 是「逐位大写」那行。
	Input, Amount, Digits string
	// Copy 是每行末尾那颗钮的字，Bad 是「这串数读不出来」，Hint 是那句四舍五入的说明。
	Copy, Bad, Hint string
}

// CNAmountTool 把一段数字写成中文大写：一行金额（元角分），一行逐位。
//
// text 归宿主，存的是人敲进去的那串字（而不是一个 float64）：金额要的是精确到分的
// 十进制串，走浮点会把 1.005 变成 1.0049999…，四舍五入到哪位都说不准。
// 两行读数都现算、都不写回宿主——大写串要抄进单据，原话还得留着改。
// 金额那一行在读不出数时空着并挂一句报错（与 URL、CRC 同一条口径），
// 逐位那一行不受影响：它不解析，看见什么就翻什么。
func CNAmountTool(label string, text *string, o CNAmountToolOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("tmaitools: CNAmountTool %q needs a label and a bound text", label))
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	word(&o.Input, "Number")
	word(&o.Amount, "Amount")
	word(&o.Digits, "Digits")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number to read")

	src := kit.MirrorPtr(text)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	ui.Watch(src.Get, func(v, _ string) {
		if _, err := cnAmount(v); err != nil {
			bad.Set(o.Bad)
			return
		}
		bad.Set("")
	})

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
			// 大写金额是一整句，截断就读丢了，所以走 wideReadout；读不出数就留空，
			// 把半串「壹佰贰拾」摆在那儿比留白更容易被当成答案。
			wideReadout(o.Amount, func() string {
				out, err := cnAmount(src.Get())
				if err != nil {
					return ""
				}
				return out
			}, o.Copy)
			wideReadout(o.Digits, func() string { return cnDigits(src.Get()) }, o.Copy)
		})
	})
	return root
}
