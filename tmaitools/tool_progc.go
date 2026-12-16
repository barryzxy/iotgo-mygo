package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// progWidths 是那四颗位宽钮，顺序即屏上的顺序。
//
// 收 8/16/32/64 而不是任意数：这一件算的是寄存器与报文里的字段，字段宽度来自
// 一份定义而不是随手的数，给一个能填任意位的框只会让人算出对不上的掩码。
var progWidths = []int{8, 16, 32, 64}

// progOps 是那七档运算在按钮组上的顺序。一元的那两档不需要操作数，
// 所以画的时候第二格会跟着收掉——摆一格填了什么也没用的框是骗人往里填。
const (
	progAnd = iota
	progOr
	progXor
	progNot
	progShl
	progShr
	progBswap
)

// progClampOp 把宿主给的运算收成那七档之一，越界退 AND——零值该说的那句话。
func progClampOp(op int) int {
	if op < progAnd || op > progBswap {
		return progAnd
	}
	return op
}

// progNeedsArg 说这一档要不要第二格：取反与字节序反转是一元的。
func progNeedsArg(op int) bool {
	switch progClampOp(op) {
	case progNot, progBswap:
		return false
	}
	return true
}

// progWidthOf 把宿主给的位宽收成那四档之一，认不得的退 32——
// 那既是 Modbus 寄存器之外的第一档，也是本家族几件（endian、bitmask）都认得的那一个。
func progWidthOf(w int) int {
	for _, got := range progWidths {
		if w == got {
			return w
		}
	}
	return 32
}

// progMask 是某一位宽能装下的最大数。
//
// 64 位那一档必须单走一句：Go 里 `^uint64(0) << 64` 定义为 0，
// 拿它当掩码会把 64 位运算全抹成零，而那是这一件最常用的一档。
func progMask(width int) uint64 {
	w := progWidthOf(width)
	if w == 64 {
		return ^uint64(0)
	}
	return ^uint64(0) >> uint(64-w)
}

// progWrap 把一个数收进该位宽的补码形式里。
func progWrap(v uint64, width int) uint64 { return v & progMask(width) }

// progSigned 按该位宽把这个数当有符号数读回来：最高位是符号位，缺的高位用符号填满。
//
// 摆这一行是因为「0xFF 是 255 还是 -1」正是读寄存器时每天要判的那件事，
// 而只给无符号那一行的工具等于替人赌一边。
func progSigned(v uint64, width int) int64 {
	w := progWidthOf(width)
	if w == 64 {
		return int64(v)
	}
	// 先把数摆到最高位对齐的位置，再用算术右移把符号位复制下来——移两次，
	// 是为了不管原本最高位是 0 是 1 都得到该符号扩展的那一份。
	shift := uint(64 - w)
	return int64(v<<shift) >> shift
}

// progBits 把一个数写成该位宽的二进制串，前面补零、每四位一道缝。
//
// 补到整宽而不是按需截短：位运算的读数要能按位对上，一行的长度每次不一样就没法对。
// 缝按四位一道，是因为十六进制就在下面一行，四位一组能一眼换过去。
func progBits(v uint64, width int) string {
	w := progWidthOf(width)
	t := strconv.FormatUint(progWrap(v, w), 2)
	if pad := w - len(t); pad > 0 {
		t = strings.Repeat("0", pad) + t
	}
	return spaceEvery(t, 4)
}

// progSwap 把该位宽内的字节倒序：32 位档的 AABBCCDD 变 DDCCBBAA。
//
// 只在位宽之内翻，多余的字节没有可翻的位，翻进 8 位档里就等于什么都没做。
func progSwap(v uint64, width int) uint64 {
	w := progWidthOf(width)
	out := uint64(0)
	for i := 0; i < w/8; i++ {
		out = out<<8 | (v >> uint(i*8) & 0xff)
	}
	return out
}

