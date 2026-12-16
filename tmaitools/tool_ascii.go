package tmaitools

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 两档读法：框里那串字是按码位读还是按字符读。
//
// 分成两档而不是「先试数字、不行再试字符」：一个「5」既可以是码位 5（ENQ）也可以是
// 字符 '5'（码位 53），猜哪一头都有人天天踩。BCD、varint、URL 那三件同样是方向钮，
// 一扇工具箱里不该有两种解法。
const (
	asciiByCode = iota
	asciiByChar
)

// asciiNames 是那 33 个不可打印码位的通用缩写：0–31 加 127。
//
// 它们是线路上、手册里与 stty 输出上的写法，两种语言都照抄，所以不过译法钩子——
// 口径同 CRC、SHA-256 那些专名。长名字（"Data Link Escape"）不摆：那一列要的是
// 一眼认出是哪颗，而不是复习一遍全称。
var asciiNames = [...]string{
	"NUL", "SOH", "STX", "ETX", "EOT", "ENQ", "ACK", "BEL",
	"BS", "HT", "LF", "VT", "FF", "CR", "SO", "SI",
	"DLE", "DC1", "DC2", "DC3", "DC4", "NAK", "SYN", "ETB",
	"CAN", "EM", "SUB", "ESC", "FS", "GS", "RS", "US",
}

// asciiCodeClamp 把一个数收成 0–127，越界当作 NUL。
//
// 宿主给的是 *int，它可以是任何东西；这里不 panic，因为这一件停下来会把整页工具箱
// 一起带走，而「回到第一个」比「什么都没有」好读。输入框那一侧不同：那里越界要报，
// 因为人确实打错了一个数。
func asciiCodeClamp(code int) int {
	if code < 0 || code > 127 {
		return 0
	}
	return code
}

// asciiModeClamp 把档位收成那两档，认不得的退第一档（与各件同一条口径）。
func asciiModeClamp(mode int) int {
	if mode != asciiByChar {
		return asciiByCode
	}
	return mode
}

// asciiName 给一个码位的缩写：0–31 与 127 有，可打印那一段没有（它没有缩写可言）。
func asciiName(code int) string {
	switch {
	case code >= 0 && code < len(asciiNames):
		return asciiNames[code]
	case code == 127:
		return "DEL"
	}
	return ""
}

// asciiCaret 把控制码写成 caret 记法：^@ 到 ^_，外加 DEL 的 ^?。
//
// 串口终端、stty 与协议文档都这么写，摆出来人就无需再数「27 是第几个」；可打印那一段
// 直接回它自己，那一格本来就是人想看的字形。
func asciiCaret(code int) string {
	switch {
	case code < 32:
		return "^" + string(rune('@'+code))
	case code == 127:
		return "^?"
	}
	return string(rune(code))
}

// asciiBitsText 把码位写成八位补零、四位一组的位串。
//
// 补到八位而不是写成「11011」：这一件讲的就是一个字节里有几颗亮着，前导零是内容
// 而不是装饰（0x1B 的 0001 1011 里那两位正是「转义」那两个 bit）。
func asciiBitsText(code int) string {
	return spaceEvery(fmt.Sprintf("%08b", code), 4)
}

// parseAsciiCode 按码位读那串字：十进制，或带 0x／0b／0o 前缀，U+001B 那一种也算。
//
// 超出 0–127 报回来而不是取模：把 200 折成 72 会让人以为自己在看 ESC 其实看的是 H。
// 十进制单独走 base 10——strconv 的 base 0 会把「08」当成坏八进制而拒收，而人写
// 补零的十进制（08、09）是常事，这里没有理由替他猜成八进制。
func parseAsciiCode(text string) (int, error) {
	t := strings.Join(strings.Fields(text), "")
	if t == "" {
		return 0, fmt.Errorf("tmaitools: no code")
	}
	base := 10
	switch {
	case strings.HasPrefix(strings.ToLower(t), "u+"):
		// 剥掉「U+」直接按十六进制读，不再补 0x：base 16 认不得前缀，补上去等于解不动。
		t, base = t[2:], 16
	case strings.HasPrefix(t, "0x"), strings.HasPrefix(t, "0X"),
		strings.HasPrefix(t, "0b"), strings.HasPrefix(t, "0B"),
		strings.HasPrefix(t, "0o"), strings.HasPrefix(t, "0O"):
		base = 0
	}
	v, err := strconv.ParseInt(t, base, 32)
	if err != nil {
		return 0, fmt.Errorf("tmaitools: not a code: %w", err)
	}
	if v < 0 || v > 127 {
		return 0, fmt.Errorf("tmaitools: beyond ASCII")
	}
	return int(v), nil
}

