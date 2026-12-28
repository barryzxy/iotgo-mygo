package input

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 框里敲的色号当拍就落回宿主指针，三位缩写也认：#f80 就是 #FF8800。
// 那几个人留在框里不被改成规范色号——正在打字的格子被重排是打断。
func TestColorFieldHexWritesBack(t *testing.T) {
	tint := s.Hex("#112233")
	tt := ui.NewTester(func() {
		ColorField("Tint", &tint, ColorFieldOptions{})
	}, 400, 200)
	if err := tt.Focus("Hex"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#f80")
	if tint != s.Hex("#FF8800") {
		t.Errorf("tint = %v，想要 #FF8800", tint)
	}
	if got := tt.TextInputState().Text; got != "#f80" {
		t.Errorf("刚打的字被规范成 %q 了", got)
	}
	quiet(t, tt)
}

// 读不懂的色号只红框边，不动宿主指针；失焦之后那几个字丢弃，框重新显出真正的色号。
func TestColorFieldBadHexKeepsValue(t *testing.T) {
	tint := s.Hex("#112233")
	tt := ui.NewTester(func() {
		ColorField("Accent", &tint, ColorFieldOptions{})
	}, 400, 200)
	if err := tt.Focus("Hex"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("#zz")
	if tint != s.Hex("#112233") {
		t.Fatalf("非法色号落进了字段：%v", tint)
	}
	// 点一下空处交出焦点：那串读不懂的字应当丢弃，框重新显出字段真正持有的色号。
	tt.ClickAt(ui.Point{X: 380, Y: 190})
	tt.Frame()
	if !tt.HasExactText("#112233") {
		t.Errorf("失焦后框里没回读字段色号：%q", tt.Texts())
	}
	quiet(t, tt)
}

// 点色块浮出的是 MyGo 原生的取色面板：本件不再画第二份取色器，所以那里有的
// 饱和度方块这里就该有。
func TestColorFieldWellOpensPanel(t *testing.T) {
	tint := s.Hex("#112233")
	tt := ui.NewTester(func() {
		ColorField("Tint", &tint, ColorFieldOptions{NoHex: true})
	}, 400, 300)
	// NoHex 那一格确实收掉了：面板还没开，而库里叫「Hex」的就只有色号框。
	if err := tt.Focus("Hex"); err == nil {
		t.Error("NoHex 下还找得到色号框")
	}
	if tt.HasText("Saturation") {
		t.Fatal("还没点就画出了取色面板")
	}
	if err := tt.Click("Tint"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "ColorWell panel")
	if !tt.HasText("Saturation") {
		t.Errorf("点了色块没浮出面板：%q", tt.Texts())
	}
	quiet(t, tt)
}

// 一行常用色点一下就取走：色号就是那颗色的无障碍名，宿主的指针当场跟着变。
func TestColorFieldSwatchPicks(t *testing.T) {
	tint := s.Hex("#112233")
	tt := ui.NewTester(func() {
		ColorField("Brand", &tint, ColorFieldOptions{Swatches: []s.Color{s.Hex("#3366CC"), s.Hex("#E63946")}})
	}, 400, 200)
	if err := tt.Click("#E63946"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tint != s.Hex("#E63946") {
		t.Errorf("tint = %v，想要 #E63946", tint)
	}
	if !tt.Checked("#E63946") {
		t.Error("选过的常用色没被勾上")
	}
	quiet(t, tt)
}

// 宿主从别处换了色，框里那一格跟着显新色号：值住在指针里，而视图只装配一轮。
func TestColorFieldFollowsHost(t *testing.T) {
	tint := s.Hex("#112233")
	tt := ui.NewTester(func() {
		ColorField("Ink", &tint, ColorFieldOptions{})
	}, 400, 200)
	tint = s.Hex("#0A0B0C")
	tt.Advance(100 * time.Millisecond)
	if !tt.HasExactText("#0A0B0C") {
		t.Errorf("框里没跟上宿主写的色号：%q", tt.Texts())
	}
	quiet(t, tt)
}
