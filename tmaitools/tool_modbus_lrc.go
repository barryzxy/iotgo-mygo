package tmaitools

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件算 Modbus ASCII 的 LRC：把一帧载荷的校验字节算出来，再把整行拼好；
// 反着也走——粘一整行进来，看它带的 LRC 与字节对不对得上。
//
// 它不并进 CRC 那一件：RTU 用 CRC、ASCII 用 LRC 是两套算法，而 ASCII 还要多吐
// 一行带冒号的字。两格各管一头，第一格是「我要发」，第二格是「我收到了」。

// mbLrc 是 LRC 那一个字节：逐字节相加（溢出丢掉），再取补。
//
// 规范写的是 two's complement，与「~sum + 1」是同一件事——各家库也都这么写。
// 用 byte 累加天然丢掉进位，所以不必再 & 0xFF。
func mbLrc(bs []byte) byte {
	var sum byte
	for _, b := range bs {
		sum += b
	}
	return ^sum + 1
}

// mbHexRun 把字节连成一串不带空格的十六进制：ASCII 帧里就是这个样子。
// 与 hexAll（成对之间留一格空，给人读）各管一处，别混用。
func mbHexRun(bs []byte) string {
	var b strings.Builder
	for _, x := range bs {
		fmt.Fprintf(&b, "%02X", x)
	}
	return b.String()
}

// mbCheck 拆一帧带回校验字节的字：交回帧里带的那一个与按前面算出的那一个。
//
// 少于两个字节就回 false——连从站地址与校验都凑不齐，那一格该说的话由报错去讲，
// 而不是拿一个空切片算出个像模像样的 00。
func mbCheck(bs []byte) (got, want byte, ok bool) {
	if len(bs) < 2 {
		return 0, 0, false
	}
	return bs[len(bs)-1], mbLrc(bs[:len(bs)-1]), true
}

// ModbusLrcToolOptions 是 LRC 那一件的说法位。
type ModbusLrcToolOptions struct {
	// Input 是载荷那一格的标题，Verify 是要校验的那一整行的标题。
	Input, Verify string
	// LRC 是算出来的那一个字节，With 是把它接到载荷后面，Line 是 ASCII 那一行。
	LRC, With, Line string
	// Tail 是那句「CR 与 LF 由驱动补上」，只在画了整行之后跟着画。
	Tail string
	// Computed 与 InFrame 是校验那两行的标签，Match 是「对得上」那一句。
	Computed, InFrame, Match string
	// Mismatch 含两个 %02X：算出来的与帧里带的。
	Mismatch string
	// Copy 是每行末尾那颗钮的字，Bad 是「这串读不出字节」，
	// Short 是「这一帧太短，连校验字节都没有」。
	Copy, Bad, Short string
	// Hint 是那句关于 RTU 与 ASCII 各用哪种校验的交代，整句由宿主给，留空就不画。
	Hint string
}

// ModbusLrcTool 由一帧载荷算出 LRC 与整行，或由一整行反查它的 LRC 对不对。
//
// 两个指针都归宿主：载荷是从站上要发的字节，行是抓包里那一串，都不是这一件能替人定的。
// 读数全是现算的，一个字都不写回输入格——把人粘进来的那串「错的」悄悄改成能过校验的，
// 正是查错时最不该发生的事。
func ModbusLrcTool(label string, hex, frame *string, o ModbusLrcToolOptions) ui.Element {
	if label == "" || hex == nil || frame == nil {
		panic(fmt.Sprintf("tmaitools: ModbusLrcTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Payload bytes")
	word(&o.Verify, "Frame to check")
	word(&o.LRC, "LRC")
	word(&o.With, "Bytes with LRC")
	word(&o.Line, "ASCII line")
	word(&o.Tail, "the ASCII driver ends the line with CR and LF")
	word(&o.Computed, "Computed LRC")
	word(&o.InFrame, "LRC in the frame")
	word(&o.Match, "the frame's LRC matches its bytes")
	word(&o.Mismatch, "%02X computed, %02X in the frame")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a hex byte string")
	word(&o.Short, "a frame needs at least an address and an LRC")

	src := kit.MirrorPtr(hex)
	line := kit.MirrorPtr(frame)
	bad := ui.NewSignal("")

	// 两格合用一颗报错信号：同时报两句就指不清该改哪一格。先问载荷，再问那一行——
	// 行是次要的插槽，空着时这一件只干算 LRC 那半件事。
	ask := func(payload, whole string) string {
		if !blank(payload) {
			if _, err := parseHexBytes(payload); err != nil {
				return o.Bad
			}
		}
		if blank(whole) {
			return ""
		}
		bs, err := parseHexBytes(whole)
		if err != nil {
			return o.Bad
		}
		got, want, ok := mbCheck(bs)
		if !ok {
			return o.Short
		}
		if got != want {
			return say(o.Mismatch, want, got)
		}
		return ""
	}
	// 口径同 CRC、dump 那几件：报错只在事件里写，绘制轮里 Set 会拖成一边画一边改态。
	ui.Watch(src.Get, func(v, _ string) { bad.Set(ask(v, line.Peek())) })
	ui.Watch(line.Get, func(v, _ string) { bad.Set(ask(src.Peek(), v)) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() { fieldText(src, o.Input) })
			face(o.Verify, func() { fieldText(line, o.Verify) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 载荷那一侧现算：parseHexBytes 边打字边给前面的字节，所以半个字节的
			// 那一路也照旧画出已凑齐的部分，与 dump 件同一口径。
			ui.DynamicOn(src.Get, func(v string) {
				bs, err := parseHexBytes(v)
				if err != nil || len(bs) == 0 {
					return
				}
				last := mbLrc(bs)
				// 另起一片再接上那一个字节：直接 append 会写进宿主切片的尾部容量，
				// 两行读数与整行共用同一份，谁先算谁就把后面那半截定死了。
				full := make([]byte, len(bs)+1)
				copy(full, bs)
				full[len(bs)] = last
				paneColumn(1, func() {
					readout(o.LRC, func() string { return fmt.Sprintf("%02X", last) }, o.Copy)
					readout(o.With, func() string { return hexAll(full) }, o.Copy)
					wideReadout(o.Line, func() string { return ":" + mbHexRun(full) }, o.Copy)
					kit.Muted(o.Tail).Style(s.Width(s.Fill), s.SingleLine(true),
						s.Ellipsis("…"), s.FontSize(t.Rem(0.72)))
				})
			})
			// 粘进来的整行另算一组：两行摆出来才看得出是哪一位错了，
			// 只报「不对」会让人去改载荷而不是去改那一帧。
			ui.DynamicOn(line.Get, func(v string) {
				bs, err := parseHexBytes(v)
				if err != nil {
					return
				}
				got, want, ok := mbCheck(bs)
				if !ok {
					return
				}
				paneColumn(1, func() {
					readout(o.Computed, func() string { return fmt.Sprintf("%02X", want) }, o.Copy)
					readout(o.InFrame, func() string { return fmt.Sprintf("%02X", got) }, o.Copy)
					if got == want {
						kit.Muted(o.Match).Style(s.Width(s.Fill), s.SingleLine(true),
							s.Ellipsis("…"), s.FontSize(t.Rem(0.72)))
					}
				})
			})
		})
	})
	return root
}
