package input

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/richtext"
)

func TestRichEditor(t *testing.T) {
	doc := richtext.NewDocument(richtext.NewText("Hello"))
	changed := 0
	tt := ui.NewTester(func() {
		RichEditor(doc).OnChange(func() { changed++ })
	}, 500, 300)
	before := baseline()
	if err := tt.Click("Bold"); err != nil {
		t.Fatal(err)
	}
	if doc.Formatting().Bold != richtext.FormatOn || changed != 1 || !appended(before, sound.Toggle) {
		t.Errorf("bold %v, changed %d", doc.Formatting().Bold, changed)
	}
	// 工具条整座岛随文档重建（doc.Formatting 内部读的是文档自己的信号），所以不经
	// 工具条从别处翻一下格式，勾选也一样跟上。
	wantChecked(t, tt, "Bold", true)
	doc.ToggleItalic()
	wantChecked(t, tt, "Italic", true)
	quiet(t, tt)
}

func TestMarkdownEditor(t *testing.T) {
	source, changed := "", 0
	tt := ui.NewTester(func() {
		MarkdownEditor(&source, MarkdownEditorOptions{}).OnChange(func() { changed++ })
	}, 700, 300)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("# Hello")
	settles(t, tt, "MarkdownEditor preview")
	if source != "# Hello" || changed == 0 || !tt.HasText("Hello") || !appended(before, sound.Tick) {
		t.Errorf("source %q, changed %d, texts %q", source, changed, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("# Goodbye")
	if !tt.FrameRequested() {
		t.Error("second edit did not cross-fade")
	}
	settles(t, tt, "MarkdownEditor second preview")
	if !tt.HasText("Goodbye") {
		t.Error("second preview missing")
	}
}

func TestNoteInput(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { NoteInput(&value, "Write a note") }, 500, 300)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	settles(t, tt, "NoteInput placeholder")
	tt.Type("A note")
	if value != "A note" || !appended(before, sound.Tick) {
		t.Errorf("value %q", value)
	}
}

func TestQuantityInput(t *testing.T) {
	value, changed := 1, 0
	tt := ui.NewTester(func() {
		QuantityInput("Items", &value, QuantityInputOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	before := baseline()
	if err := tt.Click("Increase Items"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "QuantityInput value")
	if value != 2 || changed != 1 || !appended(before, sound.Tick) {
		t.Errorf("value %d, changed %d", value, changed)
	}
}

func TestIPField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { IPField(&value, IPFieldOptions{}) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("192168001001")
	if value != "192.168.001.001" || tt.HasText("Each octet") {
		t.Errorf("value %q, texts %q", value, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("9999")
	if !tt.HasText("Each octet must be 0 through 255.") {
		t.Error("IP range error missing")
	}
}

func TestPortField(t *testing.T) {
	value := 80
	tt := ui.NewTester(func() { PortField("Port", &value, PortFieldOptions{}) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("70000")
	if value != 80 || !tt.HasText("Use a port from 1 through 65535.") {
		t.Errorf("value %d, texts %q", value, tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("8080")
	if value != 8080 {
		t.Errorf("value %d", value)
	}
}

func TestMaskedField(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() { MaskedField("Serial", &value, "###-##", MaskedFieldOptions{}) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("123456")
	if value != "123-45" {
		t.Errorf("value %q", value)
	}
}

func TestTemplateField(t *testing.T) {
	value := "Hello "
	tt := ui.NewTester(func() {
		TemplateField("Template", &value, []string{"name", "date"}, TemplateFieldOptions{})
	}, 500, 300)
	before := baseline()
	if err := tt.Click("Insert variable"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("name"); err != nil {
		t.Fatal(err)
	}
	if value != "Hello {name}" || !appended(before, sound.Select) {
		t.Errorf("value %q", value)
	}
}

func TestAutosizeInput(t *testing.T) {
	value := ""
	tt := ui.NewTester(func() {
		AutosizeInput(&value, AutosizeInputOptions{Placeholder: "Name"}).Label("Sized name")
	}, 500, 200)
	tt.Frame()
	// 宽度要等一次布局之后才知道，所以 tester 是量盒子量出来的。
	initial := find(t, tt, "Sized name").W
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("A much longer name")
	tt.Frame()
	settles(t, tt, "AutosizeInput width")
	grown := find(t, tt, "Sized name").W
	if grown <= initial || !appended(before, sound.Tick) {
		t.Errorf("width %v, initial %v", grown, initial)
	}
}

func TestInputGroup(t *testing.T) {
	host, port, clicked := "", "", 0
	tt := ui.NewTester(func() {
		_, action := InputGroup([]string{"Host", "Port"}, []*string{&host, &port}, "Connect")
		action.OnClick(func() { clicked++ })
	}, 500, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("localhost")
	tt.Key(0, ui.KeyTab)
	tt.Type("8080")
	if host != "localhost" || port != "8080" {
		t.Errorf("%q %q", host, port)
	}
	before := baseline()
	if err := tt.Click("Connect"); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 || !appended(before, sound.Tap) {
		t.Errorf("clicked %d", clicked)
	}
}

func TestFileNameField(t *testing.T) {
	name := ""
	tt := ui.NewTester(func() { FileNameField("File", &name, "pdf", FileNameFieldOptions{}) }, 400, 200)
	tt.Key(0, ui.KeyTab)
	tt.Type("report")
	if name != "report" || !tt.HasText(".pdf") {
		t.Errorf("name %q, texts %q", name, tt.Texts())
	}
}

func TestConfirmPassword(t *testing.T) {
	password, confirm := "", ""
	tt := ui.NewTester(func() { ConfirmPassword(&password, &confirm, ConfirmPasswordOptions{}) }, 400, 240)
	before := baseline()
	tt.Key(0, ui.KeyTab)
	tt.Type("secret")
	tt.Key(0, ui.KeyTab)
	tt.Type("secret")
	if !tt.HasText("Confirm password") || !appended(before, sound.Success) {
		t.Errorf("texts %q, cues %v", tt.Texts(), sound.Recent())
	}
}
