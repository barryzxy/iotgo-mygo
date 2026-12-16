package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 掩码位移、段数校验与 /31 /32 那两档可用数是会写歪的东西：错一位，屏上的地址仍然像一个网段。
func TestCIDRHelpers(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want uint32
	}{
		{"0.0.0.0", 0},
		{"1.2.3.4", 0x01020304},
		{"192.168.1.100", 0xC0A80164},
		{"255.255.255.255", ^uint32(0)},
		{" 10.0.0.1 ", 0x0A000001}, // 从串口回显里带出来的空格不该让人重打一遍
		{"010.000.000.001", 0x0A000001},
	} {
		got, err := parseIPv4(tc.in)
		if err != nil {
			t.Errorf("parseIPv4(%q) failed: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseIPv4(%q) = %s, want %s", tc.in, dotted(got), dotted(tc.want))
		}
	}
	// 前导零放行是有意与 net.ParseIP 分开的：设备的网页常把每段补成三位，
	// 一个连自己设备印出来的字都读不进去的计算器没有意义。
	for _, bad := range []string{"", "   ", "10.0.0", "10.0.0.0/8", "10.0.0.256", "-1.0.0.1", "a.b.c.d", "10..0.1", "10.0.0.1."} {
		if _, err := parseIPv4(bad); err == nil {
			t.Errorf("parseIPv4(%q) took a bad address", bad)
		}
	}
	for _, tc := range []struct {
		in   uint32
		want string
	}{
		{0, "0.0.0.0"}, {0x01020304, "1.2.3.4"}, {^uint32(0), "255.255.255.255"},
	} {
		if got := dotted(tc.in); got != tc.want {
			t.Errorf("dotted(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// /0 靠位移 32 在 Go 里定义为全零来兜，不单开一档：多一处分支就多一处能对不上的地方。
	for _, tc := range []struct {
		bits int
		want string
	}{{0, "0.0.0.0"}, {8, "255.0.0.0"}, {24, "255.255.255.0"}, {26, "255.255.255.192"}, {32, "255.255.255.255"}, {99, "255.255.255.255"}} {
		if got := dotted(cidrMask(tc.bits)); got != tc.want {
			t.Errorf("cidrMask(%d) = %s, want %s", tc.bits, got, tc.want)
		}
	}
	for _, tc := range []struct{ in, want int }{{-5, 0}, {0, 0}, {24, 24}, {32, 32}, {33, 32}, {999, 32}} {
		if got := cidrBitsClamp(tc.in); got != tc.want {
			t.Errorf("cidrBitsClamp(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
	// 地址落在段外也照算：把网关 192.168.1.245/26 交进来，人问的正是「这地址属于哪个段」。
	for _, tc := range []struct {
		ip                      string
		bits                    int
		notation, mask, network string
		bcast, wildcard, first  string
		last                    string
		hosts, usable           uint64
		small                   bool
	}{
		{"192.168.1.100", 26, "192.168.1.64/26", "255.255.255.192", "192.168.1.64", "192.168.1.127", "0.0.0.63", "192.168.1.65", "192.168.1.126", 64, 62, false},
		{"192.168.1.245", 26, "192.168.1.192/26", "255.255.255.192", "192.168.1.192", "192.168.1.255", "0.0.0.63", "192.168.1.193", "192.168.1.254", 64, 62, false},
		{"10.0.0.0", 24, "10.0.0.0/24", "255.255.255.0", "10.0.0.0", "10.0.0.255", "0.0.0.255", "10.0.0.1", "10.0.0.254", 256, 254, false},
		{"0.0.0.0", 0, "0.0.0.0/0", "0.0.0.0", "0.0.0.0", "255.255.255.255", "255.255.255.255", "0.0.0.1", "255.255.255.254", 1 << 32, 1<<32 - 2, false},
		// 这两档按「总数减二」算会各少一个，而那正是「配好了却 ping 不通」的起点。
		{"10.0.0.1", 31, "10.0.0.0/31", "255.255.255.254", "10.0.0.0", "10.0.0.1", "0.0.0.1", "10.0.0.0", "10.0.0.1", 2, 2, true},
		{"10.0.0.7", 32, "10.0.0.7/32", "255.255.255.255", "10.0.0.7", "10.0.0.7", "0.0.0.0", "10.0.0.7", "10.0.0.7", 1, 1, true},
	} {
		ip, err := parseIPv4(tc.ip)
		if err != nil {
			t.Errorf("parseIPv4(%q) failed: %v", tc.ip, err)
			continue
		}
		st := cidrOf(ip, tc.bits)
		if !st.ok {
			t.Errorf("cidrOf(%s, %d) said it could not compute", tc.ip, tc.bits)
			continue
		}
		if st.notation != tc.notation || st.mask != tc.mask || st.network != tc.network ||
			st.broadcast != tc.bcast || st.wildcard != tc.wildcard || st.first != tc.first || st.last != tc.last {
			t.Errorf("cidrOf(%s, %d) = %s %s %s %s %s %s %s, want %s %s %s %s %s %s %s",
				tc.ip, tc.bits, st.notation, st.mask, st.network, st.broadcast, st.wildcard, st.first, st.last,
				tc.notation, tc.mask, tc.network, tc.bcast, tc.wildcard, tc.first, tc.last)
		}
		if st.hosts != tc.hosts || st.usable != tc.usable {
			t.Errorf("cidrOf(%s, %d) counted %d/%d, want %d/%d", tc.ip, tc.bits, st.hosts, st.usable, tc.hosts, tc.usable)
		}
		if st.small != tc.small {
			t.Errorf("cidrOf(%s, %d) small = %v, want %v", tc.ip, tc.bits, st.small, tc.small)
		}
		// 抄进 ACL 的是那两串字，它们必须正好互补——反掩码不是「前缀取负」那种算法。
		m, w := uint32(0), uint32(0)
		if m, err = parseIPv4(st.mask); err != nil {
			t.Errorf("cidrOf(%s, %d) mask %q is not an address", tc.ip, tc.bits, st.mask)
		}
		if w, err = parseIPv4(st.wildcard); err != nil {
			t.Errorf("cidrOf(%s, %d) wildcard %q is not an address", tc.ip, tc.bits, st.wildcard)
		}
		if m^w != ^uint32(0) {
			t.Errorf("cidrOf(%s, %d) gives %s and %s, which are not complements", tc.ip, tc.bits, st.mask, st.wildcard)
		}
	}
	o := CIDRToolOptions{Bad: "B", Split: "S"}
	for _, tc := range []struct{ in, want string }{
		{"", ""}, // 还没打字不是错
		{"   ", ""},
		{"10.0.0.1", ""},
		{"10.0.0.0/8", "S"}, // 连前缀一起粘进来的人要知道该把 /8 放到哪儿
		{"10.0.0.256", "B"},
		{"host.local", "B"},
	} {
		if got := cidrComplain(tc.in, o); got != tc.want {
			t.Errorf("cidrComplain(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// 七行读数一起随两格输入重算：前缀那一格改的是整段，不是它自己。
func TestCIDRTool(t *testing.T) {
	ip, bits := "192.168.1.100", 26
	tt := ui.NewTester(func() {
		CIDRTool("cidr", &ip, &bits, CIDRToolOptions{Hint: "The address may sit outside the block."})
	}, 560, 560)
	tt.Advance(300 * time.Millisecond)

	find(t, tt, "192.168.1.64/26")
	find(t, tt, "255.255.255.192")
	find(t, tt, "192.168.1.127")
	find(t, tt, "0.0.0.63")
	find(t, tt, "192.168.1.65")
	find(t, tt, "192.168.1.126")
	find(t, tt, "64 addresses, 62 usable")
	find(t, tt, "The address may sit outside the block.")
	click(t, tt, "Broadcast Copy")
	if got := tt.Clipboard(); got != "192.168.1.127" {
		t.Errorf("clipboard = %q, want the broadcast address", got)
	}
	// 改前缀：七行得齐齐跟着换。这一格先前用 Peek 取前缀，改完屏上仍停在旧网上——
	// 那是这一件最容易被念成「算错了」的歪法。
	click(t, tt, "Prefix")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("24")
	tt.Frame()
	find(t, tt, "192.168.1.0/24")
	find(t, tt, "255.255.255.0")
	find(t, tt, "256 addresses, 254 usable")
	missing(t, tt, "192.168.1.64/26")
	missing(t, tt, "64 addresses, 62 usable")
	if bits != 24 {
		t.Errorf("host bits = %d, want the typed prefix to reach the host", bits)
	}
	// 宿主那串字仍是 .100：把人贴进来的地址改成网络号是这一件最不该做的事，
	// 要抄的往往正是「我这个地址属于哪一段」。
	if ip != "192.168.1.100" {
		t.Errorf("host ip = %q, want the address left exactly as it was", ip)
	}
	// /31 那一句要说出来：按「减二」算会让人少配一个地址。
	click(t, tt, "Prefix")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("31")
	tt.Frame()
	find(t, tt, "a /31 links two hosts, a /32 is the one address")
	find(t, tt, "2 addresses, 2 usable")
	// 越界的前缀钳到 32，而不是把面板算成负位移。
	click(t, tt, "Prefix")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("99")
	tt.Frame()
	if bits != 32 {
		t.Errorf("host bits = %d, want it clamped to 32", bits)
	}
	find(t, tt, "192.168.1.100/32")
	// 填了个字母：那只是一格还没打完，说「写 0 到 32」，别把整段算成 /0。
	click(t, tt, "Prefix")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("2a")
	tt.Frame()
	find(t, tt, "write 0 to 32 here")
	// 连前缀一起粘进地址格：那一句要指路，而不是只说「不是地址」。
	click(t, tt, "IPv4 address")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("10.0.0.0/8")
	tt.Frame()
	find(t, tt, "put the /prefix in its own box")
	missing(t, tt, "Broadcast Copy")
	missing(t, tt, "write 0 to 32 here")
	// 换回一个读不出的地址：整块读数收回去，比七行里蹦出一句 0.0.0.0 诚实。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("999.1.1.1")
	tt.Frame()
	find(t, tt, "not a dotted IPv4 address")
	missing(t, tt, "Network Copy")
	// 改回合法地址：红字自己收回，读数自己回来。地址框是宿主的镜像，打什么过去什么，
	// 所以这里连 "999.1.1.1" 也到过宿主——它只是读不出段，不是一句错话。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("172.16.0.5")
	tt.Frame()
	missing(t, tt, "not a dotted IPv4 address")
	find(t, tt, "172.16.0.5/32")
	if ip != "172.16.0.5" {
		t.Errorf("host ip = %q, want what was typed to reach the host", ip)
	}
}

// 宿主给的字可以换，说明句不给就不画。
func TestCIDRToolWords(t *testing.T) {
	ip, bits := "10.1.2.3", 8
	tt := ui.NewTester(func() {
		CIDRTool("cidrw", &ip, &bits, CIDRToolOptions{
			Input: "Gateway", Prefix: "Length", Mask: "Subnet mask", Network: "Net",
			Hosts: "%d in all, %d for hosts",
		})
	}, 560, 560)
	tt.Advance(300 * time.Millisecond)
	find(t, tt, "Gateway")
	find(t, tt, "Length")
	find(t, tt, "Subnet mask")
	find(t, tt, "Net")
	find(t, tt, "10.0.0.0/8")
	find(t, tt, "16777216 in all, 16777214 for hosts")
	missing(t, tt, "IPv4 address")
	missing(t, tt, "Netmask")
	missing(t, tt, "a /31 links two hosts")
	click(t, tt, "Subnet mask Copy")
	if got := tt.Clipboard(); got != "255.0.0.0" {
		t.Errorf("clipboard = %q, want the mask", got)
	}
}

// 没给宿主那两样，就装不出一个认得的工具。
func TestCIDRToolNeeds(t *testing.T) {
	ip := "10.0.0.1"
	bits := 24
	panics(t, "no label", func() {
		render(func() { CIDRTool("", &ip, &bits, CIDRToolOptions{}) })
	})
	panics(t, "no ip", func() {
		render(func() { CIDRTool("cidr", nil, &bits, CIDRToolOptions{}) })
	})
	panics(t, "no bits", func() {
		render(func() { CIDRTool("cidr", &ip, nil, CIDRToolOptions{}) })
	})
	// 越界的前缀不该 panic，屏上那行也得是钳过之后的数。
	bad := 99
	tt := ui.NewTester(func() { CIDRTool("cidrz", &ip, &bad, CIDRToolOptions{}) }, 520, 460)
	tt.Advance(300 * time.Millisecond)
	if bad != 32 {
		t.Errorf("bits = %d, want it clamped to 32", bad)
	}
	find(t, tt, "10.0.0.1/32")
	find(t, tt, "1 addresses, 1 usable")
}