// parseProg 读回一个数：认 0x 0b 0o 前缀定进制，没有前缀按十进制；负号按当前位宽取补码。
//
// 用前缀定进制而不是再摆一排基数钮：这一件要吃的是代码里与手册上抄来的字面量，
// 那些字面量自己就写着 0x——前缀比人再点一次准，也省下一格。
//
// 负数照收并落回补码（8 位档的 -1 就是 0xFF）：写寄存器时手上是 -5、屏上要看的是
// 那串字节，只认非负数的计算器在这一步就得让人自己手算取反加一。
func parseProg(text string, width int) (uint64, error) {
	t := strings.Join(strings.Fields(text), "")
	if t == "" {
		return 0, fmt.Errorf("tmaitools: no digits")
	}
	neg := false
	if t[0] == '-' || t[0] == '+' {
		neg = t[0] == '-'
		t = t[1:]
	}
	base := 10
	if len(t) > 2 && t[0] == '0' {
		switch t[1] {
		case 'x', 'X':
			base, t = 16, t[2:]
		case 'b', 'B':
			base, t = 2, t[2:]
		case 'o', 'O':
			base, t = 8, t[2:]
		}
	}
	if t == "" {
		return 0, fmt.Errorf("tmaitools: no digits after the prefix")
	}
	v, err := strconv.ParseUint(t, base, 64)
	if err != nil {
		return 0, fmt.Errorf("tmaitools: %q is not a base-%d number", t, base)
	}
	if neg {
		v = ^v + 1
	}
	return progWrap(v, width), nil
}

// progApply 算出结果那一行的数。
//
// 移位是「掩码之后的逻辑移位」，两侧都掩：先掩掉被移的数，移完再掩一次，
// 于是 8 位档的 0x80 << 1 得 0 而不是 0x100——寄存器里没有第 9 位，
// 让一个位数溢出的数留在屏上，就是把工具算错了怪到用户的代码上。
// 移位数超过位宽一律得 0：Go 自己会按 64 取模（移 8 位与移 72 位同结果），
// 而 72 位这个数在 8 位档里根本不是「移 8 位」的意思。
func progApply(v, arg uint64, op int, width int) uint64 {
	w := progWidthOf(width)
	mask := progMask(w)
	v = progWrap(v, w)
	switch progClampOp(op) {
	case progAnd:
		return v & (arg & mask) & mask
	case progOr:
		return (v | (arg & mask)) & mask
	case progXor:
		return (v ^ (arg & mask)) & mask
	case progNot:
		return (^v) & mask
	case progShl, progShr:
		n := arg & mask
		if n >= uint64(w) {
			return 0
		}
		if progClampOp(op) == progShl {
			return (v << n) & mask
		}
		return v >> n
	case progBswap:
		return progSwap(v, w)
	}
	// 七档都在上面答了，走到这里只可能是将来加了一档而这里没跟上：按位宽掩回去，
	// 而不是回一个看着像「算出来是零」的 0。
	return v & mask
}

// progText 把值写成输入框里那一串字。
//
// 用 0x 而不是十进制或当前进制：parseProg 认前缀，所以写出去的那一串一定读得回来；
// 走十进制的话，一个 8 位档的 255 与一个 64 位档的 255 看着一模一样，
// 而这一件的全部意义就是分辨位宽。
func progText(v uint64, width int) string {
	w := progWidthOf(width)
	n := w / 4
	t := strings.ToUpper(strconv.FormatUint(progWrap(v, w), 16))
	if pad := n - len(t); pad > 0 {
		t = strings.Repeat("0", pad) + t
	}
	return "0x" + spaceEvery(t, 4)
}

// ProgToolOptions 是程序员计算器那件的说法位。
type ProgToolOptions struct {
	// Input 是主输入框的标题，Width 是位宽那一排的名字，Operation 是运算那一排的名字。
	// Operand 是要第二格时那一排的标题，ShiftBy 是选中移位时替掉它的标题——同一格
	// 在两种运算下说的是两件事，标题跟着换人才不必猜。
	Input, Width, Operation, Operand, ShiftBy string
	// Hex/Decimal/Binary/Signed 是四行常规读数，Result 是那一次运算的结果，
	// Pop 是「有几个位置了」那句须含一个 %d。
	Hex, Decimal, Binary, Signed, Result, Pop string
	// Copy 是每行末尾那颗钮的字，Bad 是「这读不出一个数」。
	Copy, Bad string
	// Hint 是那句「0x 十六进制、0b 二进制、负数按补码」的交代：整句由宿主给，留空就不画。
	Hint string
}

