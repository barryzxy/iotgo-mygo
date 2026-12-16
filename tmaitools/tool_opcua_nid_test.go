package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 四种形式都得认，认不得的得说「不是节点 ID」而不是猜一个：粘错一串却报出个像样的
// 命名空间，比直接报错更难往回找。
func TestOpcuaNidParse(t *testing.T) {
	for _, tc := range []struct {
		in           string
		ok           bool
		kind, ns, id string
		nsu, svr     string
	}{
		{"i=42", true, "i", "", "42", "", ""},
		{"ns=2;s=Boiler.Temperature", true, "s", "2", "Boiler.Temperature", "", ""},
		// 前缀大小写都认：URL 里是小写，手册里常写成大写。
		{"NS=2;S=Foo", true, "s", "2", "Foo", "", ""},
		{"svr=1;ns=3;g=09087e75-8e5e-499b-954f-f229f3cd3320", true, "g", "3",
			"09087e75-8e5e-499b-954f-f229f3cd3320", "", "1"},
		{"ns=2;b=YWJj", true, "b", "2", "YWJj", "", ""},
		// 字符串 id 里本来就允许分号与等号：取最后一段会把一个 id 拆成两半。
		{"ns=2;s=a;b", true, "s", "2", "a;b", "", ""},
		{"s=x=y", true, "s", "", "x=y", "", ""},
		// nsu= 是命名空间 URI 那种写法，各家栈都会发。
		{"nsu=http://opcfoundation.org/UA/;i=2258", true, "i", "", "2258",
			"http://opcfoundation.org/UA/", ""},
		// 认不得的一律不回半个结果。
		{"", false, "", "", "", "", ""},
		{"ns=2", false, "", "", "", "", ""},
		{"ns=2;i=", false, "", "", "", "", ""},
		{"nsu=;i=1", false, "", "", "", "", ""},
		{"ns=-1;i=1", false, "", "", "", "", ""},
		{"i=1x", false, "", "", "", "", ""},
		{"g=not-a-uuid", false, "", "", "", "", ""},
		{"g=09087e758e5e499b954ff229f3cd3320", false, "", "", "", "", ""},
		{"ns=2;b=!!!", false, "", "", "", "", ""},
		{"foo=1;i=2", false, "", "", "", "", ""},
	} {
		got := opcuaParse(tc.in)
		if got.ok != tc.ok || got.kind != tc.kind || got.ns != tc.ns || got.id != tc.id ||
			got.nsu != tc.nsu || got.svr != tc.svr {
			t.Errorf("opcuaParse(%q) = %+v, want ok=%v kind=%q ns=%q id=%q nsu=%q svr=%q",
				tc.in, got, tc.ok, tc.kind, tc.ns, tc.id, tc.nsu, tc.svr)
		}
	}
	// 四个形式名是专名，与文档、代码里同一个字，不过译钩子。
	for _, tc := range []struct{ kind, want string }{
		{"i", "Numeric"}, {"s", "String"}, {"g", "GUID"}, {"b", "Opaque"}, {"x", ""},
	} {
		if got := opcuaKind(tc.kind); got != tc.want {
			t.Errorf("opcuaKind(%q) = %q, want %q", tc.kind, got, tc.want)
		}
	}
}

