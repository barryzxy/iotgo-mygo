package tmaitools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cidrMaxBits 是 IPv4 前缀能取到的最大位数，也是越界时收成哪一档的边界。
const cidrMaxBits = 32

// cidrBitsClamp 把宿主给的前缀长度收成 0–32。
//
// 不 panic 也不报错：那只是个还没填完的框，越界的读数退到最近的合法值，
// 与 radixOf、bcdModeClamp 对越界输入同一条口径。
func cidrBitsClamp(bits int) int {
	switch {
	case bits < 0:
		return 0
	case bits > cidrMaxBits:
		return cidrMaxBits
	}
	return bits
}

// netIPv4Octets 是点分四段那个「四」。
const netIPv4Octets = 4

// parseIPv4 读回一个点分四段的 IPv4 地址。
//
// 只吃四段点分十进制：主机名要 DNS、缩写形式（"10.1"）各家解释不一、IPv6 是另一件
// 事——把这三样都算进来就不是「子网速算」而是重造 net.ParseIP 了，而它同样不猜缩写。
//
// 前导零放行（010 读作 10）：设备的网页与串口回显常把每段补成三位，一个连自己设备
// 印出来的字都读不进去的计算器没有意义。net.ParseIP 在 1.17 起拒绝这种写法，是为了
// 挡八进制歧义带来的安全误判；本件没有「放行会让人受损失」的那条路径，所以按能用优先。
func parseIPv4(text string) (uint32, error) {
	t := strings.TrimSpace(text)
	if t == "" {
		return 0, fmt.Errorf("tmaitools: no address")
	}
	// 尾巴上那颗点单独拦：循环是「先切段再看还剩什么」，末尾的点让 t 直接变空串，
	// 那一段压根没进过校验。放它过去就自相矛盾了——"10..0.1" 里的空段被拒，
	// "10.0.0.1." 里的空段却被收下，而后者多半只是抄的时候多带的一笔。
	if strings.HasSuffix(t, ".") {
		return 0, fmt.Errorf("tmaitools: empty last octet")
	}
	out, seg := uint32(0), 0
	for t != "" {
		head := t
		if i := strings.IndexByte(t, '.'); i >= 0 {
			head, t = t[:i], t[i+1:]
		} else {
			t = ""
		}
		seg++
		n, err := strconv.Atoi(head)
		if err != nil || head == "" || n < 0 || n > 255 {
			return 0, fmt.Errorf("tmaitools: %q is not an octet", head)
		}
		out = out<<8 | uint32(n)
	}
	if seg != netIPv4Octets {
		return 0, fmt.Errorf("tmaitools: %d parts, want %d", seg, netIPv4Octets)
	}
	return out, nil
}

// dotted 把一个数写回点分四段。
func dotted(v uint32) string {
	return fmt.Sprintf("%d.%d.%d.%d", v>>24, v>>16&0xff, v>>8&0xff, v&0xff)
}

// cidrMask 按前缀长度算子网掩码：前 bits 位为 1。
//
// 位移 32 在 Go 里定义为全零，所以 /0 不必单开一档——^uint32(0) << 32 正好就是 0.0.0.0。
func cidrMask(bits int) uint32 {
	return ^uint32(0) << uint(cidrMaxBits-cidrBitsClamp(bits))
}

// cidrStat 是一个网段一次算完的全部读数：七行带复制的读数、两句计数与说明，
// 全从这一份取，所以面板上不会出现「掩码说 /24 主机数说 /25」那样的自相矛盾。
type cidrStat struct {
	notation, mask, network, broadcast, wildcard string
	first, last                                  string
	hosts, usable                                uint64
	small                                        bool
	ok                                           bool
}

