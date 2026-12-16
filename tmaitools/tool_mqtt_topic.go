package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 这一件管 MQTT 的主题：把一层层拆开数给你看，再判一个订阅过滤器能不能命中那个主题，
// 顺带把「为什么没命中」那几条常见写错的说法挡在前面。
//
// 订阅端写错一个通配符是安静的——broker 不报错，只是永远收不到消息。所以这一件把
// 规范里那几条硬规则逐句说出来，而不是只回一句「不对」。匹配走规范那条：
// 首层的 + 与 # 不命中 $ 开头的主题，# 命中它自己所在的那一层及其下所有层。

// mqttLevels 数一格里有几层：按 / 拆开，所以尾斜杠也是一层空的。
// 空串算零层——那一格还没打字，不是「一层都没有」。
func mqttLevels(text string) int {
	if text == "" {
		return 0
	}
	return len(strings.Split(text, "/"))
}

// mqttMatches 判过滤器能不能命中主题。
//
// 三条来自规范：首层是通配符时不命中 $ 开头的主题（broker 的统计留给管理员），
// # 吃掉剩下所有层且包含它自己那一层（sport/# 命中 sport），+ 只吃一层。
// 两格任一为空就回 false：空主题与空过滤器都不是能发的东西，不该报「命中」。
func mqttMatches(filter, topic string) bool {
	if filter == "" || topic == "" {
		return false
	}
	fl, tl := strings.Split(filter, "/"), strings.Split(topic, "/")
	if strings.HasPrefix(topic, "$") && (fl[0] == "+" || fl[0] == "#") {
		return false
	}
	for i, f := range fl {
		if f == "#" {
			return true
		}
		if i >= len(tl) {
			return false
		}
		if f == "+" {
			continue
		}
		if f != tl[i] {
			return false
		}
	}
	return len(fl) == len(tl)
}

// mqttFault 把一格读成第一句该说的话，没问题就回空字。
//
// 只回一句：面板上那一行报错是给人照着改的，四句一起报等于没报。次序按「先撞先改」排——
// 空的层与半截的通配符是打字时立刻出现的，$ 与主题里带通配符是概念上的错，往后放。
func mqttFault(text string, filter bool, o MqttTopicToolOptions) string {
	if text == "" {
		return ""
	}
	if !filter && strings.ContainsAny(text, "+#") {
		return o.NoWildcard
	}
	for _, seg := range strings.Split(text, "/") {
		switch {
		case seg == "":
			return o.EmptyLevel
		case strings.Contains(seg, "+") && seg != "+":
			return o.PlusLevel
		case strings.Contains(seg, "#") && seg != "#":
			return o.HashLevel
		}
	}
	if i := strings.Index(text, "#"); i >= 0 && i != len(text)-1 {
		return o.HashEnd
	}
	if strings.HasPrefix(text, "$") && !strings.HasPrefix(text, "$SYS/") {
		return o.Dollar
	}
	return ""
}

// MqttTopicToolOptions 是主题那一件的说法位。
type MqttTopicToolOptions struct {
	// Topic 是那一格（要发的主题）的标题，Filter 是订阅过滤器那一格。
	Topic, Filter string
	// Levels 是层数那行，Bytes 是 UTF-8 字节数那行——两者都要抄，所以各带一颗钮。
	Levels, Bytes string
	// MatchYes 与 MatchNo 是命中与否那两句，两格都填了才画其中一句。
	MatchYes, MatchNo string
	// 四句通配符的规则与一句「主题里不带通配符」，全按各条错法分开写：
	// 合并成一句「写法不对」会让人去查拼写而不是去查那一个字符。
	EmptyLevel, PlusLevel, HashLevel, HashEnd, Dollar, NoWildcard string
	// Copy 是每行末尾那颗钮的字，Hint 是那句关于 65535 与保留前缀的交代，留空就不画。
	Copy, Hint string
}

