package tmaitools

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// crcSpec 是一档 CRC 的参数，按 Rocksoft 那套写法记：宽度、多项式、初值、进出是否
// 按位反转、末异或。名字取短的——它要落在按钮组的一颗上。
type crcSpec struct {
	name          string
	width         int
	poly, init    uint32
	refIn, refOut bool
	xorOut        uint32
	check         uint32 // "123456789" 那串字节的标准校验值，测试直接钉它
}

// crcSpecs 是本件认得的那几档，顺序就是按钮组的顺序。
//
// 只挑这几档：CRC 家族有几百个变体，全摆出来没人看得完，而串口与 Modbus 那一圈
// 实际遇到的就是 Modbus、CCITT、ARC、XMODEM 与以太网那个 CRC-32。CRC-8 给 1-Wire
// 与各种小帧头留一格。
//
// ARC 与 MODBUS 只差初值那一个数（0 与 0xFFFF），多项式与两条反转完全相同——
// 这正是「看着一样、算出来差一整帧」的那对，所以两档都留着而不是并成一档。
func crcSpecs() []crcSpec {
	return []crcSpec{
		{name: "CRC-8", width: 8, poly: 0x07, check: 0xF4},
		{name: "ARC", width: 16, poly: 0x8005, refIn: true, refOut: true, check: 0xBB3D},
		{name: "CCITT", width: 16, poly: 0x1021, init: 0xFFFF, check: 0x29B1},
		{name: "MODBUS", width: 16, poly: 0x8005, init: 0xFFFF, refIn: true, refOut: true, check: 0x4B37},
		{name: "XMODEM", width: 16, poly: 0x1021, check: 0x31C3},
		{name: "CRC-32", width: 32, poly: 0x04C11DB7, init: 0xFFFFFFFF,
			refIn: true, refOut: true, xorOut: 0xFFFFFFFF, check: 0xCBF43926},
	}
}

// crcMask 是那位宽下的全 1。
//
// 32 位单独走一条并不是必须的——Go 里 uint32(1)<<32 得 0，减 1 绕回全 1，恰好是要的
// 数。显式写出来是因为那依赖的是移位语义，读者不该为了一行掩码去查规范。
func crcMask(width int) uint32 {
	if width >= 32 {
		return ^uint32(0)
	}
	return uint32(1)<<uint(width) - 1
}

// crcRev 把一个数的低 n 位倒过来。多项式、初值与结果都用它换算反转档。
func crcRev(v uint32, n int) uint32 {
	var out uint32
	for i := 0; i < n; i++ {
		out = out<<1 | (v>>uint(i))&1
	}
	return out
}

// crcRun 按那一档的参数把字节算成一个数。
//
// 两条路径分开写而不是「先把输入倒一遍」：正向（MSB first）要把字节对齐到最高位，
// 反向（LSB first）直接把字节异或进低位，混在一起最容易错的是初值那头的反转。
// 逐位算而不建表：六档参数共用一张表反而要按档位各存一份，帧长又短，慢不出来。
func crcRun(bs []byte, sp crcSpec) uint32 {
	mask := crcMask(sp.width)
	top := uint32(1) << uint(sp.width-1)
	poly, crc := sp.poly&mask, sp.init&mask
	if sp.refIn {
		poly, crc = crcRev(poly, sp.width), crcRev(crc, sp.width)
	}
	for _, b := range bs {
		if sp.refIn {
			crc ^= uint32(b)
			for i := 0; i < 8; i++ {
				if crc&1 != 0 {
					crc = (crc >> 1) ^ poly
				} else {
					crc >>= 1
				}
			}
			continue
		}
		crc ^= uint32(b) << uint(sp.width-8)
		for i := 0; i < 8; i++ {
			if crc&top != 0 {
				crc = (crc << 1) ^ poly
			} else {
				crc <<= 1
			}
			crc &= mask
		}
	}
	if sp.refOut != sp.refIn {
		crc = crcRev(crc, sp.width)
	}
	return (crc ^ sp.xorOut) & mask
}

// crcHex 把结果写成大写十六进制，按位宽补零：Modbus 的 0x37 要写成 0037，
// 否则抄回去对不上帧里那两位。
func crcHex(v uint32, width int) string {
	return fmt.Sprintf("%0*X", width/4, v)
}

// crcSwap 是把结果按字节倒过来：线上发的 Modbus 帧是低字节在前，
// 人从屏上读到的 0x4B37 落到帧尾是 37 4B。
func crcSwap(v uint32, width int) string {
	n := width / 8
	out := make([]byte, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, byte(v>>uint(i*8)))
	}
	return hexAll(out)
}

