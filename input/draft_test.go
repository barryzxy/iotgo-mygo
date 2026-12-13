package input

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// clearAndRemount 把 name 那一格删空，再让宿主把整页重装一遍，返回重装之后框里的字。
// 装完之后还得手动推一次 key：这几件只在解析成功时才报变化，删到最后一位那一下
// 往往根本没有重装，bug 就藏在这一拍后面。
func clearAndRemount(t *testing.T, tt *ui.Tester, rev *ui.Signal[int], name string, backspaces int) string {
	t.Helper()
	tt.Frame()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for range backspaces {
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
	}
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if active, _ := tt.TextInputActive(); !active {
		t.Fatalf("重装之后焦点不在 %q 里了：接着重打无从谈起", name)
	}
	return tt.TextInputState().Text
}

// PortField 只在敲出的数落进 1..65535 时才把变化报给宿主，所以「全删了重打」这一格
// 最容易在宿主自己的下一轮重装里被旧数字顶掉：件在装配时按字段播种文本，未落回的草稿
// 若跨不过这一轮，框里删掉的那几位就又被写回来。
func TestPortFieldKeepsDraftAcrossRemount(t *testing.T) {
	port, rev := 8080, ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			PortField("Port", &port, PortFieldOptions{})
		})
	}, 400, 240)
	if got := clearAndRemount(t, tt, rev, "Port", 4); got != "" {
		t.Fatalf("删空之后框里又长出旧数字 %q", got)
	}
	tt.Type("900")
	tt.Frame()
	if port != 900 {
		t.Fatalf("重装之后接着打，字段成了 %d，想要 900（框里 %q）", port, tt.TextInputState().Text)
	}
}

// PercentField 同病：删空与敲到 100 以上都不落回字段，重装一次就把那个人人都会的
// 「删干净重打」变成「删不动」。
func TestPercentFieldKeepsDraftAcrossRemount(t *testing.T) {
	rate, rev := 45.0, ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			PercentField("Rate", &rate)
		})
	}, 400, 240)
	if got := clearAndRemount(t, tt, rev, "Rate", 2); got != "" {
		t.Fatalf("删空之后框里又长出旧数字 %q", got)
	}
	tt.Type("7")
	tt.Frame()
	if rate != 7 {
		t.Fatalf("重装之后接着打，字段成了 %v，想要 7（框里 %q）", rate, tt.TextInputState().Text)
	}
}

// NumberInput 绑的是宿主的 signal，草稿的身份就是那个地址：重装时字段没动过，
// 框里那几个字还得归这一格。
func TestNumberInputKeepsDraftAcrossRemount(t *testing.T) {
	slave, rev := ui.NewSignal(502.0), ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			NumberInput("Slave", slave, NumberInputOptions{Min: 1, Max: 247, Step: 1})
		})
	}, 400, 240)
	if got := clearAndRemount(t, tt, rev, "Slave", 3); got != "" {
		t.Fatalf("删空之后框里又长出旧数字 %q", got)
	}
	tt.Type("9")
	tt.Frame()
	if slave.Peek() != 9 {
		t.Fatalf("重装之后接着打，字段成了 %v，想要 9（框里 %q）", slave.Peek(), tt.TextInputState().Text)
	}
}

// 件真的从页面上走掉了，登记簿里那一格必须跟着没：留着条目就会在下一次这一格回来时
// 拿旧草稿顶掉眼前的值——本仓 intBox 的注释里撤掉的长命缓存正是这条路。
func TestDraftsDoNotOutliveTheField(t *testing.T) {
	before, here, port, rev := len(drafts), true, 8080, ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			if !here {
				ui.Text("gone")
				return
			}
			PortField("Port", &port, PortFieldOptions{})
		})
	}, 400, 240)
	tt.Frame()
	if err := tt.Click("Port"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// 删到只剩一位时文本还等于字段，没有草稿要记；删空才有——这一格的身份得留到件走掉。
	for range 4 {
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
	}
	if len(drafts) <= before {
		t.Fatalf("删空了却没有草稿可记（登记 %d 条）", len(drafts)-before)
	}
	here = false
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	tt.Frame()
	if len(drafts) != before {
		t.Errorf("件走掉了还留着 %d 条草稿", len(drafts)-before)
	}
}
