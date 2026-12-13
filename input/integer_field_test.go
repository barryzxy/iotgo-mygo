package input

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestTextFieldBuffer(t *testing.T) {
	buf, edits := ui.NewTextBuffer(""), 0
	tt := ui.NewTester(func() {
		TextField("Notes", nil, TextFieldOptions{Buffer: buf}).OnChange(func() { edits++ })
	}, 400, 240)
	before := baseline()
	r := find(t, tt, "Notes")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 20})
	tt.Type("draft")
	if buf.String() != "draft" || edits == 0 || !appended(before, sound.Tick) {
		t.Fatalf("buffer %q edits %d", buf.String(), edits)
	}
}

func TestTextFieldLeadsWithIcon(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		TextField("User", &value, TextFieldOptions{LeadingIcon: "user"})
	}, 400, 240)
	before := baseline()
	r := find(t, tt, "User")
	tt.ClickAt(ui.Point{X: r.X + 40, Y: r.Y + r.H + 20})
	tt.Type("ab")
	if value != "ab" || !appended(before, sound.Tick) {
		t.Fatalf("value %q cues %v", value, sound.Recent())
	}
}

func TestTextFieldTakesOneBinding(t *testing.T) {
	panics(t, "TextField both bindings", func() {
		s, buf := "", ui.NewTextBuffer("")
		ui.Render(func() { TextField("x", &s, TextFieldOptions{Buffer: buf}) }, 10, 10, 1)
	})
	panics(t, "TextField no binding", func() {
		ui.Render(func() { TextField("x", nil, TextFieldOptions{}) }, 10, 10, 1)
	})
}