// ProgTool 是一台按位宽算的程序员计算器。
//
// value、width 与 op 都归宿主：要算的那个数、它待在第几位的字段里、以及这一次要做的
// 运算。第二格的进料是页面态而不是宿主的数——那是「正在打的半截掩码」，写回宿主
// 就等于把用户没打完的东西当成一个数存下来。四行常规读数与结果行都是现算的，
// 一律不落回宿主：工具算错可以重来，替人改过输入就无从对照了。
func ProgTool(label string, value *uint64, width *int, op *int, o ProgToolOptions) ui.Element {
	if label == "" || value == nil || width == nil || op == nil {
		panic(fmt.Sprintf("tmaitools: ProgTool %q needs a label and three bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Value")
	word(&o.Width, "Width")
	word(&o.Operation, "Operation")
	word(&o.Operand, "Operand")
	word(&o.ShiftBy, "Shift by")
	word(&o.Hex, "Hex")
	word(&o.Decimal, "Dec")
	word(&o.Binary, "Bin")
	word(&o.Signed, "Signed")
	word(&o.Result, "Result")
	word(&o.Pop, "%d bits set")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a number (0x hex, 0b binary, 0o octal)")

	*width = progWidthOf(*width)
	*op = progClampOp(*op)
	num := kit.MirrorPtr(value)
	bits := kit.MirrorPtr(width)
	kind := kit.MirrorPtr(op)
	// 两格输入都是页面态：打完能解析才写回宿主，解析不动就让读数空着。
	text := ui.NewSignal(progText(*value, progWidthOf(*width)))
	arg := ui.NewSignal("")
	bad := ui.NewSignal("")

	// 宿主的值或位宽从别处变了，框里那串字跟着重写；位宽一改，同一颗数该显几位也变了，
	// 所以这两条 Watch 都得重排那串 0x。
	ui.Watch(num.Get, func(v, _ uint64) {
		text.Set(progText(v, progWidthOf(bits.Peek())))
		bad.Set("")
	})
	ui.Watch(bits.Get, func(w, _ int) {
		text.Set(progText(num.Peek(), progWidthOf(w)))
		bad.Set("")
	})

	// 一次现算：主数、结果、以及这一次算得出来吗。各行读数都从这一份取，免得出现
	// 「结果行按 8 位算、置位数那行按 32 位算」这种自己跟自己不一致的屏。
	//
	// 它是每行各调一次而不是算好存成变量：闭包里的 text.Get() 是活的读数，值一改
	// 那一行就重画；存成快照就把这些行冻在装配那一轮了。
	//
	// 三个数一律 Get 而不 Peek：换位宽、换运算、改第二格都要让结果行重画，
	// Peek 不订阅，点了运算钮屏上的结果还停在上一条——那比不显示更糟。
	shot := func() progShot {
		v, err := parseProg(text.Get(), bits.Get())
		if err != nil {
			return progShot{}
		}
		st := progShot{v: v, arg: progNeedsArg(kind.Get())}
		if !st.arg {
			st.res, st.ok = progApply(v, 0, kind.Get(), bits.Get()), true
			return st
		}
		a, err := parseProg(arg.Get(), bits.Get())
		if err != nil {
			return st
		}
		st.res, st.ok = progApply(v, a, kind.Get(), bits.Get()), true
		return st
	}
	// 主数解析得出来吗——四行常规读数与置位数那行只在答「是」的时候摆着。不能拿
	// shot().v == 0 当判据：0 是一个合法的数，那时候四行都得好好显示；也不能拿
	// shot().ok 当判据，那一档问的是第二格够不够。
	readable := func() bool { _, err := parseProg(text.Get(), bits.Get()); return err == nil }

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() {
				in := fieldText(text, o.Input)
				in.OnChange(func() {
					v, err := parseProg(text.Peek(), bits.Peek())
					if err != nil {
						bad.Set(o.Bad)
						return
					}
					// 写回 num 就够了：上面那条 Watch 会把规范形态的字放回框里，
					// 于是 "0xff" 落回 "0xFF"，四行读数与复制用的是同一串。
					num.Set(v)
					bad.Set("")
				})
			})
			face(o.Width, func() {
				picker("tmaitools-prog-width", []string{"8", "16", "32", "64"},
					progWidths, bits, func(w int) { bits.Set(progWidthOf(w)) })
			})
			face(o.Operation, func() {
				picker("tmaitools-prog-op", []string{"AND", "OR", "XOR", "NOT", "<<", ">>", "BSWAP"},
					[]int{progAnd, progOr, progXor, progNot, progShl, progShr, progBswap},
					kind, func(k int) { kind.Set(progClampOp(k)) })
			})
			// 第二格随运算进出：一元的那两档摆个空框在那儿，比不摆更容易让人以为
			// 自己漏填了什么。整块重装而不是 Show 一层，是为了让标题也一起换字。
			ui.DynamicOn(kind.Get, func(k int) {
				if !progNeedsArg(k) {
					return
				}
				caption := o.Operand
				if k == progShl || k == progShr {
					caption = o.ShiftBy
				}
				face(caption, func() {
					in := fieldText(arg, caption)
					in.OnChange(func() {
						// 空着不算错：那只是还没打；打了一半读不出数才要说一句。
						if strings.TrimSpace(arg.Peek()) == "" {
							bad.Set("")
							return
						}
						if _, err := parseProg(arg.Peek(), bits.Peek()); err != nil {
							bad.Set(o.Bad)
							return
						}
						bad.Set("")
					})
				})
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 四行常规读数与置位数那行整组进出：打歪的时候摆着 0 会被人读成
			// 「我刚才那个数就是 0」，而 readout 末尾那颗 CopyButton 点一下就把 0
			// 写进剪贴板，把人本来要抄的东西顶掉了。
			ui.Show(readable, func() {
				// 这里必须 Get 位宽：换档时这一行要跟着补零，Peek 的话六十四位档的
				// 读数还停在八位的形。
				readout(o.Hex, func() string { return progHex(shot().v, bits.Get()) }, o.Copy)
				readout(o.Decimal, func() string { return strconv.FormatUint(shot().v, 10) }, o.Copy)
				readout(o.Signed, func() string {
					return strconv.FormatInt(progSigned(shot().v, bits.Get()), 10)
				}, o.Copy)
				wideReadout(o.Binary, func() string { return progBits(shot().v, bits.Get()) }, o.Copy)
				// 置位数走 strings.Count 而不是 math/bits：数的就是屏上那一串 1，
				// 读数与计数因此不可能各说一套。
				//
				// 这里必须把闭包交给 Muted（它吃 ui.StringValue，函数即是绑定）而不是
				// 先算成字符串：ui.Show 只在条件翻转时重画这一段，快照会把这一行冻在
				// 装配那一轮的数上——屏里换到六十四位全 1，旁边还写着「4 bits set」。
				kit.Muted(func() string {
					return say(o.Pop, strings.Count(strconv.FormatUint(shot().v, 2), "1"))
				}).Style(s.FontSize(t.Rem(0.75)))
			})
			// 结果行只在算得出的时候出现：操作数还空着时摆一行 0，会被读成
			// 「AND 一个空掩码就是 0」——那确实是对的，但不是任何人想问的。
			ui.Show(func() bool { return shot().ok }, func() {
				readout(o.Result, func() string { return progHex(shot().res, bits.Get()) }, o.Copy)
			})
		})
	})
	return root
}

// progShot 是一次现算的结果：主数、运算结果、这一档要不要第二格、以及算成了没有。
type progShot struct {
	v, res  uint64
	arg, ok bool
}

// progHex 把数写成该位宽下的大写十六进制读数，不带 0x。
//
// 不带前缀：这一件的结果几乎都是要抄进代码里的掩码，抄的人自己会加，带着反而多删一次。
// 补齐到整宽：Bin 那行本来就补到位，两行是同一个数的两种形，一眼要能按 nibble 对上；
// 而且只写 "F" 的话，屏上看不出这是 8 位档的 F 还是 64 位档的 F——分辨位宽正是这一件的存在理由。
func progHex(v uint64, width int) string {
	w := progWidthOf(width)
	t := strings.ToUpper(strconv.FormatUint(progWrap(v, w), 16))
	if pad := w/4 - len(t); pad > 0 {
		t = strings.Repeat("0", pad) + t
	}
	return t
}
