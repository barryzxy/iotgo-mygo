package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BitmaskToolOptions 是位掩码工具的说法位。
type BitmaskToolOptions struct {
	// Grid 是那一格位阵的标题，Bit 是「第 N 位」里的那个「位」——每一位都靠它做无障碍名。
	Grid, Bit string
	// Clear/Fill 是把整枚掩码清零与全置的两颗，Copy 是每行读数末尾那颗。
	Clear, Fill, Copy string
	// Binary/Hex/Decimal 是三行读数的标签。
	Binary, Hex, Decimal string
}

// bitWidth 把格数收成 8、16、32 三档。
//
// 只这三档：位阵按每行八格成排画，12 位或 24 位会把最后一行截成短尾，读的人就得
// 自己数「这行少几格」。往上进到整字节，宁可多摆几颗永远灭着的。
//
// 留空（0 或负数）当作整枚 32 位：宿主的零值说的是「我没挑」，不是「只要一位」。
func bitWidth(bits int) int {
	switch {
	case bits <= 0:
		return 32
	case bits <= 8:
		return 8
	case bits <= 16:
		return 16
	}
	return 32
}

// bitAt 问第 i 位亮不亮，越界当作灭。
func bitAt(v uint32, i int) bool {
	if i < 0 || i >= 32 {
		return false
	}
	return v&(1<<uint(i)) != 0
}

// bitFlip 翻第 i 位：点一格就是翻一格，不做「按住选中」那一套。
func bitFlip(v uint32, i int) uint32 {
	if i < 0 || i >= 32 {
		return v
	}
	return v ^ (1 << uint(i))
}

// bitMask 是 width 位全置的掩码，32 位单独走：1<<32 在 uint32 上是 0。
func bitMask(width int) uint32 {
	if width >= 32 {
		return ^uint32(0)
	}
	return 1<<uint(width) - 1
}

// bitsText 把值写成 MSB 在左、四位一组的位串，并按 width 截断。
//
// MSB 在左是寄存器表的读法（网页那份参考实现也这样），截断是因为读一整枚 uint32 的
// 人看的是这八位有效位，多出来的高位全灭只会把要数的那几个字挤到视野外。
func bitsText(v uint32, width int) string {
	w := bitWidth(width)
	text := strconv.FormatUint(uint64(v&bitMask(w)), 2)
	if pad := w - len(text); pad > 0 {
		text = strings.Repeat("0", pad) + text
	}
	return spaceEvery(text, 4)
}

// bitName 给第 i 格一个名字：宿主给了这一位的语义就用它，否则退「bit 7」。
//
// 名字从 0 起数，屏上的行也从右往左数——数组顺序即位序，宿主照寄存器表抄一遍就行。
func bitName(bit string, names []string, i int) string {
	if i >= 0 && i < len(names) && names[i] != "" {
		return names[i]
	}
	return fmt.Sprintf("%s %d", bit, i)
}

// BitmaskTool 摆一枚掩码的每一位，点一格翻一格。
//
// value 归宿主：件不存副本，换页重装看见的还是宿主那份。width 取 8/16/32（别的数
// 往上进到整字节，留空就是把整枚 32 位摆出来），names 逐位给语义名，可短可留空——
// 它们既是悬停文字也是无障碍名。清零/全置只动 width 覆盖的那几位，更高位原样留着，
// 宿主的其余标志不会因为这里点了一颗钮就没。
func BitmaskTool(label string, value *uint32, width int, names []string, o BitmaskToolOptions) ui.Element {
	if label == "" || value == nil {
		panic(fmt.Sprintf("tmaitools: BitmaskTool %q needs a label and a bound mask", label))
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	word(&o.Grid, "Mask")
	word(&o.Bit, "bit")
	word(&o.Clear, "Clear")
	word(&o.Fill, "Fill")
	word(&o.Copy, "Copy")
	word(&o.Binary, "Bin")
	word(&o.Hex, "Hex")
	word(&o.Decimal, "Dec")

	bits := kit.MirrorPtr(value)
	w := bitWidth(width)
	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Grid, func() {
				// 每行八格，高位那行在上：一格一格往下数二进制太累，成行才数得清。
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					for row := w/8 - 1; row >= 0; row-- {
						hi, lo := row*8+7, row*8
						ui.Row().Key(fmt.Sprintf("tmaitools-bits-%d", row)).
							Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center)).
							Children(func() {
								kit.Muted(fmt.Sprintf("%d–%d", hi, lo)).Style(
									s.Width(t.Space(10)), s.Shrink(0), s.FontSize(t.Rem(0.7)))
								for i := hi; i >= lo; i-- {
									bit := i
									cell(bitName(o.Bit, names, bit),
										func() string {
											if bitAt(bits.Get(), bit) {
												return "1"
											}
											return "0"
										},
										func() bool { return bitAt(bits.Get(), bit) },
										t.Space(5),
										func() { bits.Set(bitFlip(bits.Peek(), bit)) })
								}
							})
					}
				})
			})
			// 两颗动作走文字而不是图标：清零与全置是同一件事的两端，图标只会把
			// 「谁抹掉谁」变成一次猜谜，而这两颗按下去都是改写宿主的值。
			// 都只动 width 覆盖的那几位：宿主的其余标志不该因为这里点了一下就没。
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				button.Button(o.Clear, button.ButtonOptions{Variant: button.ButtonQuiet, Dense: true}).
					Style(s.Shrink(0)).OnClick(func() { bits.Set(bits.Peek() &^ bitMask(w)) })
				button.Button(o.Fill, button.ButtonOptions{Variant: button.ButtonQuiet, Dense: true}).
					Style(s.Shrink(0)).OnClick(func() { bits.Set(bits.Peek() | bitMask(w)) })
			})
			readout(o.Hex, func() string {
				return strings.ToUpper(strconv.FormatUint(uint64(bits.Get()&bitMask(w)), 16))
			}, o.Copy)
			readout(o.Decimal, func() string {
				return strconv.FormatUint(uint64(bits.Get()&bitMask(w)), 10)
			}, o.Copy)
			readout(o.Binary, func() string { return bitsText(bits.Get(), w) }, o.Copy)
		})
	})
	return root
}
