package tmaitools

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件拆 OPC UA 的节点 ID：那一串 ns=2;s=Device.Temperature 里，命名空间是几、
// 值是哪一个、用的是哪一种形式。
//
// 形式只有四种（数值、字符、GUID、不透明串），所以拆得出与拆不出是个明确的事，
// 适合报错而不是猜。不内置 ns0 的那张 well-known 编号表：各家栈对 2258 这类号的
// 支持并不齐，摆一个「规范里有」的名字反而会让人照着写一段跑不通的代码。

// opcuaNid 是一串节点 ID 拆开后的那几个数。
//
// 值一律留成字：i= 的那串十进制与 b= 的那串 base64 都不该在这一步变成别的形态，
// 人要抄回去的正是屏上那一串。svr 是服务器索引，没写就留空。ns 与 nsu 是同一件事的
// 两种写法（索引 / URI），谁来了就填谁，另一个留空。
type opcuaNid struct {
	kind, ns, nsu, id, svr string
	ok                     bool
}

// opcuaParse 拆一串节点 ID。认不得的回零值（ok 为 false），不回半个结果。
//
// 前缀只认 svr=、ns= 与 nsu= 三个键，认出第一个不是它们的段起、把剩下所有段用分号接回去
// 才是 id：s= 的字符串 id 里本来就允许分号（ns=2;s=a;b 是一个 id 而不是两个）。
// 值按第一个等号切，所以 id 里带等号也照样留全。前缀大小写都认，因为 URL 与手册各写一种。
func opcuaParse(text string) opcuaNid {
	txt := strings.TrimSpace(text)
	if txt == "" {
		return opcuaNid{}
	}
	var out opcuaNid
	segs := strings.Split(txt, ";")
	i := 0
	for ; i < len(segs); i++ {
		k, v, found := strings.Cut(segs[i], "=")
		key := strings.ToLower(k)
		if !found || (key != "svr" && key != "ns" && key != "nsu") {
			break
		}
		if key == "nsu" {
			// 命名空间 URI 里本来就有等号与冒号，不该按数字验；它是原样抄回的东西。
			if v == "" {
				return opcuaNid{}
			}
			out.nsu = v
			continue
		}
		// 两个索引都是无符号数：写得进负号或空格的一定是打错了，而不是「先空着」。
		if !allDigits(v) {
			return opcuaNid{}
		}
		if key == "svr" {
			out.svr = v
		} else {
			out.ns = v
		}
	}
	if i >= len(segs) {
		return opcuaNid{}
	}
	k, v, found := strings.Cut(strings.Join(segs[i:], ";"), "=")
	if !found || v == "" {
		return opcuaNid{}
	}
	switch strings.ToLower(k) {
	case "i":
		if !allDigits(v) {
			return opcuaNid{}
		}
	case "s":
	case "g":
		if !opcuaGUID(v) {
			return opcuaNid{}
		}
	case "b":
		if !opcuaBase64(v) {
			return opcuaNid{}
		}
	default:
		return opcuaNid{}
	}
	out.kind, out.id, out.ok = strings.ToLower(k), v, true
	return out
}

