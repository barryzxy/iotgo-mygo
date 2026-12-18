package input

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestPercentFieldClampsTypedText(t *testing.T) {
	value := 42.0
	tt := ui.NewTester(func() { PercentField("Progress", &value) }, 300, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("150")
	if value != 100 {
		t.Errorf("value %v", value)
	}
	before := baseline()
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("NaN")
	if value != 100 || !appended(before) {
		t.Errorf("value %v, cues %v", value, sound.Recent())
	}
}

// 百分比字段只同步了自己的编辑；宿主换值须刷新文本，轮询不能抹掉非法草稿或冒充用户通知。
func TestPercentFieldFollowsHost(t *testing.T) {
	value, seen, changed := 42.0, 0.0, 0
	tt := ui.NewTester(func() {
		PercentField("Progress", &value).OnChange(func() { changed++; seen = value })
	}, 300, 200)
	before := baseline()
	want := func(text string, number float64, notifications int) {
		t.Helper()
		tt.Advance(100 * time.Millisecond)
		info, ok := tt.AccessByRole(ui.RoleTextField, "Progress")
		if !ok || info.Value != text || value != number || changed != notifications {
			t.Errorf("文本=%q 存在=%v 数值=%v 通知=%d，期望 %q/%v/%d", info.Value, ok, value, changed, text, number, notifications)
		}
	}
	value = 12.5
	want("12.5", value, 0)
	if err := tt.Click("Progress"); err != nil {
		t.Fatal(err)
	}
	tt.Command("selectAll")
	tt.Type("NaN")
	want("NaN", value, 0)
	if !appended(before) {
		t.Errorf("外写或非法草稿触发音效: %v", sound.Recent())
	}
	value = 8
	want("8", value, 0)
	tt.Command("selectAll")
	tt.Type("075")
	want("075", 75, 1)
	if seen != 75 {
		t.Errorf("回调读到旧值 %v", seen)
	}
	value = 90
	want("90", value, 1)
	tt.Key(0, ui.KeyUp)
	want("91", 91, 2)
	if seen != 91 || !appended(before, sound.Tick, sound.Tick) {
		t.Errorf("回调数值=%v 音效=%v", seen, sound.Recent())
	}
	quiet(t, tt)
}

func TestAutocompleteStaysDismissed(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { Autocomplete("Fruit", &value, []string{"Apple", "Pear"}) }, 400, 240)
	tt.Key(0, ui.KeyTab)
	tt.Type("ap")
	if !tt.HasText("Apple") {
		t.Fatal("suggestion missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Apple") {
		t.Error("dismissed suggestion reopened")
	}
}

func TestMentionStaysDismissed(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { MentionInput("Comment", &value, []string{"Ada", "Grace"}) }, 400, 240)
	tt.Key(0, ui.KeyTab)
	tt.Type("@a")
	if !tt.HasText("Ada") {
		t.Fatal("mention missing")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if tt.HasText("Ada") {
		t.Error("dismissed mention reopened")
	}
}

func TestASCIIFormatters(t *testing.T) {
	if got := groupDigits("１２34", []int{3, 3, 4}); got != "34" {
		t.Errorf("phone digits %q", got)
	}
	if got := groupCardDigits("４２42"); got != "42" {
		t.Errorf("card digits %q", got)
	}
	if got := formatExpiry("１２30"); got != "30" {
		t.Errorf("expiry digits %q", got)
	}
	if got := formatIBAN("ＧＢ29"); got != "29" {
		t.Errorf("IBAN digits %q", got)
	}
}

func TestNumberFieldPrecision(t *testing.T) {
	for _, tc := range []struct {
		step float64
		want string
	}{{0.0001, "0.0001"}, {0.25, "0.25"}, {0.125, "0.125"}} {
		t.Run(tc.want, func(t *testing.T) {
			value := 0.0
			tt := ui.NewTester(func() {
				NumberField("Precision", &value, NumberFieldOptions{Max: 10, Step: tc.step})
			}, 400, 200)
			if err := tt.Click("Increase Precision"); err != nil {
				t.Fatal(err)
			}
			if value != tc.step || !tt.HasText(tc.want) {
				t.Errorf("value %v, texts %q", value, tt.Texts())
			}
		})
	}
}

func TestNumberFieldNoChangeAtLimit(t *testing.T) {
	value, changed := 0.9999, 0
	tt := ui.NewTester(func() {
		NumberField("Precision", &value, NumberFieldOptions{Max: 1, Step: 0.0001}).OnChange(func() { changed++ })
	}, 400, 200)
	if err := tt.Click("Increase Precision"); err != nil {
		t.Fatal(err)
	}
	if value != 1 || changed != 1 {
		t.Fatalf("value %v, changed %d", value, changed)
	}
	before := baseline()
	if err := tt.Click("Increase Precision"); err != nil {
		t.Fatal(err)
	}
	if changed != 1 || !appended(before) {
		t.Errorf("changed %d, cues %v", changed, sound.Recent())
	}
}

func TestOTPInitialCompletePlaysNoCue(t *testing.T) {
	value := "1234"
	before := baseline()
	ui.NewTester(func() { OTPInput(&value, 4, OTPInputOptions{}) }, 400, 200)
	if !appended(before) {
		t.Error("initial complete OTP played a cue")
	}
}

func TestOTPProgrammaticFillPlaysNoCue(t *testing.T) {
	value := "12"
	tt := ui.NewTester(func() { OTPInput(&value, 4, OTPInputOptions{}) }, 400, 200)
	before := baseline()
	value = "1234"
	tt.Frame()
	if !appended(before) {
		t.Error("programmatic OTP completion played a cue")
	}
}

func TestInputValidation(t *testing.T) {
	panics(t, "TextField value", func() { ui.Render(func() { TextField("Email", nil, TextFieldOptions{}) }, 10, 10, 1) })
	panics(t, "TextArea value", func() { ui.Render(func() { TextArea(nil, TextAreaOptions{}) }, 10, 10, 1) })
	panics(t, "PasswordField value", func() {
		ui.Render(func() { PasswordField("Password", nil, PasswordFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "SearchField value", func() { ui.Render(func() { SearchField(nil, SearchFieldOptions{}) }, 10, 10, 1) })
	panics(t, "NumberField value", func() {
		ui.Render(func() { NumberField("Count", nil, NumberFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "CurrencyField value", func() {
		ui.Render(func() { CurrencyField("Price", nil, CurrencyFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "PercentField value", func() { ui.Render(func() { PercentField("Progress", nil) }, 10, 10, 1) })
	panics(t, "UnitField unit", func() {
		v := 1.0
		unit := "px"
		ui.Render(func() { UnitField("Size", &v, &unit, nil, UnitFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "OTP length", func() { ui.Render(func() { OTPInput(new(string), 0, OTPInputOptions{}) }, 10, 10, 1) })
	panics(t, "TokenField tags", func() {
		ui.Render(func() { TokenField(nil, new(string), TokenFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "MentionInput items", func() { ui.Render(func() { MentionInput("Comment", new(string), nil) }, 10, 10, 1) })
	panics(t, "EditableText value", func() { ui.Render(func() { EditableText(nil, EditableTextOptions{}) }, 10, 10, 1) })
	panics(t, "Autocomplete items", func() { ui.Render(func() { Autocomplete("Fruit", new(string), nil) }, 10, 10, 1) })
	panics(t, "Combobox option", func() { ui.Render(func() { Combobox("Choice", new(string), nil) }, 10, 10, 1) })
	panics(t, "MultiCombo options", func() { ui.Render(func() { MultiCombo("Choose", new([]string), nil) }, 10, 10, 1) })
	panics(t, "AddressField value", func() { ui.Render(func() { AddressField(nil, AddressFieldOptions{}) }, 10, 10, 1) })
	panics(t, "NameField value", func() {
		ui.Render(func() { NameField(nil, new(string), NameFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "CardNumberField value", func() {
		ui.Render(func() { CardNumberField(nil, CardNumberFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "ExpiryField value", func() { ui.Render(func() { ExpiryField(nil, ExpiryFieldOptions{}) }, 10, 10, 1) })
	panics(t, "CVCField value", func() { ui.Render(func() { CVCField(nil, CVCFieldOptions{}) }, 10, 10, 1) })
	panics(t, "IBANField value", func() { ui.Render(func() { IBANField(nil, IBANFieldOptions{}) }, 10, 10, 1) })
	panics(t, "SlugField title", func() {
		ui.Render(func() { SlugField(nil, new(string), new(bool), SlugFieldOptions{}) }, 10, 10, 1)
	})
	panics(t, "SlugField slug", func() {
		ui.Render(func() {
			SlugField(func() string { return "Title" }, nil, new(bool), SlugFieldOptions{})
		}, 10, 10, 1)
	})
}
