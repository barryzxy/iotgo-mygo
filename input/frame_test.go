package input

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// strokes lists border rows down the column x.
func strokes(tt *ui.Tester, x int, border style.Color) []int {
	img := tt.Image()
	var ys []int
	on := false
	for y := range img.Bounds().Dy() {
		hit := near(img, x, y, border)
		if hit && !on {
			ys = append(ys, y)
		}
		on = hit
	}
	return ys
}

func TestFieldsDrawOneFrame(t *testing.T) {
	var s string
	var f float64
	var locked bool
	fields := map[string]func(){
		"SearchField":     func() { SearchField(&s, SearchFieldOptions{}) },
		"ClearableField":  func() { ClearableField("Name", &s, ClearableFieldOptions{}) },
		"CardNumberField": func() { CardNumberField(&s, CardNumberFieldOptions{}) },
		"AdornedField":    func() { AdornedField("Price", &s, nil, nil, AdornedFieldOptions{}) },
		"PasswordField":   func() { PasswordField("Password", &s, PasswordFieldOptions{}) },
		"FileNameField":   func() { FileNameField("File", &s, "txt", FileNameFieldOptions{}) },
		"PercentField":    func() { PercentField("Rate", &f) },
		"PhoneField":      func() { PhoneField("Phone", &s, PhoneFieldOptions{}) },
		"SlugField":       func() { SlugField(func() string { return "Title" }, &s, &locked, SlugFieldOptions{}) },
		"URLField":        func() { URLField("Site", &s, URLFieldOptions{}) },
	}
	for name, field := range fields {
		s, f, locked = "", 0, false
		var th *ui.Theme
		tt := ui.NewTester(func() {
			c := ui.Current()
			th = ui.Untrack(c.Theme)
			ui.Column().Style(style.Width(400), style.Padding(10)).Children(func() { field() })
		}, 420, 160)
		tt.Frame()
		ys := strokes(tt, 240, th.Border)
		if len(ys) < 2 {
			t.Fatalf("%s: frame not found, strokes at %v", name, ys)
		}
		mid := (ys[0] + ys[1]) / 2
		if p := tt.Image().RGBAAt(240, mid); !near(tt.Image(), 240, mid, th.Background) {
			t.Errorf("%s: input fill %v inside the frame, want %v", name, p, th.Background)
		}
	}
}
