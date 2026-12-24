package input

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestOTPInput(t *testing.T) {
	value, changed := "", 0
	tt := ui.NewTester(func() {
		OTPInput(&value, 4, OTPInputOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("1234")
	if value != "1234" || changed == 0 || !appended(before, sound.Tick, sound.Success) {
		t.Errorf("value %q, changed %d, cues %v", value, changed, sound.Recent())
	}
}

func TestPinInput(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { PinInput(&value, 4, PinInputOptions{}) }, 400, 200)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("12")
	settles(t, tt, "PinInput dots")
	if value != "12" || textCount(tt, "•") != 2 || !appended(before, sound.Tick) {
		t.Errorf("value %q, texts %q", value, tt.Texts())
	}
}

func textCount(tt *ui.Tester, want string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == want {
			n++
		}
	}
	return n
}

func TestTagInput(t *testing.T) {
	tags := []string{}
	draft := ""
	tt := ui.NewTester(func() { TokenField(&tags, &draft, TokenFieldOptions{}) }, 400, 240)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("design,")
	if len(tags) != 1 || tags[0] != "design" || !appended(before, sound.Pop) {
		t.Fatalf("tags %q, cues %v", tags, sound.Recent())
	}
	tt.Key(0, ui.KeyBackspace)
	if len(tags) != 0 || !appended(before, sound.Delete) {
		t.Errorf("tags %q, cues %v", tags, sound.Recent())
	}
}

func TestMentionInput(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { MentionInput("Comment", &value, []string{"Ada", "Grace"}) }, 400, 240)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("Hello @a")
	if err := tt.Click("Ada"); err != nil {
		t.Fatal(err)
	}
	if value != "Hello @Ada " || !appended(before, sound.Select) {
		t.Errorf("value %q, cues %v", value, sound.Recent())
	}
}

func TestCommandInput(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { CommandInput("Command", &value, []string{"delete", "duplicate"}) }, 400, 240)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("/del")
	if err := tt.Click("delete"); err != nil {
		t.Fatal(err)
	}
	if value != "/delete " || !appended(before, sound.Select) {
		t.Errorf("value %q", value)
	}
}

