package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadixToolOptions 是进制工具的说法位。
type RadixToolOptions struct {
	// Input 是那一格输入框的标题；Choice 是「按哪一进制读」那一排的名字。
	Input, Choice string
	// Binary/Octal/Decimal/Hex 既当读数的标签，也当按钮组那四颗的脸。
	Binary, Octal, Decimal, Hex string
	// Copy 是每行末尾那颗钮的字，Bad 是「这么写解不出来」。
	Copy, Bad string
}

// radixBases 是按钮组那四颗对应的基数，顺序即屏上的顺序。
//
// 十进制排在最前不是因为它最常用，而是因为它是最初那一档：新建一件工具时
// 宿主给的零值基数会退到这里，第一眼看见的就该是它认得的那个数。
var radixBases = []int{10, 16, 2, 8}

// radixOf 把一个数收成那四档之一，认不得的退十进制。
//
// 宿主的 *base 是个 int，它可以是任何东西：这里不 panic，因为「按十进制读」
// 从来不是错的读法，而工具因为这个停下来会让整页工具箱一起没了。
func radixOf(base int) int {
	for _, b := range radixBases {
		if base == b {
			return b
		}
	}
	return 10
}

// spaceEvery 从右往左每 n 个字符留一道缝。
//
// 从右而不是从左：数的末位才是对齐的那一头，从左分组会把最后一段切成短尾，
// 于是「16 位一组」的十六进制每换一次值就换个切法。
func spaceEvery(text string, n int) string {
	if n <= 0 || len(text) <= n {
		return text
	}
	var out strings.Builder
	out.Grow(len(text) + len(text)/n + 1)
	if head := len(text) % n; head > 0 {
		out.WriteString(text[:head])
	}
	for i := len(text) % n; i < len(text); i += n {
		if out.Len() > 0 {
			out.WriteByte(' ')
		}
		out.WriteString(text[i : i+n])
	}
	return out.String()
}

// radixText 把值写成某一基数下的读数，并按书写的习惯分组。
func radixText(v uint64, base int) string {
	switch radixOf(base) {
	case 2:
		return spaceEvery(strconv.FormatUint(v, 2), 4)
	case 8:
		return spaceEvery(strconv.FormatUint(v, 8), 3)
	case 16:
		return spaceEvery(strings.ToUpper(strconv.FormatUint(v, 16)), 4)
	}
	return spaceEvery(strconv.FormatUint(v, 10), 3)
}

// parseRadix 按基数读回一颗无符号整数，认得分组空格与匹配的前缀。
//
// 显示时给它插了空格，读回来就得容得下空格：用户复制自己刚读到的那一行再贴回去，
// 报「不是数字」是最气人的一种失败。前缀也只剥与当前基数相配的那一种——在十六进制
// 档贴 "0xFF" 是习惯，在十进制档贴它就是打错了，后者该报而不是替他猜。
func parseRadix(text string, base int) (uint64, error) {
	t := strings.Join(strings.Fields(text), "")
	b := radixOf(base)
	if len(t) > 2 && t[0] == '0' {
		head := t[1]
		if b == 16 && (head == 'x' || head == 'X') ||
			b == 2 && (head == 'b' || head == 'B') ||
			b == 8 && (head == 'o' || head == 'O') {
			t = t[2:]
		}
	}
	if t == "" {
		return 0, fmt.Errorf("tmaitools: no digits")
	}
	return strconv.ParseUint(t, b, 64)
}

// RadixTool 把一颗整数同时摆成十、十六、二、八四种写法。
//
// value 与 base 都归宿主：前者是要看的那个数，后者是输入框按哪一进制读。件不存
// 副本，所以换页重装之后看见的还是宿主那份。base 给的不是那四档时按十进制读，
// 读数四行则永远把四种写法都摆出来——它们与当前基数无关，切换基数只改输入框。
func RadixTool(label string, value *uint64, base *int, o RadixToolOptions) ui.Element {
	if label == "" || value == nil || base == nil {
		panic(fmt.Sprintf("tmaitools: RadixTool %q needs a label and both bound pointers", label))
	}
	word(&o.Input, "Value")
	word(&o.Choice, "Read as")
	word(&o.Decimal, "Dec")
	word(&o.Hex, "Hex")
	word(&o.Binary, "Bin")
	word(&o.Octal, "Oct")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a whole number in this radix")

	num := kit.MirrorPtr(value)
	radix := kit.MirrorPtr(base)
	// 输入框里的草稿是页面态：它是「正在打的那串字」，不该写回宿主，也不该在宿主
	// 换值时和用户抢光标以外的一切——所以它单独一条信号，只在解析成功时跟着值走。
	text := ui.NewSignal(radixText(*value, radixOf(*base)))
	bad := ui.NewSignal("")

	// 宿主从别处改了数，或者换了进制，那一串字都跟着重写。两条 Watch 订的是两件事，
	// 但格式化只有 radixText 一处，所以永远写成同一个样子。
	ui.Watch(num.Get, func(v, _ uint64) {
		text.Set(radixText(v, radixOf(radix.Peek())))
		bad.Set("")
	})
	ui.Watch(radix.Get, func(_, _ int) {
		text.Set(radixText(num.Peek(), radixOf(radix.Peek())))
		bad.Set("")
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() {
				in := fieldText(text, o.Input)
				in.OnChange(func() {
					v, err := parseRadix(text.Peek(), radix.Peek())
					if err != nil {
						bad.Set(o.Bad)
						return
					}
					// 写回 num 就够了：上面那条 Watch 会把规范形态的字放回框里，
					// 于是 "ff" 在十六进制档落回 "FF"，读数和复制用的是同一串。
					num.Set(v)
					bad.Set("")
				})
			})
			face(o.Choice, func() {
				// picker 管的就是这里那两件事：把宿主存的基数换成按钮组要的下标，
				// 以及让宿主自己改基数时这一排的高亮跟着重写。
				picker("tmaitools-radix-choice", []string{o.Decimal, o.Hex, o.Binary, o.Octal},
					radixBases, radix, func(b int) { radix.Set(b) })
			})
			badNote(bad)
			readout(o.Binary, func() string { return radixText(num.Get(), 2) }, o.Copy)
			readout(o.Octal, func() string { return radixText(num.Get(), 8) }, o.Copy)
			readout(o.Decimal, func() string { return radixText(num.Get(), 10) }, o.Copy)
			readout(o.Hex, func() string { return radixText(num.Get(), 16) }, o.Copy)
		})
	})
	return root
}