// MqttTopicTool 把一个主题与一个订阅过滤器拆开数层、判命中，并说出写错在哪一层。
//
// 两个指针都归宿主：主题多半是从消息列表里点来的，过滤器是订阅表单里那一串，
// 两边都不该由这一件替你填。读数全是现算的，一个字都不写回输入格。
func MqttTopicTool(label string, topic, filter *string, o MqttTopicToolOptions) ui.Element {
	if label == "" || topic == nil || filter == nil {
		panic(fmt.Sprintf("tmaitools: MqttTopicTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Topic, "Topic")
	word(&o.Filter, "Filter")
	word(&o.Levels, "Levels")
	word(&o.Bytes, "Bytes")
	word(&o.MatchYes, "the filter matches that topic")
	word(&o.MatchNo, "the filter does not match that topic")
	word(&o.EmptyLevel, "an empty level (two slashes in a row, or a trailing one)")
	word(&o.PlusLevel, "+ has to fill a whole level")
	word(&o.HashLevel, "# has to fill a whole level")
	word(&o.HashEnd, "# has to be the last level")
	word(&o.Dollar, "topics starting with $ are reserved; use $SYS/ for broker stats")
	word(&o.NoWildcard, "+ and # belong to a filter, not to a published topic")
	word(&o.Copy, "Copy")

	src := kit.MirrorPtr(topic)
	flt := kit.MirrorPtr(filter)
	bad := ui.NewSignal("")
	// 一句报错两格合用：先问主题再问过滤器——主题多半是从别处带来的，
	// 那一句错了先改它，过滤器是本件里正在打的那一串。
	ask := func(top, sub string) string {
		if got := mqttFault(top, false, o); got != "" {
			return got
		}
		return mqttFault(sub, true, o)
	}
	// 口径同 CRC、dump 那几件：报错只在事件里写，绘制轮里 Set 会拖成一边画一边改态。
	ui.Watch(src.Get, func(v, _ string) { bad.Set(ask(v, flt.Peek())) })
	ui.Watch(flt.Get, func(v, _ string) { bad.Set(ask(src.Peek(), v)) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Topic, func() { fieldText(src, o.Topic) })
			face(o.Filter, func() { fieldText(flt, o.Filter) })
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 两行数是现算的：主题里一个汉字是三字节，按字符数报会小于报文里那个数，
			// 而 65535 那条限的正是字节。空着不画——那是还没打字，不是零层。
			ui.DynamicOn(src.Get, func(v string) {
				if v == "" {
					return
				}
				n, size := mqttLevels(v), len(v)
				paneColumn(1, func() {
					readout(o.Levels, func() string { return strconv.Itoa(n) }, o.Copy)
					readout(o.Bytes, func() string { return strconv.Itoa(size) }, o.Copy)
				})
			})
			// 命中与否只在两格都填了之后说：只填过滤器时问的是「它会收到什么」，
			// 而不是「它像不像话」，这时候报一句「不命中」是给人指错方向。
			// 一格一个数，所以两格一起现问（getter 只回一个值，包成一对）。
			ui.DynamicOn(func() mqttPair { return mqttPair{src.Get(), flt.Get()} },
				func(p mqttPair) {
					if p.topic == "" || p.filter == "" {
						return
					}
					kit.Muted(sayBool(mqttMatches(p.filter, p.topic), o.MatchYes, o.MatchNo)).
						Style(s.Width(s.Fill), s.MaxLines(2), s.Ellipsis("…"),
							s.FontSize(t.Rem(0.72)))
				})
		})
	})
	return root
}

// mqttPair 是把两格打包给一次现算的那个数：分开各问一格会出现
// 「主题换了、那句判定还按旧过滤器说」的半帧。
type mqttPair struct{ topic, filter string }

// sayBool 挑两句里的那一句：命中与否是两个数一样的东西，各占一个字段太散。
func sayBool(yes bool, a, b string) string {
	if yes {
		return a
	}
	return b
}
