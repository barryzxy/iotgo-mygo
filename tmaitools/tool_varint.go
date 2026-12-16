package tmaitools

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// varint 的一个数最长占十字节（64 位 ÷ 每字节七位，向上取整），读数那一格因此
// 顶多写出这个数——它不是限制，只是给下面那句溢出报错一个来处。
const varintMaxBytes = 10

// varintReads 那三种收尾：解开了、字节不够、数太大。
const (
	varintOK = iota
	varintTruncated
	varintOverflow
)

// varintModes 是那两颗方向钮的下标：0 把字节读成数，1 把数写成 varint。
const (
	varintDecode = iota
	varintEncode
)

// varintModeClamp 把宿主给的方向收成两档之一，越界退「读成数」——
// 那是这一件最初的本事，也是零值该说的那句话。
func varintModeClamp(m int) int {
	if m != varintEncode {
		return varintDecode
	}
	return varintEncode
}

// varintRead 从字节串的首字节起解一个无符号 LEB128 varint：每字节低七位是数、
// 最高位是「后面还有」。交回值、吃掉的字节数，以及它是哪一种收尾。
//
// 第十字节只许再贡献一位（位移到 63），多出来的就是 64 位装不下的数。这里按溢出
// 报错而不是悄悄绕回：绕回来的值长得像一个合法 varint，只有拿它去对原报文的人才
// 发现差着 2^64，而那时已经没有工具在场了。
//
// 一路都带着续位却把字节用完，那是截断——帧还没读完，报出来比回一个半成品数有用。
// 空串也落在截断这一档，所以调用方要么先看过长度，要么把「没有数」与「读不通」
// 分开说（本件面板走的是后一条：空着那一格不算错）。
func varintRead(bs []byte) (val uint64, used int, code int) {
	for i, b := range bs {
		data, shift := uint64(b&0x7f), uint(i*7)
		if shift >= 64 || (shift == 63 && data > 1) {
			return 0, i, varintOverflow
		}
		val |= data << shift
		if b&0x80 == 0 {
			return val, i + 1, varintOK
		}
	}
	return 0, len(bs), varintTruncated
}

// varintWrite 把一个数编成 LEB128，最低七位写在首字节。
//
// 小端那一种（Protobuf 与各家 zigzag 之外的无符号写法实际发出的顺序）；高位在前的
// signed-variant 是另一套约定，本件不并列摆出——同一格给两个答案，比只给一个更让人
// 不知道该抄哪行。0 编成一字节 0x00，这一件最容易算错的就是它。
func varintWrite(v uint64) []byte {
	out := make([]byte, 0, varintMaxBytes)
	for v >= 0x80 {
		out = append(out, byte(v)&0x7f|0x80)
		v >>= 7
	}
	return append(out, byte(v))
}

// varintStat 是一次现算的全部结果：两行读数的字、占了几字节、还剩几字节没读走。
// 三处屏面都从它取，因为它们说的是同一串字节的同一件事。
type varintStat struct {
	value, bytes string
	used, left   int
}

// varintStatOf 按当前方向算出那一份结果。算不出来的就整份空着（used 归零，
// 计数那一行也跟着不画）——半截的读数摆在一句报错旁边，只会让人以为工具自己没算完。
//
// 解码那一档的 Bytes 只写被读走的前缀而不是整串：varint 是连着读的一串，
// 人下一步要问的正是「这个数到哪一字节为止，下一个从哪开始」。
func varintStatOf(text string, mode int) varintStat {
	if varintModeClamp(mode) == varintEncode {
		if strings.TrimSpace(text) == "" {
			return varintStat{}
		}
		v, err := parseRadix(text, 10)
		if err != nil {
			return varintStat{}
		}
		bs := varintWrite(v)
		return varintStat{value: strconv.FormatUint(v, 10), bytes: hexAll(bs), used: len(bs)}
	}
	bs, err := parseHexBytes(text)
	if err != nil || len(bs) == 0 {
		return varintStat{}
	}
	v, used, code := varintRead(bs)
	if code != varintOK {
		return varintStat{}
	}
	return varintStat{
		value: strconv.FormatUint(v, 10),
		bytes: hexAll(bs[:used]),
		used:  used,
		left:  len(bs) - used,
	}
}

// varintComplain 按当前方向试算一遍，把「算不出来」换成宿主给的那句话。
//
// 四句分开是有必要的：hex 里多打一个 g、数字超出 64 位、续位指到了串尾，是三件
// 不同的事，各自的改法也不同；合成一句「输入不对」就都得从头检查。
func varintComplain(text string, mode int, o VarintToolOptions) string {
	if varintModeClamp(mode) == varintEncode {
		if strings.TrimSpace(text) == "" {
			return ""
		}
		if _, err := parseRadix(text, 10); err != nil {
			if errors.Is(err, strconv.ErrRange) {
				return o.Overflow
			}
			return o.NotNumber
		}
		return ""
	}
	if strings.TrimSpace(text) == "" {
		return ""
	}
	bs, err := parseHexBytes(text)
	if err != nil {
		return o.Bad
	}
	switch _, _, code := varintRead(bs); code {
	case varintTruncated:
		return o.Truncated
	case varintOverflow:
		return o.Overflow
	}
	return ""
}