func TestIntegerField(t *testing.T) {
	slave, changes := 1, 0
	tt := ui.NewTester(func() {
		IntegerField("Slave", &slave, IntegerFieldOptions{Min: 1, Max: 247}).OnChange(func() { changes++ })
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Increase Slave"); err != nil {
		t.Fatal(err)
	}
	if slave != 2 || changes != 1 || !appended(before, sound.Tick) {
		t.Fatalf("slave %d changes %d", slave, changes)
	}
	if err := tt.Click("Decrease Slave"); err != nil {
		t.Fatal(err)
	}
	if slave != 1 {
		t.Fatalf("decrease gave %d", slave)
	}
	for range 300 {
		if err := tt.Click("Increase Slave"); err != nil {
			t.Fatal(err)
		}
	}
	if slave != 247 {
		t.Errorf("arrows ran past the bound to %d", slave)
	}
}

func TestIntegerFieldTyping(t *testing.T) {
	slave := 1
	tt := ui.NewTester(func() {
		IntegerField("Slave", &slave, IntegerFieldOptions{Min: 1, Max: 247})
	}, 300, 200)
	right := find(t, tt, "Decrease Slave")
	tt.ClickAt(ui.Point{X: right.X + right.W + 12, Y: right.Y + right.H/2})
	tt.Type("9")
	if slave != 91 && slave != 19 {
		t.Fatalf("typing gave %d, want the typed digit kept", slave)
	}
	keep := slave
	tt.Type("9999")
	if slave != keep {
		t.Fatalf("out of range text moved the value to %d", slave)
	}
}

// 越界的那几位得说一句：光把它们留在框里、值一动不动，人的读法是「这个数不让设」，
// 于是反复重打那一位。回到界内后那一行还得撤掉，否则明明改对了还在报红。
func TestIntegerFieldWarnsOutOfRange(t *testing.T) {
	slave := 1
	tt := ui.NewTester(func() {
		IntegerField("Slave", &slave, IntegerFieldOptions{Min: 1, Max: 247})
	}, 300, 240)
	if err := tt.Click("Slave"); err != nil {
		t.Fatal(err)
	}
	const warn = "Use a number from 1 through 247."
	// 全选后重打：光标落在哪一头都不影响这里要量的那件事。
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("91")
	if slave != 91 || tt.HasText(warn) {
		t.Fatalf("界内就报了越界：slave %d, texts %q", slave, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("911")
	if slave != 91 {
		t.Fatalf("越界的文本落回了字段：%d", slave)
	}
	if !tt.HasText(warn) {
		t.Errorf("越界没有提示：texts %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("91")
	if slave != 91 || tt.HasText(warn) {
		t.Fatalf("回到界内那一行没撤：slave %d, texts %q", slave, tt.Texts())
	}
}

// 与别的控件站在同一条脸高上的格子不能因为多打一位就长出第二行：那种格子只染框边，
// 越界的说法得由宿主自己安排（或不安排）。压掉的只是那一行，越界的值仍旧落不回字段。
func TestIntegerFieldNoRangeWarn(t *testing.T) {
	offset := 0
	tt := ui.NewTester(func() {
		IntegerField("Offset", &offset, IntegerFieldOptions{Min: 0, Max: 65535, NoLabel: true, NoRangeWarn: true})
	}, 300, 120)
	if err := tt.Click("Offset"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("655360")
	if offset != 0 {
		t.Fatalf("越界的文本落回了字段：%d", offset)
	}
	if tt.HasText("Use a number from 0 through 65535.") {
		t.Errorf("压掉了还是要那一行：texts %q", tt.Texts())
	}
}

// 方向键也得能调这个数：只在箭头上听点击的件在表单里用键盘改不了，而 step 不是 1 时
// 一格该走 step 那么多，不能走满到界外。
func TestIntegerFieldArrowKeys(t *testing.T) {
	count := 10
	tt := ui.NewTester(func() {
		IntegerField("Regs", &count, IntegerFieldOptions{Min: 1, Max: 20, Step: 5})
	}, 300, 200)
	minus := find(t, tt, "Decrease Regs")
	tt.ClickAt(ui.Point{X: minus.X + minus.W + 12, Y: minus.Y + minus.H/2})
	tt.Key(0, ui.KeyUp)
	if count != 15 {
		t.Fatalf("arrow up gave %d, want the step of five", count)
	}
	tt.Key(0, ui.KeyDown)
	if count != 10 {
		t.Fatalf("arrow down gave %d, want back at ten", count)
	}
	for range 6 {
		tt.Key(0, ui.KeyUp)
	}
	if count != 20 {
		t.Errorf("arrows ran past the bound to %d", count)
	}
}

// 宿主每敲一键就把整页重装一遍（DynamicOn 的 key 跟着 rev 走）时，刚删空的那一格不得
// 长回旧数字：件在装配时按绑定的那个 int 播种文本，未落回字段的草稿若不跨过这一轮活着，
// 「删干净重打」在这种宿主里就做不到——删到剩最后一位以前都看不出问题，最让人困惑的正是它。
func TestIntegerFieldKeepsDraftAcrossRemount(t *testing.T) {
	speed, rev := 1000, ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			IntegerField("Speed", &speed, IntegerFieldOptions{Min: 1, Max: 80000}).
				OnChange(func() { rev.Set(rev.Peek() + 1) })
		})
	}, 300, 200)
	tt.Frame()
	if err := tt.Click("Speed"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for range 4 {
		tt.Key(0, ui.KeyBackspace)
		tt.Frame()
	}
	if active, _ := tt.TextInputActive(); !active {
		t.Fatal("删到一半焦点就不在框里了：接着重打无从谈起")
	}
	if got := tt.TextInputState().Text; got != "" {
		t.Fatalf("删空之后框里又长出旧数字 %q", got)
	}
	if speed != 1 {
		t.Fatalf("空文本落回了字段：%d", speed)
	}
	// 接着打的那几位要真进得去：光标跟着重装的新树走，否则这一格只是看着空。
	tt.Type("4000")
	tt.Frame()
	if speed != 4000 {
		t.Fatalf("重装之后接着打，字段成了 %d，想要 4000（框里 %q）", speed, tt.TextInputState().Text)
	}
}

// 字段被别处写了新值时，未提交的草稿不能压过它：那一格的旧草稿属于上一个数，
// 留着它人就看不见应用改了什么。
func TestIntegerFieldDraftYieldsToAppValue(t *testing.T) {
	speed, rev := 1000, ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.DynamicOn(rev.Get, func(int) {
			IntegerField("Speed", &speed, IntegerFieldOptions{Min: 1, Max: 80000})
		})
	}, 300, 200)
	tt.Frame()
	if err := tt.Click("Speed"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	tt.Key(0, ui.KeyBackspace)
	tt.Frame()
	speed = 200
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if got := tt.TextInputState().Text; got != "200" {
		t.Fatalf("应用写的新值没上框，框里是 %q", got)
	}
}

func TestIntegerFieldPanics(t *testing.T) {
	panics(t, "IntegerField value", func() {
		ui.Render(func() { IntegerField("n", nil, IntegerFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "IntegerField range", func() {
		n := 5
		ui.Render(func() { IntegerField("n", &n, IntegerFieldOptions{Min: 9, Max: 1}) }, 10, 10, 1)
	})
	panics(t, "IntegerField step", func() {
		n := 5
		ui.Render(func() { IntegerField("n", &n, IntegerFieldOptions{Step: -1}) }, 10, 10, 1)
	})
}
