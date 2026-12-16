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

// hexRow 是 dump 的一行：这一段的第一个字节在哪、那几个字节的十六进制、以及可打印那份。
//
// Hex 里只留单个空格与每八位一道组间空，为的是抄出去还能粘回本件；对齐交给画它的那一行，
// 因为对齐是这一屏的事，不是这份数据的事。
type hexRow struct {
	Off   int
	Hex   string
	ASCII string
}

// hexVal 认一个十六进制字符，认不得返回 -1。
//
// 不写十六进制字母表以外的账：u、n、x 这些长得像前缀的字母都归调用方按分隔符处理。
func hexVal(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10
	}
	return -1
}

// parseHexBytes 从一串字里抠出字节：粘进来的表与逐字节写的串都认。
//
// 空白、冒号、逗号、分号、短横、下划线一律当分隔；0x 前缀里的 x 顺手把刚记下的那个 0
// 退回去。报错时已凑齐的字节照样交回——边打字边看 dump 的人要的是「前面这些还对」，
// 而不是整屏忽然空掉。剩半个字节也算错，那半个字说不清是哪个数。
func parseHexBytes(text string) ([]byte, error) {
	var (
		out    []byte
		nib    = -1
		bad    rune
		sawBad bool
		odd    bool
	)
	for _, r := range text {
		switch {
		case r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == ':' || r == ',' || r == ';' || r == '-' || r == '_':
			continue
		case r == 'x' || r == 'X':
			if nib == 0 {
				nib = -1
				continue
			}
		}
		v := hexVal(r)
		if v < 0 {
			if !sawBad {
				bad, sawBad = r, true
			}
			continue
		}
		if nib < 0 {
			nib = v
			continue
		}
		out = append(out, byte(nib<<4|v))
		nib = -1
	}
	if nib >= 0 {
		odd = true
	}
	switch {
	case sawBad:
		return out, fmt.Errorf("tmaitools: %q is not a hex digit", bad)
	case odd:
		return out, fmt.Errorf("tmaitools: %d hex digits, want pairs", len(out)*2+1)
	}
	return out, nil
}

// dumpColumns 把每行的字节数收成 8、16、24、32 四档。
//
// 只这几档：一行的十六进制宽度按字节数算，卡在 13 位这类数上会把 ASCII 那栏挤到
// 面板外，而抄表的人数的就是「第几行第几位」。留空当 16，那是最通用的一档。
func dumpColumns(n int) int {
	switch {
	case n <= 0:
		return 16
	case n <= 8:
		return 8
	case n <= 16:
		return 16
	case n <= 24:
		return 24
	}
	return 32
}

// dumpWidth 是一行十六进制占满几列，ASCII 那栏就从这个数后面起笔。
//
// 每位两个字符加一个空格，另外每八位补一道组间空——面板窄的时候把 Columns 调到 8，
// 栏位照样对齐，靠的就是这个数跟着走。
func dumpWidth(columns int) int {
	n := dumpColumns(columns)
	return n*3 + n/8
}

// dumpRows 把字节切成每行 dumpColumns 个，最后一行短也没关系。
func dumpRows(bs []byte, columns int) []hexRow {
	n := dumpColumns(columns)
	out := make([]hexRow, 0, (len(bs)+n-1)/n)
	for at := 0; at < len(bs); at += n {
		end := at + n
		if end > len(bs) {
			end = len(bs)
		}
		var h, a strings.Builder
		for i, b := range bs[at:end] {
			if i > 0 && i%8 == 0 {
				h.WriteByte(' ')
			}
			fmt.Fprintf(&h, "%02X ", b)
			a.WriteString(asciiByte(b))
		}
		out = append(out, hexRow{Off: at, Hex: strings.TrimRight(h.String(), " "), ASCII: a.String()})
	}
	return out
}

// asciiByte 是可打印那份的一个字符：0x20 到 0x7e 原样，其余一个点。
//
// 控制字符不能真画出来——一个 \r 在框里是什么都没有，读的人以为少了个字节。点也不带
// 语义，它只说「这一位不是能打印的字」。
func asciiByte(b byte) string {
	if b < 0x20 || b > 0x7e {
		return "."
	}
	return string(rune(b))
}