// 面板要钉的是三行数各抄各的、svr 那行只在写了的时候出现、没写命名空间时报 0 并多一句
// 说明，以及那一行 URI 给的是原文而不是索引。
func TestOpcuaNidTool(t *testing.T) {
	nid := "ns=2;s=Boiler.Temperature"
	tt := ui.NewTester(func() {
		OpcuaNidTool("nid", &nid, OpcuaNidToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)

	click(t, tt, "Type Copy")
	if got := tt.Clipboard(); got != "String" {
		t.Errorf("kind = %q, want String", got)
	}
	click(t, tt, "Namespace Copy")
	if got := tt.Clipboard(); got != "2" {
		t.Errorf("ns = %q, want 2", got)
	}
	click(t, tt, "Identifier Copy")
	if got := tt.Clipboard(); got != "Boiler.Temperature" {
		t.Errorf("id = %q, want the identifier as written", got)
	}
	// 没写服务器索引就不占那一行，写了才画。
	missing(t, tt, "Server index Copy")
	missing(t, tt, "no namespace in the string, so it is 0")

	nid = "i=2258"
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Namespace Copy")
	if got := tt.Clipboard(); got != "0" {
		t.Errorf("ns = %q, want the omitted namespace read as 0", got)
	}
	find(t, tt, "no namespace in the string, so it is 0")
	click(t, tt, "Type Copy")
	if got := tt.Clipboard(); got != "Numeric" {
		t.Errorf("kind = %q, want Numeric", got)
	}

	nid = "svr=1;ns=3;g=09087e75-8e5e-499b-954f-f229f3cd3320"
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "Server index Copy")
	click(t, tt, "Server index Copy")
	if got := tt.Clipboard(); got != "1" {
		t.Errorf("svr = %q, want 1", got)
	}
	click(t, tt, "Type Copy")
	if got := tt.Clipboard(); got != "GUID" {
		t.Errorf("kind = %q, want GUID", got)
	}
	missing(t, tt, "no namespace in the string, so it is 0")

	// nsu= 那一行抄回的是 URI 原文，并跟一句「这不是索引」——
	// 把它显示成 0 会让人照着 0 去订阅，然后什么都收不到。
	nid = "nsu=http://opcfoundation.org/UA/;i=2258"
	tt.Advance(100 * time.Millisecond)
	click(t, tt, "Namespace Copy")
	if got := tt.Clipboard(); got != "http://opcfoundation.org/UA/" {
		t.Errorf("ns = %q, want the URI kept as written", got)
	}
	find(t, tt, "nsu= gives a URI, not an index; the server's namespace array holds the number")
	missing(t, tt, "no namespace in the string, so it is 0")

	// 认不得的一串：报那一句，且一个字都不写回宿主——面板不替人「顺手规范」输入。
	nid = "ns=2;q=1"
	tt.Advance(100 * time.Millisecond)
	find(t, tt, "not a node id (ns=2;i=42)")
	missing(t, tt, "Type Copy")

	// 打字那一头同样绑回宿主。
	click(t, tt, "Node id")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("ns=4;s=泵压")
	tt.Frame()
	if nid != "ns=4;s=泵压" {
		t.Errorf("host = %q, want the typed string kept as-is", nid)
	}
	click(t, tt, "Identifier Copy")
	if got := tt.Clipboard(); got != "泵压" {
		t.Errorf("id = %q, want the identifier read off the typed string", got)
	}
}

// 缺 label 或漏绑指针是「面板永远答不上话」那一类错：它不崩，只是安静地什么都不拆。
// 空着那一格不算错——那是还没打字。提示不给就不占那一行。
func TestOpcuaNidToolGuards(t *testing.T) {
	nid := "i=1"
	panics(t, "OpcuaNidTool without a label", func() {
		render(func() { OpcuaNidTool("", &nid, OpcuaNidToolOptions{}) })
	})
	panics(t, "OpcuaNidTool without a bound pointer", func() {
		render(func() { OpcuaNidTool("nid", nil, OpcuaNidToolOptions{}) })
	})

	nid = ""
	tt := ui.NewTester(func() {
		OpcuaNidTool("nid", &nid, OpcuaNidToolOptions{})
	}, 560, 640)
	tt.Advance(300 * time.Millisecond)
	missing(t, tt, "Type Copy")
	missing(t, tt, "not a node id (ns=2;i=42)")
	missing(t, tt, "ns0 is reserved for the standard address space")

	nid = "ns=2;i=84"
	tt2 := ui.NewTester(func() {
		OpcuaNidTool("nid2", &nid, OpcuaNidToolOptions{Hint: "ns0 is reserved for the standard address space"})
	}, 560, 640)
	tt2.Advance(300 * time.Millisecond)
	find(t, tt2, "ns0 is reserved for the standard address space")
	find(t, tt2, "Type Copy")
}
