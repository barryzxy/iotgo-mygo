package tmaitools

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// endianWidths 是那三档位宽，顺序即按钮组上的顺序。
//
// 没有 8：一个字节无所谓序，摆出来只会让人以为这里能选「不用换」。
var endianWidths = []int{16, 32, 64}

// 那四种字节排列。记号取自 Modbus 文档里惯用的 ABCD/DCBA/BADC/CDAB。
const (
	orderSame = iota
	orderReverse
	orderPairSwap
	orderHalfSwap
)

// endianWidth 把宿主的位宽收成 16/32/64 三档。
//
// 留空（0 或负数）取 32：零值说的是「我没挑」，而这档工具最常看的是配对读来的 32 位值。
// 往上进到整档而不是截成短尾——少摆一个字节会把「这个数到底几字节」留给读的人猜。
func endianWidth(bits int) int {
	switch {
	case bits <= 0:
		return 32
	case bits <= 16:
		return 16
	case bits <= 32:
		return 32
	}
	return 64
}

// wordMask 是位宽覆盖的那些位的掩码，64 位单独走：1<<64 在 uint64 上是 1。
func wordMask(bits int) uint64 {
	w := endianWidth(bits)
	if w >= 64 {
		return ^uint64(0)
	}
	return 1<<uint(w) - 1
}

// byteAt 取第 i 个显示位上的字节，0 是最高位那一字节（也就是 A），越界当作 0。
func byteAt(v uint64, bits, i int) byte {
	n := endianWidth(bits) / 8
	if i < 0 || i >= n {
		return 0
	}
	return byte(v >> uint((n-1-i)*8))
}

// orderPermute 说第 i 个显示位取自源数据的第几个字节。
//
// 16 位只有两个字节，相邻对内互换（BADC）与前后两半互换（CDAB）都退成「两个字节对调」，
// 于是它们与 DCBA 给出同一串——这不是漏洞，那两种排列在双字节上本来就等同。
func orderPermute(n, order int) []int {
	src := make([]int, n)
	for i := range src {
		src[i] = i
	}
	switch order {
	case orderReverse:
		for i, j := 0, n-1; i < j; i, j = i+1, j-1 {
			src[i], src[j] = src[j], src[i]
		}
	case orderPairSwap:
		for i := 0; i+1 < n; i += 2 {
			src[i], src[i+1] = src[i+1], src[i]
		}
	case orderHalfSwap:
		h := n / 2
		out := make([]int, 0, n)
		out = append(out, src[h:]...)
		src = append(out, src[:h]...)
	}
	return src
}

// orderLetters 把一种排列写成 "BADC" 那样的一串字母，它既是行标签也是无障碍名。
//
// 名字从排列算出来而不是照抄那四个惯用记号，是因为字宽一变记号就谎报：16 位里没有 C
// 和 D，算出来的名字自己就退成 "BA"，读的人不会被一个不存在的字节名骗到。
func orderLetters(n, order int) string {
	var b strings.Builder
	for _, src := range orderPermute(n, order) {
		b.WriteByte(byte('A' + src))
	}
	return b.String()
}

// orderRows 列出这档字宽下真正互不相同的排列，免得两行抄着同一串字节。
func orderRows(n int) []int {
	var out []int
	for _, order := range []int{orderSame, orderReverse, orderPairSwap, orderHalfSwap} {
		dup := false
		for _, kept := range out {
			if orderLetters(n, kept) == orderLetters(n, order) {
				dup = true
				break
			}
		}
		if !dup {
			out = append(out, order)
		}
	}
	return out
}

// byteLetter 给第 i 个显示位起名：0 是 A，也就是最高位那一字节。
func byteLetter(i int) string { return string(rune('A' + i)) }

// hexOrder 把值按某种排列写成「每字节两位、空格分隔」的十六进制。
//
// 空格是有意为之：读数要能和上面那一排字节逐格对上，粘成一串就只能数位数了。
// parseRadix 认得分组空格，所以这串贴回输入框仍然是同一个数。
func hexOrder(v uint64, n, order int) string {
	parts := make([]string, n)
	for i, src := range orderPermute(n, order) {
		parts[i] = fmt.Sprintf("%02X", byteAt(v, n*8, src))
	}
	return strings.Join(parts, " ")
}