// cidrOf 由地址与前缀长度算出整段。
//
// 地址可以落在段外（把网关 192.168.1.245/26 交进来），本件先取网络地址再算别的，
// 因为「我手上这个地址属于哪个段」正是这一件被打开的原因；不报错也不替人改成 .192，
// 那是路由器的活。
//
// 可用主机数不一律是「总数减二」：/32 只有一个地址（loopback 与网关常这么配），
// /31 按 RFC 3021 给两头都留作主机（点对点链路省地址）。把这两档按减二算会各少一个，
// 而那正是「配好了却 ping 不通」的起点，所以 small 单独记着，让面板能把理由说出来。
func cidrOf(ip uint32, bits int) cidrStat {
	b := cidrBitsClamp(bits)
	mask := cidrMask(b)
	network, bcast := ip&mask, ip&mask|^mask
	st := cidrStat{
		notation:  dotted(network) + "/" + strconv.Itoa(b),
		mask:      dotted(mask),
		network:   dotted(network),
		broadcast: dotted(bcast),
		wildcard:  dotted(^mask),
		hosts:     uint64(1) << uint(cidrMaxBits-b),
		small:     b >= cidrMaxBits-1,
		ok:        true,
	}
	switch {
	case b == cidrMaxBits:
		st.first, st.last, st.usable = dotted(network), dotted(network), 1
	case b == cidrMaxBits-1:
		st.first, st.last, st.usable = dotted(network), dotted(bcast), 2
	default:
		st.first = dotted(network + 1)
		st.last = dotted(bcast - 1)
		st.usable = st.hosts - 2
	}
	return st
}

// cidrComplain 把「这串读不出地址」换成宿主给的话。
//
// 带斜杠的单独特地分一句：粘 "10.0.0.0/8" 进来的人十个有九个是想连前缀一起填，
// 只回一句「不是 IPv4 地址」不会让他明白该把 /8 放到哪儿去。
func cidrComplain(ip string, o CIDRToolOptions) string {
	if strings.TrimSpace(ip) == "" {
		return ""
	}
	if strings.Contains(ip, "/") {
		return o.Split
	}
	if _, err := parseIPv4(ip); err != nil {
		return o.Bad
	}
	return ""
}

// CIDRToolOptions 是子网速算那件的说法位。
type CIDRToolOptions struct {
	// Input 是地址框的标题，Prefix 是前缀框的标题（那一格前面画着一个 /）。
	Input, Prefix string
	// Notation 是「这个段写成 CIDR」那行，Mask/Network/Broadcast/Wildcard 各指一行。
	// Wildcard 留着是因为反掩码是路由器 ACL 的写法，抄这一段的人要的就是它。
	// First/Last 是可分配地址的头尾，各占一行而不是并成一句「a – b」：那两个值才是真正
	// 要抄进 DHCP 作用域的东西，合成一句就抄不动了，而破折号两边的空格本属版式不属词条。
	Notation, Mask, Network, Broadcast, Wildcard, First, Last string
	// Hosts 说总数与可用数，须含两个 %d——两个数都摆着，因为「/24 有几个可用地址」
	// 与「这段有多大」问的本来就是两件事。
	Hosts string
	// Small 是 /31 与 /32 那两句的说明，只在前缀到这两位时画出来。
	Small string
	// Copy 是每行末尾那颗钮的字，Bad 是「这读不出一个 IPv4 地址」，
	// Split 是「把 /前缀 填到另一格去」，Wide 是前缀那格填了不是数的东西。
	Copy, Bad, Split, Wide string
	// Hint 是那句「地址落在段外也会先取网络地址」的交代：整句由宿主给，留空就不画。
	Hint string
}