// asciiRun 把整串写成可打印那份，抄出去就是剥掉控制字符的正文。
func asciiRun(bs []byte) string {
	var b strings.Builder
	for _, x := range bs {
		b.WriteString(asciiByte(x))
	}
	return b.String()
}

// hexAll 把整串写成「两位一组、空格断开」，粘回本件或别的工具都认。
func hexAll(bs []byte) string {
	var b strings.Builder
	for _, x := range bs {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		fmt.Fprintf(&b, "%02X", x)
	}
	return b.String()
}

// HexDumpToolOptions 是十六进制 dump 的说法位。
type HexDumpToolOptions struct {
	// Input 是输入框的标题，Rows 是那一叠行的标题。
	Input, Rows string
	// Bytes/Frame/ASCII 是三行读数的标签，Frame 抄的是整份字节，ASCII 抄的是正文。
	Bytes, Frame, ASCII string
	// Copy 是每行末尾那颗钮的字，Empty 是还没抠出字节那句，Bad 是「这串读不出字节」。
	Copy, Empty, Bad string
	// Columns 是每行几个字节，留空当 16，别的数往上进到 8 的整组。
	Columns int
}

// HexDumpTool 把一串十六进制摆成「偏移 | 字节 | 正文」那种老式 dump。
//
// text 归宿主，存的是十六进制那一份而不是 []byte：面板重装、宿主换页都只搬字符串，
// 而粘进来的帧本来就是一段字。每行的复制钮抄走的只有那几位字节，抄回去还能再解一次——
// 整行（带着 ASCII 栏）粘回来是解不开的，所以不承诺那个。
func HexDumpTool(label string, text *string, o HexDumpToolOptions) ui.Element {
	if label == "" || text == nil {
		panic(fmt.Sprintf("tmaitools: HexDumpTool %q needs a label and a bound string", label))
	}
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	word(&o.Input, "Hex")
	word(&o.Rows, "Dump")
	word(&o.Bytes, "Bytes")
	word(&o.Frame, "Frame")
	word(&o.ASCII, "ASCII")
	word(&o.Copy, "Copy")
	word(&o.Empty, "Nothing to dump yet")
	word(&o.Bad, "not a hex byte string")

	src := kit.MirrorPtr(text)
	bad := ui.NewSignal("")
	// 报错只在事件里写：绘制轮里 Set 会把这一页拖成一边画一边改状态。
	ui.Watch(src.Get, func(v, _ string) {
		_, err := parseHexBytes(v)
		if err != nil {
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
			face(o.Rows, func() {
				ui.DynamicOn(src.Get, func(v string) {
					bs, _ := parseHexBytes(v)
					rows := dumpRows(bs, o.Columns)
					if len(rows) == 0 {
						kit.Muted(o.Empty).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"))
						return
					}
					w := dumpWidth(o.Columns)
					ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						for _, r := range rows {
							line := r
							name := fmt.Sprintf("%04X", line.Off)
							ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)),
								s.Align(s.Center)).Children(func() {
								ui.Text(name).Style(s.Width(t.Space(8)), s.Shrink(0),
									s.Font("monospace"), s.FontSize(t.Rem(0.75)),
									s.TextColor(s.Palette.TextMuted))
								ui.Text(fmt.Sprintf("%-*s  %s", w, line.Hex, line.ASCII)).
									Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"),
										s.Font("monospace"), s.TextColor(s.Palette.Text))
								button.CopyButton(o.Copy, func() string { return line.Hex }).
									Style(s.Shrink(0)).Label(name + " " + o.Copy)
							})
						}
					})
					readout(o.Bytes, func() string { return strconv.Itoa(len(bs)) }, o.Copy)
					readout(o.Frame, func() string { return hexAll(bs) }, o.Copy)
					readout(o.ASCII, func() string { return asciiRun(bs) }, o.Copy)
				})
			})
		})
	})
	return root
}