func TestInlineEdit(t *testing.T) {
	value, changed := "Draft", 0
	tt := ui.NewTester(func() {
		EditableText(&value, EditableTextOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	before := baseline()
	if err := tt.Click("Edit text"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("New title")
	tt.Key(0, ui.KeyEnter)
	if value != "New title" || changed != 1 || !appended(before, sound.Open, sound.Success) {
		t.Errorf("value %q, changed %d", value, changed)
	}
}

// Escape 不保存就把字段收回去，所以听起来像是离开。
func TestInlineEditEscape(t *testing.T) {
	value := "Draft"
	tt := ui.NewTester(func() { EditableText(&value, EditableTextOptions{}) }, 400, 200)
	before := baseline()
	if err := tt.Click("Edit text"); err != nil {
		t.Fatal(err)
	}
	tt.Type("x")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if value != "Draft" || !appended(before, sound.Open, sound.Close) {
		t.Errorf("value %q, cues %v", value, sound.Recent())
	}
}

func TestEditableTitle(t *testing.T) {
	value := "Draft"
	tt := ui.NewTester(func() { EditableTitle(&value, EditableTitleOptions{}) }, 400, 200)
	if err := tt.Click("Edit text"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("New")
	tt.Key(0, ui.KeyEnter)
	if value != "New" {
		t.Errorf("value %q", value)
	}
}

func TestAutocomplete(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { Autocomplete("Fruit", &value, []string{"Apple", "Pear"}) }, 400, 240)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("ap")
	if err := tt.Click("Apple"); err != nil {
		t.Fatal(err)
	}
	if value != "Apple" || !appended(before, sound.Select) {
		t.Errorf("value %q", value)
	}
	tt.Frame()
	// 断的是「列表已经收起来」，不是「屏幕上没有 Apple 这几个字」：1.0.0-beta.15 起
	// Texts() 把输入框里的内容也算作一条文本（#3411），选中的那条建议正躺在框里，
	// HasText 于是恒真。按名字点一下才算问到列表本身——点不到才说明它真的没了。
	if err := tt.Click("Apple"); err == nil {
		t.Error("selected suggestion reopened")
	}
}

func TestComboField(t *testing.T) {
	selected, changed := "One", 0
	tt := ui.NewTester(func() {
		Combobox("Choice", &selected, []string{"One", "Two"}).OnChange(func() { changed++ })
	}, 400, 240)
	before := baseline()
	if err := tt.Click("Choice"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "Combobox popup")
	if changed != 0 || selected != "One" {
		t.Fatalf("opening chose %q", selected)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Two")
	tt.Key(0, ui.KeyEnter)
	if selected != "Two" || changed != 1 || !appended(before, sound.Select) {
		t.Errorf("selected %q, changed %d", selected, changed)
	}
}

func TestMultiCombo(t *testing.T) {
	chosen := []string{}
	tt := ui.NewTester(func() { MultiCombo("Choose", &chosen, []string{"One", "Two"}) }, 400, 240)
	before := baseline()
	if err := tt.Click("Choose"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Two")
	tt.Key(0, ui.KeyEnter)
	if len(chosen) != 1 || chosen[0] != "Two" || !appended(before, sound.Pop) {
		t.Fatalf("chosen %q", chosen)
	}
	if err := tt.Click("Remove Two"); err != nil {
		t.Fatal(err)
	}
	if len(chosen) != 0 || !appended(before, sound.Delete) {
		t.Errorf("chosen %q", chosen)
	}
}

func TestAddressField(t *testing.T) {
	value := Address{}
	tt := ui.NewTester(func() { AddressField(&value, AddressFieldOptions{}) }, 500, 300)
	tt.Key(0, ui.KeyTab)
	tt.Type("1 Main")
	tt.Key(0, ui.KeyTab)
	tt.Type("Springfield")
	if value.Street != "1 Main" || value.City != "Springfield" {
		t.Errorf("address %+v", value)
	}
}

func TestNameField(t *testing.T) {
	given, family := "", ""
	tt := ui.NewTester(func() { NameField(&given, &family, NameFieldOptions{}) }, 500, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("Ada")
	tt.Key(0, ui.KeyTab)
	tt.Type("Lovelace")
	if given != "Ada" || family != "Lovelace" {
		t.Errorf("%q %q", given, family)
	}
}

func TestCardNumberField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { CardNumberField(&value, CardNumberFieldOptions{}) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("4242424242424242")
	if value != "4242 4242 4242 4242" {
		t.Errorf("value %q", value)
	}
}

func TestExpiryField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { ExpiryField(&value, ExpiryFieldOptions{}) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("1330")
	if value != "13/30" || !tt.HasText("Use a month from 01 to 12.") {
		t.Errorf("value %q, texts %q", value, tt.Texts())
	}
}

func TestCVCField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { CVCField(&value, CVCFieldOptions{}) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("12")
	if value != "12" || !tt.HasText("Use three or four digits.") {
		t.Errorf("value %q, texts %q", value, tt.Texts())
	}
}

func TestIBANField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { IBANField(&value, IBANFieldOptions{}) }, 500, 240)
	tt.Key(0, ui.KeyTab)
	tt.Type("GB29NWBK60161331926819")
	if value != "GB29 NWBK 6016 1331 9268 19" || tt.HasText("Check the IBAN checksum.") {
		t.Errorf("value %q, texts %q", value, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("GB29NWBK60161331926818")
	if !tt.HasText("Check the IBAN checksum.") {
		t.Error("invalid checksum missing")
	}
}

func TestSlugField(t *testing.T) {
	title := ui.NewSignal("My First Post")
	slug, locked, changed := "", false, 0
	tt := ui.NewTester(func() {
		SlugField(title.Get, &slug, &locked, SlugFieldOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	if slug != "my-first-post" {
		t.Fatalf("slug %q", slug)
	}
	before := baseline()
	if err := tt.Click("Lock Slug"); err != nil {
		t.Fatal(err)
	}
	if !locked || changed == 0 || !appended(before, sound.Toggle) {
		t.Errorf("locked %v, changed %d", locked, changed)
	}
	title.Set("New Title")
	tt.Frame()
	if slug != "my-first-post" {
		t.Error("locked slug followed the title")
	}
}

func TestSlugFieldFollowsTheTitle(t *testing.T) {
	title := ui.NewSignal("My First Post")
	slug, locked := "", false
	tt := ui.NewTester(func() {
		SlugField(title.Get, &slug, &locked, SlugFieldOptions{})
	}, 400, 200)
	title.Set("  Renamed Again! ")
	tt.Frame()
	if slug != "renamed-again" {
		t.Fatalf("slug %q after the title was renamed", slug)
	}
}