// VarintToolOptions 是 Protobuf varint 那件的说法位。
type VarintToolOptions struct {
	// Input 是解码方向上输入框的标题（那一格吃的是 hex），Numbers 是编码方向上替掉它的
	// 标题（那一格吃的是十进制）。Mode 是方向那一排的名字，Decode/Encode 是两颗钮的脸。
	Input, Numbers, Mode, Decode, Encode string
	// Value 是十进制那一行读数的标签，Bytes 是十六进制那一行的。
	Value, Bytes string
	// Used 说这个数的 varint 占了几字节，须含一个 %d；Left 说解码时字节串里还剩几字节
	// 没被读走，也含一个 %d。两句分开是因为它们各答一个问题：这个数多大，下一个数在哪。
	Used, Left string
	// Copy 是每行末尾那颗钮的字。四句报错各指一处：Bad 是「这串抠不出字节」，
	// NotNumber 是「这串不是个十进制数」，Truncated 是「末字节还带着续位」，
	// Overflow 是「这数超出 64 位」——最后那句在两个方向上都会出现，故只立一条。
	Copy, Bad, NotNumber, Truncated, Overflow string
	// Hint 是那句「低七位是数、最高位是续位」的交代：整句由宿主给，留空就不画。
	Hint string
}

// VarintTool 在字节串的 LEB128 varint 与一个十进制数之间来回。
//
// text 归宿主，存的是当前方向上那一份输入（解码存 hex，编码存数字）；读数都是现算的，
// 不落回宿主——把人刚贴进来的报文改掉是工具最不该做的事。
//
// 只解「从首字节起的那一个数」，不把整串拆成一列：那是报文解码器活，本件管的是
// 「这一个 varint 长什么样、值是多少」，而 Protobuf 的字段头本身就得有 schema 才拆得开。
func VarintTool(label string, text *string, mode *int, o VarintToolOptions) ui.Element {
	if label == "" || text == nil || mode == nil {
		panic(fmt.Sprintf("tmaitools: VarintTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Hex")
	word(&o.Numbers, "Decimal")
	word(&o.Mode, "Direction")
	word(&o.Decode, "varint → number")
	word(&o.Encode, "number → varint")
	word(&o.Value, "Value")
	word(&o.Bytes, "Bytes")
	word(&o.Used, "%d bytes")
	word(&o.Left, "%d left over")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a hex byte string")
	word(&o.NotNumber, "not a whole number")
	word(&o.Truncated, `the last byte still says "more coming"`)
	word(&o.Overflow, "that number needs more than 64 bits")

	*mode = varintModeClamp(*mode)
	src := kit.MirrorPtr(text)
	sel := kit.MirrorPtr(mode)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	// 换方向也要重算一次——同一串字在两个方向上一边合法一边不合法。
	ui.Watch(src.Get, func(v, _ string) { bad.Set(varintComplain(v, sel.Peek(), o)) })
	ui.Watch(sel.Get, func(m, _ int) { bad.Set(varintComplain(src.Peek(), m, o)) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			// 输入格吃什么字随方向变，标题跟着换——与 BCD 那件同一条理由。
			ui.DynamicOn(sel.Get, func(m int) {
				caption := o.Input
				if varintModeClamp(m) == varintEncode {
					caption = o.Numbers
				}
				face(caption, func() { fieldText(src, caption) })
			})
			face(o.Mode, func() {
				picker("tmaitools-varint-mode", []string{o.Decode, o.Encode},
					[]int{varintDecode, varintEncode}, sel, func(m int) { sel.Set(m) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 三行由同一份 varintStatOf 出，并且整组一起进出：留着两行空值既让人分不清
			// 工具算没算，readout 末尾那颗 CopyButton 又会在点上一下时往剪贴板写个空串。
			// used 在两个方向上都恰好等价于「算出来了」，拿它当闸门；条件里必须用 Get，
			// Peek 不订阅，这一组就永远出不来。方向同理也得 Get——换档要重画这三行。
			ui.Show(func() bool { return varintStatOf(src.Get(), sel.Get()).used > 0 }, func() {
				readout(o.Value, func() string { return varintStatOf(src.Get(), sel.Get()).value }, o.Copy)
				readout(o.Bytes, func() string { return varintStatOf(src.Get(), sel.Get()).bytes }, o.Copy)
				// 这两句一律现算而不是先取一份快照：ui.Show 只在条件翻转时重画这一段，
				// 快照会把「用了几字节」冻在第一次出现它的那一轮——串从一字节长到三字节，
				// 上面两行换了数字，下面这行还数着 1。kit.Muted 吃 ui.StringValue，
				// 把闭包交进去就是绑定；「还剩几位」那句同理要再套一层 Show，否则它
				// 要么一直挂着，要么永远不出现。
				ui.Row().Key("varint-used").Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).
					Style(kit.Enter).Children(func() {
					kit.Muted(func() string {
						return say(o.Used, varintStatOf(src.Get(), sel.Get()).used)
					})
					ui.Show(func() bool { return varintStatOf(src.Get(), sel.Get()).left > 0 }, func() {
						kit.Muted(func() string {
							return say(o.Left, varintStatOf(src.Get(), sel.Get()).left)
						})
					})
				})
			})
		})
	})
	return root
}