// parseAsciiChar 把那串字读成一个字符的码位。
//
// 不 trim：空格（码位 32）也是要看的那个字，trim 一下它就没了。多于一个字则报回来——
// 取第一个等于把「想查一个却贴进一段」这个错悄悄吞掉，还给出一个像模像样的答案。
//
// 两位且以 ^ 开头的按 caret 记法解：^G 正是这一档在框里显示的样子（见 asciiCaret），
// 人不许抄自己写出来的东西就等于不许他确认「我要的就是这一颗」。单独的 ^ 仍算一个字
// （码位 94），所以这条不会与「想查脱字符本身」撞车。
func parseAsciiChar(text string) (int, error) {
	rs := []rune(text)
	if len(rs) == 0 {
		return 0, fmt.Errorf("tmaitools: no character")
	}
	if len(rs) == 2 && rs[0] == '^' {
		if c := caretCode(rs[1]); c >= 0 {
			return c, nil
		}
	}
	if len(rs) > 1 {
		return 0, fmt.Errorf("tmaitools: more than one character")
	}
	if rs[0] > 127 {
		return 0, fmt.Errorf("tmaitools: beyond ASCII")
	}
	return int(rs[0]), nil
}

// caretCode 把 caret 记法第二个那个字母换成码位：@ 到 _ 是 0–31，? 是 DEL。
// 大小写都认（^g 与 ^G 是同一颗），认不得的负数交回上面继续按普通字读。
func caretCode(r rune) int {
	switch up := unicode.ToUpper(r); {
	case '@' <= up && up <= '_':
		return int(up - '@')
	case up == '?':
		return 127
	}
	return -1
}

// AsciiToolOptions 是 ASCII 那一件的说法位。
type AsciiToolOptions struct {
	// Input 是「按码位读」那一档的输入框标题，CharInput 是「按字符读」那一档的；
	// Mode 是那一排两颗的名字，ByCode/ByChar 是两颗自己的字（前者写「数 → 字」，
	// 后者写「字 → 数」，方向就是名字里的 By）。
	Input, CharInput, Mode, ByCode, ByChar string
	// Decimal/Hex/Binary/Character/Name 是五行读数的标签；Printable 是 Name 那行
	// 在可打印那一段的回答。
	Decimal, Hex, Binary, Character, Name, Printable string
	// Grid 是那一排控制码方格的小标题；每格自己的无障碍名是「27 ESC」那一种。
	Grid string
	// Copy 是每行末尾那颗钮的字；Bad 是数读不出来，Many 是敲了不止一个字，
	// Wide 是超出那 128 个。
	Copy, Bad, Many, Wide string
	// Hint 是那一句「两档各吃什么」的说明，留空就不摆。
	Hint string
}

