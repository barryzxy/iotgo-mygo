package input

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTextField(t *testing.T) {
	value, changed := "", 0
	errorText := ui.NewSignal("")
	tt := ui.NewTester(func() {
		TextField("Email", &value, TextFieldOptions{Placeholder: "name@example.com", Help: "We never share it.", Error: errorText.Get}).OnChange(func() { changed++ })
	}, 400, 240)
	find(t, tt, "We never share it.")
	before := baseline()
	r := find(t, tt, "Email")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 20})
	settles(t, tt, "TextField focus")
	tt.Type("bad")
	if changed == 0 || !appended(before, sound.Tick) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
	wanted := "Enter a valid address."
	errorText.Set(wanted)
	tt.Frame()
	settles(t, tt, "TextField error")
	find(t, tt, wanted)
}

func TestTextArea(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		TextArea(&value, TextAreaOptions{Placeholder: "Notes"}).Label("Notes box")
	}, 400, 300)
	tt.Frame()
	// 1.0 视图 runs before the layout, so the box is measured from the tester。
	// once a 帧 has been 绘制。
	box := find(t, tt, "Notes box")
	initial := box.H
	before := baseline()
	tt.ClickAt(box.Center())
	tt.Type("one\ntwo\nthree\nfour\nfive")
	tt.Frame()
	settles(t, tt, "TextArea height")
	if grown := find(t, tt, "Notes box").H; grown <= initial {
		t.Errorf("height %v, initial %v", grown, initial)
	}
	if !appended(before, sound.Tick) {
		t.Error("typing played no cue")
	}
}

func TestTextAreaBuffer(t *testing.T) {
	buf, changed := ui.NewTextBuffer(""), 0
	tt := ui.NewTester(func() {
		b := TextArea(nil, TextAreaOptions{Buffer: buf, Placeholder: "Notes"})
		b.OnChange(func() { changed++ })
		b.Label("Notes box")
	}, 400, 300)
	tt.Frame()
	initial := find(t, tt, "Notes box").H
	before := baseline()
	tt.ClickAt(find(t, tt, "Notes box").Center())
	tt.Type("one\ntwo\nthree\nfour\nfive")
	tt.Frame()
	settles(t, tt, "TextAreaBuffer height")
	if buf.String() != "one\ntwo\nthree\nfour\nfive" {
		t.Fatalf("buffer holds %q", buf.String())
	}
	if changed == 0 || !appended(before, sound.Tick) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
	if grown := find(t, tt, "Notes box").H; grown <= initial {
		t.Errorf("height %v, initial %v", grown, initial)
	}
}

// 只读格子的底色是「主题背景压暗一格」。混的时候必须拿主题读出来的那份：
// style.Color.Mix 把 s.Palette 符号色当黑色参与混合（文档写明要先 Resolve），所以背色
// 一旦取自 Palette，浅色主题下也能混出一整块纯黑——串口与网络那两页的接收区黑底
// 就是这么来的。这里既量「没被混黑」，也量「压暗一格」确实还在。
func TestReadOnlyFieldKeepsTheThemePaper(t *testing.T) {
	value := ""
	var paper s.Color
	tt := ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(ui.LightTheme())
		th := ui.Untrack(c.Theme)
		paper = th.Resolve(th.Background)
		ui.Column().Style(s.Padding(20)).Children(func() {
			TextArea(&value, TextAreaOptions{ReadOnly: true, MinLines: 3, MaxLines: 3,
				Placeholder: "Notes"}).Label("Notes box")
			TextInput(&value, TextInputOptions{ReadOnly: true}).Label("Name box")
		})
	}, 400, 300)
	tt.Frame()
	img := tt.Image()
	for _, name := range []string{"Notes box", "Name box"} {
		box := find(t, tt, name)
		// 取框内右下角：提示词只占左上几行，那里必定是干净的底色。
		p := img.RGBAAt(int(box.X+box.W)-8, int(box.Y+box.H)-8)
		if p.R < 128 || p.G < 128 || p.B < 128 {
			t.Errorf("%s 在浅色主题下的底色是 %v/%v/%v，被混成了黑", name, p.R, p.G, p.B)
			continue
		}
		if got, want := int(p.R)+int(p.G)+int(p.B), int(paper.R)+int(paper.G)+int(paper.B); got >= want {
			t.Errorf("%s 的只读底色没比可输入的暗一格：got %v, paper %v", name, got, want)
		}
	}
}