// CIDRTool 由一个地址与前缀长度算出整个网段。
//
// ip 与 bits 都归宿主：前者是框里那串字（可以是地址、可以是网络号），后者是前缀位数。
// 屏上七行全是现算的读数，一个字都不写回宿主——把人贴进来的地址改成网络号是这一件
// 最不该做的事，人要抄的往往正是「我这个地址属于哪一段」。
func CIDRTool(label string, ip *string, bits *int, o CIDRToolOptions) ui.Element {
	if label == "" || ip == nil || bits == nil {
		panic(fmt.Sprintf("tmaitools: CIDRTool %q needs a label and two bound pointers", label))
	}
	t := ui.Untrack(ui.Current().Theme)
	word(&o.Input, "IPv4 address")
	word(&o.Prefix, "Prefix")
	word(&o.Notation, "CIDR")
	word(&o.Mask, "Netmask")
	word(&o.Network, "Network")
	word(&o.Broadcast, "Broadcast")
	word(&o.Wildcard, "Wildcard")
	word(&o.First, "First host")
	word(&o.Last, "Last host")
	word(&o.Hosts, "%d addresses, %d usable")
	word(&o.Small, "a /31 links two hosts, a /32 is the one address")
	word(&o.Copy, "Copy")
	word(&o.Bad, "not a dotted IPv4 address")
	word(&o.Split, "put the /prefix in its own box")
	word(&o.Wide, "write 0 to 32 here")

	*bits = cidrBitsClamp(*bits)
	addr := kit.MirrorPtr(ip)
	prefix := kit.MirrorPtr(bits)
	bad := ui.NewSignal("")
	// 两格的任一边改动都要重算：地址错了怪地址，前缀框填了个字母也一样的话，
	// 就永远指不到该改的那一格上。
	ui.Watch(addr.Get, func(v, _ string) { bad.Set(cidrComplain(v, o)) })
	ui.Watch(prefix.Get, func(b, _ int) { bad.Set(cidrComplain(addr.Peek(), o)) })

	// 前缀那格存的是「正在打的那串字」，所以它是页面态：解析成功才写回宿主，
	// 半途的 "" 与 "1" 都留在框里，不拿零去把宿主的 /24 改掉。
	ptext := ui.NewSignal(strconv.Itoa(*bits))
	ui.Watch(prefix.Get, func(b, _ int) { ptext.Set(strconv.Itoa(cidrBitsClamp(b))) })

	root := ui.Column().Key(label).Role(ui.RoleGroup).Label(label).
		Style(s.Width(s.Fill), s.MinWidth(0))
	root.Children(func() {
		paneColumn(3, func() {
			face(o.Input, func() { fieldText(addr, o.Input) })
			face(o.Prefix, func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(t.Space(0.5))).Children(func() {
					kit.Muted("/").Style(s.Shrink(0))
					in := fieldText(ptext, o.Prefix)
					in.Style(s.Width(t.Space(6)))
					in.OnChange(func() {
						txt := strings.TrimSpace(ptext.Peek())
						if txt == "" {
							// 还没打完不算错：那一格空着只是光标在那儿，把宿主的 /24
							// 拿去跟零值争是更糟的做法。
							bad.Set("")
							return
						}
						n, err := strconv.Atoi(txt)
						if err != nil {
							bad.Set(o.Wide)
							return
						}
						bad.Set("")
						prefix.Set(cidrBitsClamp(n))
					})
				})
			})
			if o.Hint != "" {
				kit.Muted(o.Hint).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
					s.FontSize(t.Rem(0.72)))
			}
			badNote(bad)
			// 一个都不算就直接读：算不出地址时整块空着，比七行里蹦出一句 0.0.0.0 诚实。
			// 两格都得用 Get 而不是 Peek——这一份 getter 就是订阅处，前缀用 Peek 的话
			// 改 /24 为 /16 时下面那七行会齐齐停在旧网上。
			ui.DynamicOn(func() cidrStat {
				v, err := parseIPv4(addr.Get())
				if err != nil {
					return cidrStat{}
				}
				return cidrOf(v, prefix.Get())
			}, func(st cidrStat) {
				if !st.ok {
					return
				}
				// 计数那行是「总数与可用数」一起说的一句，不是读数，所以不带复制钮。
				paneColumn(1, func() {
					readout(o.Notation, func() string { return st.notation }, o.Copy)
					readout(o.Mask, func() string { return st.mask }, o.Copy)
					readout(o.Network, func() string { return st.network }, o.Copy)
					readout(o.Broadcast, func() string { return st.broadcast }, o.Copy)
					readout(o.Wildcard, func() string { return st.wildcard }, o.Copy)
					readout(o.First, func() string { return st.first }, o.Copy)
					readout(o.Last, func() string { return st.last }, o.Copy)
					kit.Muted(say(o.Hosts, st.hosts, st.usable)).Style(s.FontSize(t.Rem(0.75)))
					// 那句说明不是可选项：/31 与 /32 的可用数与「减二」对不上，
					// 不写出来就会被当成工具的算术错，而宿主想改的也只是措辞。
					if st.small {
						kit.Muted(o.Small).Style(s.FontSize(t.Rem(0.72)))
					}
				})
			})
		})
	})
	return root
}