// AsciiTool 把一个 ASCII 码位摊成十进制、十六进制、位串、字形与缩写。
//
// code 与 mode 都归宿主：前者是要看的那一个码位（0–127，越界退 NUL），后者是框里那串
// 字按码位读还是按字符读——与 BCD、varint、URL 同一条口径，人挑的读法不该在换页重装时
// 掉回第一档。五行读数一律现算、不写回宿主：改 code 的只有输入框与下面那一排方格，
// 改 mode 的只有那两颗档位钮。
//
// 下面那一排把 33 颗控制码摆成可点的方格（八颗一行，DEL 跟在末行后面）：查控制字符
// 的人多半是手里正有一颗不认识的字节，与其让他先数出 27 再来查，不如让他点一下。
// 每格的 glyph 是 caret 写法、无障碍名是「27 ESC」——图标规范 A 档要的那句话在这里。
func AsciiTool(label string, code *int, mode *int, o AsciiToolOptions) ui.Element {
	if label == "" || code == nil || mode == nil {
		panic(fmt.Sprintf("tmaitools: AsciiTool %q needs a label and both bound pointers", label))
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	word(&o.Input, "Code")
	word(&o.CharInput, "Character")
	// 档位一排的名字与 BCD、varint、URL 同用一个「Direction」：那几件也是两颗之间
	// 换方向。别另起一句「Read as」——进制那件已经占了它，宿主一张词表译不成两处。
	word(&o.Mode, "Direction")
	word(&o.ByCode, "Number → character")
	word(&o.ByChar, "Character → number")
	word(&o.Decimal, "Dec")
	word(&o.Hex, "Hex")
	word(&o.Binary, "Bin")
	word(&o.Character, "Char")
	word(&o.Name, "Name")
	word(&o.Printable, "printable")
	word(&o.Grid, "Control codes")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a code (0–127, or 0x 0b 0o)")
	word(&o.Many, "one character only")
	word(&o.Wide, "beyond ASCII (0–127)")

	*code = asciiCodeClamp(*code)
	*mode = asciiModeClamp(*mode)
	num := kit.MirrorPtr(code)
	sel := kit.MirrorPtr(mode)
	text := ui.NewSignal(asciiText(*code, *mode))
	bad := ui.NewSignal("")

	// 宿主在别处改了码位，框里那串字按当前档位重写；换档也重写，因为两档写法不同。
	ui.Watch(num.Get, func(v, _ int) {
		text.Set(asciiText(v, sel.Peek()))
		bad.Set("")
	})
	ui.Watch(sel.Get, func(m, _ int) {
		text.Set(asciiText(num.Peek(), m))
		bad.Set("")
	})

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			// 标题随档位换：对着一格写着 Code 的框敲一个 A，人会先怀疑自己打错了。
			// 整格重装而不是只换字，因为 face 的标题是画进去的定值。
			ui.DynamicOn(sel.Get, func(m int) {
				caption := o.Input
				if asciiModeClamp(m) == asciiByChar {
					caption = o.CharInput
				}
				face(caption, func() {
					in := fieldText(text, caption)
					in.OnChange(func() {
						v, err := parseAscii(text.Peek(), sel.Peek())
						if err != nil {
							bad.Set(asciiComplain(err, o))
							return
						}
						num.Set(v)
						bad.Set("")
					})
				})
			})
			face(o.Mode, func() {
				picker("tmaitools-ascii-mode", []string{o.ByCode, o.ByChar},
					[]int{asciiByCode, asciiByChar}, sel, func(m int) { sel.Set(m) })
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			readout(o.Decimal, func() string { return strconv.Itoa(num.Get()) }, o.Copy)
			readout(o.Hex, func() string { return fmt.Sprintf("0x%02X", num.Get()) }, o.Copy)
			readout(o.Binary, func() string { return asciiBitsText(num.Get()) }, o.Copy)
			readout(o.Character, func() string { return asciiCaret(num.Get()) }, o.Copy)
			readout(o.Name, func() string {
				if n := asciiName(num.Get()); n != "" {
					return n
				}
				return o.Printable
			}, o.Copy)
			face(o.Grid, func() {
				// 八颗一行、从 0 数起：控制码表都是这么排的，四位一组数 bit 也刚好对上。
				// 点一格只写码位，不写回那串字——框里的草稿由上面那条 Watch 重写。
				ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					for row := 0; row < 4; row++ {
						ui.Row().Key(fmt.Sprintf("tmaitools-ascii-%d", row)).
							Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
							for i := row * 8; i < row*8+8; i++ {
								asciiCell(i, num)
							}
							if row == 3 {
								asciiCell(127, num)
							}
						})
					}
				})
			})
		})
	})
	return root
}

// asciiCell 画一颗控制码方格：亮不灭，点它就把那个码位交给宿主。
//
// 无障碍名是「27 ESC」两样都给——只给缩写则读屏的人数不清位次，只给数字则念不出它是谁。
func asciiCell(code int, num *ui.Signal[int]) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	name := fmt.Sprintf("%d %s", code, asciiName(code))
	cell(name, func() string { return asciiCaret(code) },
		func() bool { return num.Get() == code }, t.Space(6),
		func() { num.Set(code) })
}

// asciiText 按档位把码位写成框里那串字：数那一档写十进制，字那一档写字形本身。
//
// 控制码在字那一档写 caret 记法：框里摆一个看不见的 NUL 与摆一个空框是一样的，
// 而 caret 记法至少还说得清此刻选的是哪一颗。
func asciiText(code, mode int) string {
	if asciiModeClamp(mode) == asciiByChar {
		return asciiCaret(asciiCodeClamp(code))
	}
	return strconv.Itoa(asciiCodeClamp(code))
}

// parseAscii 按档位把框里那串字交给对应的解法，好让上面只有一条写回的路。
func parseAscii(text string, mode int) (int, error) {
	if asciiModeClamp(mode) == asciiByChar {
		return parseAsciiChar(text)
	}
	return parseAsciiCode(text)
}

// asciiComplain 把解不出来的那几种分成三句话：越界、敲多了字、根本不是一个数。
//
// 标准库那两个错串（strconv 的 ErrSyntax）里带着引号与「invalid syntax」，直接摆上去
// 既不好读也翻不了译，所以在这里换成语义化的那三句 o 给的说法。
func asciiComplain(err error, o AsciiToolOptions) string {
	msg := err.Error()
	switch {
	case strings.HasSuffix(msg, "beyond ASCII"):
		return o.Wide
	case strings.HasSuffix(msg, "more than one character"):
		return o.Many
	}
	return o.Bad
}