// EndianToolOptions 是字节序工具的说法位。
type EndianToolOptions struct {
	// Input 是输入框的标题，Width 是位宽开关那排的标题，Bytes 是字节排的标题。
	Input, Width, Bytes string
	// Byte 是「字节 A」里的那个「字节」——每一格都靠它做无障碍名。
	Byte string
	// Hint 是那句「A 是最高位字节」的说明：整句话由宿主给，留空就不画。
	Hint string
	// Copy 是每行末尾那颗钮的字，Bad 是「这串十六进制读不出来」，Wide 是「装不进这一档字」。
	Copy, Bad, Wide string
}

// EndianTool 把一颗字摆成字节，再把同样的字节按几种排列各读一遍。
//
// value 与 width 都归宿主：件不存副本，换页重装看见的还是宿主那份。摆出来的只有 width
// 覆盖的那几个字节，宿主更高位原样留着（16 位档看 0x1FFFF 读作 FF FF），但往框里打一串
// 装不下的字是报错而不是截断；排列名由字节数算出，字宽一变行数也跟着变。
func EndianTool(label string, value *uint64, width *int, o EndianToolOptions) ui.Element {
	if label == "" || value == nil || width == nil {
		panic(fmt.Sprintf("tmaitools: EndianTool %q needs a label and both bound pointers", label))
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	word(&o.Input, "Value")
	word(&o.Width, "Width")
	word(&o.Bytes, "Bytes")
	word(&o.Byte, "Byte")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a hex number")
	word(&o.Wide, "too many bytes for this word")

	num := kit.MirrorPtr(value)
	bits := kit.MirrorPtr(width)
	// 框里那串是「正在打的字」，与进制件同一条口径：单独一条信号，只在解析成功时跟着值走。
	text := ui.NewSignal(hexOrder(*value, endianWidth(*width)/8, orderSame))
	bad := ui.NewSignal("")

	// 数值与位宽都会改这一串的颗数，所以两条 Watch 写成同一个格式；显式 Flush 不必，
	// 因为回写的是 text 自己，而不是宿主指针。
	ui.Watch(num.Get, func(v, _ uint64) {
		text.Set(hexOrder(v, endianWidth(bits.Peek())/8, orderSame))
		bad.Set("")
	})
	ui.Watch(bits.Get, func(_, _ int) {
		text.Set(hexOrder(num.Peek(), endianWidth(bits.Peek())/8, orderSame))
		bad.Set("")
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() {
				in := fieldText(text, o.Input)
				in.OnChange(func() {
					v, err := parseRadix(text.Peek(), 16)
					if err != nil {
						bad.Set(o.Bad)
						return
					}
					// 装不进这一档字就报，不替他截：悄悄抹掉高位会让宿主与读数各说一头，
					// 而这正是「我到底写进来几个字节」最难查出来的一种错。
					if v&^wordMask(bits.Peek()) != 0 {
						bad.Set(o.Wide)
						return
					}
					num.Set(v)
					bad.Set("")
				})
			})
			face(o.Width, func() {
				picker("tmaitools-endian-width", []string{"16", "32", "64"}, endianWidths, bits,
					func(w int) { bits.Set(endianWidth(w)) })
			})
			badNote(bad)
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			// 字节排与读数跟着位宽整个重装：颗数会变，留着旧的会让第 5 格挂着一个
			// 已经不在这个字里的名字。
			ui.DynamicOn(bits.Get, func(w int) {
				n := endianWidth(w) / 8
				ui.Column().Key("tmaitools-endian-body").
					Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					face(o.Bytes, func() {
						// 只读的一排（tap 传 nil）：字节序这件是把字节摆出来给你看，
						// 点一格既不能换它的位置，也不该假装能。
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							for i := 0; i < n; i++ {
								idx := i
								cell(o.Byte+" "+byteLetter(idx),
									func() string { return fmt.Sprintf("%02X", byteAt(num.Get(), w, idx)) },
									func() bool { return byteAt(num.Get(), w, idx) != 0 },
									t.Space(7), nil)
							}
						})
					})
					for _, order := range orderRows(n) {
						readout(orderLetters(n, order),
							func() string { return hexOrder(num.Get(), n, order) }, o.Copy)
					}
				})
			})
		})
	})
	return root
}