// allDigits 说这串是不是一个十进制数：空串不算，带符号也不算——命名空间与索引
// 在报文里都是无符号数，写得出负号的一定是打错了。
func allDigits(v string) bool {
	if v == "" {
		return false
	}
	for _, r := range v {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// opcuaGUID 验 8-4-4-4-12 那五个十六进制段：段内的字必须全是十六进制，
// 只数长度会把 "gggggggg-…" 也放过去。
func opcuaGUID(v string) bool {
	groups := strings.Split(v, "-")
	if len(groups) != 5 {
		return false
	}
	for i, g := range groups {
		want := [5]int{8, 4, 4, 4, 12}[i]
		if len(g) != want {
			return false
		}
		for _, r := range g {
			switch {
			case r >= '0' && r <= '9', r >= 'a' && r <= 'f', r >= 'A' && r <= 'F':
			default:
				return false
			}
		}
	}
	return true
}

// opcuaBase64 验不透明串那一段的字：两种字母表都认（标准与 URL 安全），
// 补位的 = 只认结尾那几个。不数长度——各家栈发的串有带补位也有不带的，
// 卡长度会把真 id 报成假的；要不要解码是宿主的事。
func opcuaBase64(v string) bool {
	end := len(v)
	for end > 0 && v[end-1] == '=' {
		end--
	}
	if end == 0 {
		return false
	}
	for i, r := range v {
		switch {
		case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z', r >= '0' && r <= '9',
			r == '+', r == '/', r == '-', r == '_':
		case r == '=' && i >= end:
		default:
			return false
		}
	}
	return true
}

// opcuaKind 把形式的字母换成规范里那个名字。四个都是专名，不过译钩子——
// 与 Varint、ASCII 那些同一口径：屏上的字与文档、代码里的是同一个。
func opcuaKind(kind string) string {
	switch kind {
	case "i":
		return "Numeric"
	case "s":
		return "String"
	case "g":
		return "GUID"
	case "b":
		return "Opaque"
	}
	return ""
}

// OpcuaNidToolOptions 是节点 ID 那一件的说法位。
type OpcuaNidToolOptions struct {
	// Input 是那一格的标题，Kind/Ns/Id/Svr 是四行读数的标签。
	Input, Kind, Ns, Id, Svr string
	// NsZero 是那句「没写命名空间就是 0」，只在串里确实没写时画；NsUri 是那句
	// 「给的是 URI，得拿服务器的数组去换索引」，只在 nsu= 那种写法下画。
	NsZero, NsUri string
	// Copy 是每行末尾那颗钮的字，Bad 是「这串不是节点 ID」。
	Copy, Bad string
	// Hint 是那句关于形式与保留命名空间的交代，整句由宿主给，留空就不画。
	Hint string
}

// OpcuaNidTool 把一串节点 ID 拆成形式、命名空间与值，并给出可以抄回去的那几个字。
//
// nid 归宿主：多半是从浏览树、订阅表或地址栏里带过来的那一串，不是这一件能定的。
// 三行读数全是现拆的，一个字都不写回输入格——把人粘进来的串「顺手规范一下」
// 正是查不到节点时最难往回找的那一类改动。
func OpcuaNidTool(label string, nid *string, o OpcuaNidToolOptions) ui.Element {
	if label == "" || nid == nil {
		panic(fmt.Sprintf("tmaitools: OpcuaNidTool %q needs a label and a bound pointer", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "Node id")
	word(&o.Kind, "Type")
	word(&o.Ns, "Namespace")
	word(&o.Id, "Identifier")
	word(&o.Svr, "Server index")
	word(&o.NsZero, "no namespace in the string, so it is 0")
	word(&o.NsUri, "nsu= gives a URI, not an index; the server's namespace array holds the number")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a node id (ns=2;i=42)")

	src := kit.MirrorPtr(nid)
	bad := ui.NewSignal("")
	// 口径同主题、LRC 那两格：只在事件里报，空着那格不算错——那是还没打字。
	ui.Watch(src.Get, func(v, _ string) {
		if strings.TrimSpace(v) == "" || opcuaParse(v).ok {
			bad.Set("")
			return
		}
		bad.Set(o.Bad)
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
			ui.DynamicOn(src.Get, func(text string) {
				got := opcuaParse(text)
				if !got.ok {
					return
				}
				name := opcuaKind(got.kind)
				// note 是那行小字：两种「命名空间没给成数字」的说法共用一套样式。
				note := func(text string) {
					kit.Muted(text).Style(s.Width(s.Fill), s.SingleLine(true),
						s.Ellipsis("…"), s.FontSize(t.Rem(0.72)))
				}
				paneColumn(1, func() {
					readout(o.Kind, func() string { return name }, o.Copy)
					// URI 那一行会折：一条命名空间 URI 比面板宽是常态，
					// 单行省略号会让人以为串被截断了，而抄回去的正是完整那一份。
					if got.nsu != "" {
						wideReadout(o.Ns, func() string { return got.nsu }, o.Copy)
					} else {
						readout(o.Ns, func() string {
							if got.ns == "" {
								return "0"
							}
							return got.ns
						}, o.Copy)
					}
					wideReadout(o.Id, func() string { return got.id }, o.Copy)
					if got.svr != "" {
						readout(o.Svr, func() string { return got.svr }, o.Copy)
					}
					switch {
					case got.nsu != "":
						note(o.NsUri)
					case got.ns == "":
						note(o.NsZero)
					}
				})
			})
		})
	})
	return root
}