// CRCToolOptions 是 CRC 件的说法位。
type CRCToolOptions struct {
	// Input 是十六进制输入框的标题，Plain 是那串原文的标题，Use 是把原文转成十六进制的钮。
	Input, Plain, Use string
	// Choice 是档位那一排的标题，Hex/Decimal/Wire 是三行读数的标签。
	Choice, Hex, Decimal, Wire string
	// Copy 是每行末尾那颗钮的字，Bad 是「这串读不出字节」，Empty 是一个字节都没有那句。
	Copy, Bad, Empty string
}

// CRCTool 对一串字节算 CRC，并把结果按「屏上的字、十进制、线上的字节」各摆一行。
//
// hex 归宿主，存的是与 dump 件同一口径的十六进制那一份；plain 只是进料口——按下去把
// 那串原文的 UTF-8 字节写进 hex，单向，因为反向（把任意字节解成字）根本不成立。
// 档位绑一个下标而不是枚举值：本件的档就是这张表的位置，宿主记住「上次用的是 Modbus」
// 记的也是这个数。
func CRCTool(label string, hex, plain *string, choice *int, o CRCToolOptions) ui.Element {
	if label == "" || hex == nil || plain == nil || choice == nil {
		panic(fmt.Sprintf("tmaitools: CRCTool %q needs a label and three bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Hex")
	word(&o.Plain, "Text")
	word(&o.Use, "Use as hex")
	word(&o.Choice, "Algorithm")
	word(&o.Hex, "CRC")
	word(&o.Decimal, "Decimal")
	word(&o.Wire, "On wire")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a hex byte string")
	word(&o.Empty, "Type bytes to checksum")

	specs := crcSpecs()
	*choice = crcChoice(*choice, len(specs))
	src := kit.MirrorPtr(hex)
	text := kit.MirrorPtr(plain)
	sel := kit.MirrorPtr(choice)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	ui.Watch(src.Get, func(v, _ string) {
		if _, err := parseHexBytes(v); err != nil {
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
			badNote(bad)
			face(o.Plain, func() {
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)),
					s.Align(s.Center)).Children(func() {
					fieldText(text, o.Plain).Style(s.Grow(1), s.MinWidth(0))
					// 那颗钮是单向的：把原文的字节写进十六进制那格，反向（任意字节解成字）
					// 本来就不成立，所以不做一个「两边都会改」的假象。
					button.Button(o.Use, button.ButtonOptions{Variant: button.ButtonQuiet, Dense: true}).
						Style(s.Shrink(0)).OnClick(func() { src.Set(hexAll([]byte(text.Get()))) })
				})
			})
			face(o.Choice, func() {
				words := make([]string, 0, len(specs))
				values := make([]int, 0, len(specs))
				for i, sp := range specs {
					words = append(words, sp.name)
					values = append(values, i)
				}
				picker("tmaitools-crc-choice", words, values, sel, func(i int) { sel.Set(i) })
			})
			// 三行读数各自现算：字节串与档位两条信号谁动了都跟得上，
			// 不必在点击里手动重写谁。
			frame := func() ([]byte, crcSpec) {
				bs, _ := parseHexBytes(src.Get())
				return bs, specs[crcChoice(sel.Get(), len(specs))]
			}
			ui.Show(func() bool { bs, _ := frame(); return len(bs) == 0 }, func() {
				kit.Muted(o.Empty).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"))
			})
			// 一个字节都没有就不报数：那串是这一档的初值，不是任何帧的校验值，
			// 摆在那里会被当成「空帧的 CRC 是 FFFF」这一类半对的说法。
			ui.Show(func() bool { bs, _ := frame(); return len(bs) > 0 }, func() {
				readout(o.Hex, func() string {
					bs, sp := frame()
					return crcHex(crcRun(bs, sp), sp.width)
				}, o.Copy)
				readout(o.Decimal, func() string {
					bs, sp := frame()
					return strconv.FormatUint(uint64(crcRun(bs, sp)), 10)
				}, o.Copy)
				readout(o.Wire, func() string {
					bs, sp := frame()
					return crcSwap(crcRun(bs, sp), sp.width)
				}, o.Copy)
			})
		})
	})
	return root
}

// crcChoice 把宿主给的档位收成表内的下标：越界退 Modbus（0），
// 与各件对越界值的宽容同一条口径。
func crcChoice(i, n int) int {
	if i < 0 || i >= n {
		return 0
	}
	return i
}