func TestTextAreaTakesOneBinding(t *testing.T) {
	panics(t, "TextArea both bindings", func() {
		s, buf := "", ui.NewTextBuffer("")
		ui.Render(func() { TextArea(&s, TextAreaOptions{Buffer: buf}) }, 10, 10, 1)
	})
	panics(t, "TextArea no binding", func() {
		ui.Render(func() { TextArea(nil, TextAreaOptions{}) }, 10, 10, 1)
	})
}

func TestPasswordField(t *testing.T) {
	value, changed := "", 0
	tt := ui.NewTester(func() {
		PasswordField("Password", &value, PasswordFieldOptions{Placeholder: "Password"}).OnChange(func() { changed++ })
	}, 400, 240)
	before := baseline()
	r := find(t, tt, "Password")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 10})
	tt.Type("Abcdef1!")
	if value == "" || changed == 0 || !appended(before, sound.Tick) {
		t.Error("password did not change")
	}
	if err := tt.Click("Reveal Password"); err != nil {
		t.Fatal(err)
	}
	if changed < 2 || !appended(before, sound.Toggle) {
		t.Error("reveal did not toggle")
	}
}

func TestSearchInput(t *testing.T) {
	value, changed := "", 0
	tt := ui.NewTester(func() {
		root := SearchField(&value, SearchFieldOptions{})
		root.OnChange(func() { changed++ })
	}, 400, 200)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("query")
	if value != "query" || changed == 0 {
		t.Fatal("search did not change")
	}
	settles(t, tt, "SearchField clear")
	if err := tt.Click("Clear search"); err != nil {
		t.Fatal(err)
	}
	if value != "" || !appended(before, sound.Close) {
		t.Error("clear button failed")
	}
	tt.Key(0, ui.KeyTab)
	tt.Type("again")
	if value != "again" {
		t.Fatal("input did not regain focus")
	}
	tt.Key(0, ui.KeyEscape)
	if value != "" {
		t.Error("Escape did not clear")
	}
}

func TestEmailField(t *testing.T) {
	value, changed := "", 0
	tt := ui.NewTester(func() {
		EmailField("Email", &value, EmailFieldOptions{Placeholder: "Email"}).OnChange(func() { changed++ })
	}, 400, 240)
	r := find(t, tt, "Email")
	tt.ClickAt(ui.Point{X: r.X + 20, Y: r.Y + r.H + 10})
	tt.Type("bad")
	tt.ClickAt(ui.Point{X: 390, Y: 230})
	settles(t, tt, "EmailField error")
	find(t, tt, "Enter a valid email address.")
	if changed == 0 {
		t.Error("input did not change")
	}
}

func TestURLField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		URLField("Site", &value, URLFieldOptions{Placeholder: "example.com"})
	}, 400, 240)
	tt.Key(0, ui.KeyTab)
	tt.Type("%")
	tt.ClickAt(ui.Point{X: 390, Y: 230})
	settles(t, tt, "URLField error")
	find(t, tt, "Enter a valid URL host.")
}

func TestPhoneField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		PhoneField("Phone", &value, PhoneFieldOptions{Placeholder: "555"})
	}, 400, 200)
	r := find(t, tt, "Phone")
	tt.ClickAt(ui.Point{X: r.X + 40, Y: r.Y + r.H + 10})
	tt.Type("15551234567")
	if value != "155 512 3456 7" {
		t.Errorf("value %q", value)
	}
}

func TestNumberField(t *testing.T) {
	value := 4.0
	tt := ui.NewTester(func() { NumberField("Copies", &value, NumberFieldOptions{}) }, 300, 200)
	before := baseline()
	if err := tt.Click("Increase Copies"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "NumberField value")
	if value != 5 || !appended(before, sound.Tick) {
		t.Errorf("value %v, cues %v", value, sound.Recent())
	}
}

func TestCurrencyField(t *testing.T) {
	value := 1.234
	tt := ui.NewTester(func() { CurrencyField("Price", &value, CurrencyFieldOptions{}) }, 400, 200)
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	if value != 1.24 {
		t.Errorf("value %v", value)
	}
}

func TestPercentField(t *testing.T) {
	value := 99.0
	tt := ui.NewTester(func() { PercentField("Progress", &value) }, 300, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyUp)
	tt.Key(0, ui.KeyUp)
	if value != 100 {
		t.Errorf("value %v", value)
	}
}

func TestUnitField(t *testing.T) {
	value, changed := 2.0, 0
	unit := "kg"
	tt := ui.NewTester(func() {
		UnitField("Weight", &value, &unit, []string{"g", "kg"}, UnitFieldOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	before := baseline()
	if err := tt.Click("kg"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("g"); err != nil {
		t.Fatal(err)
	}
	if unit != "g" || changed != 1 || !appended(before, sound.Select) {
		t.Errorf("unit %q, changed %d", unit, changed)
	}
}
