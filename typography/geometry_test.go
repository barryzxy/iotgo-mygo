package typography

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
)

func TestInlineCodeHugsText(t *testing.T) {
	width := float32(0)
	tt := uitest.Open(t, func() {
		width = InlineCode("x").LayoutBounds().W
	}, 300, 200)
	tt.Frame()
	if width >= 300 {
		t.Errorf("code pill stretched to %v", width)
	}
	quiet(t, tt)
}

func TestHighlightHugsText(t *testing.T) {
	width := float32(0)
	tt := uitest.Open(t, func() {
		width = Highlight("mm").LayoutBounds().W
	}, 300, 200)
	tt.Frame()
	if width >= 300 {
		t.Errorf("highlight stretched to %v", width)
	}
	quiet(t, tt)
}

func TestAbbrHugsText(t *testing.T) {
	width := float32(0)
	tt := uitest.Open(t, func() {
		width = Abbr("API", "Application Programming Interface").LayoutBounds().W
	}, 300, 200)
	tt.Frame()
	if width >= 300 {
		t.Errorf("abbreviation stretched to %v", width)
	}
	quiet(t, tt)
}
