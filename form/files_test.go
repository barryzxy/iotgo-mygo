package form

import (
	"image"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// TestFileFieldTakesTheFirstDrop 一次拖进来几个文件，字段只留第一个。
func TestFileFieldTakesTheFirstDrop(t *testing.T) {
	path := ""
	before := baseline()
	tt := ui.NewTester(func() { FileField("Attachment", &path, FileFieldOptions{}) }, 400, 100)
	r := find(t, tt, "Attachment")
	tt.DropFiles(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, "/tmp/a.png", "/tmp/b.png")
	tt.Frame()
	if path != "/tmp/a.png" {
		t.Errorf("path %q, want the first file dropped", path)
	}
	cues(t, before, sound.Drop)
}

func TestFileField(t *testing.T) {
	path := ""
	before := baseline()
	tt := ui.NewTester(func() {
		FileField("Attachment", &path, FileFieldOptions{})
	}, 400, 100)
	find(t, tt, "Drop a file here")
	if tt.HasText("Remove file") {
		t.Error("remove shown with no file")
	}
	click(t, tt, "Browse")
	path = "/tmp/report.pdf"
	tt.Advance(50 * time.Millisecond)
	find(t, tt, "report.pdf")
	click(t, tt, "Remove file")
	if path != "" {
		t.Errorf("path %q after removing", path)
	}
	cues(t, before, sound.Open, sound.Delete)
	panics(t, "nil path", func() { render(func() { FileField("A", nil, FileFieldOptions{}) }) })
}

func TestImageField(t *testing.T) {
	path := "/tmp/cat.png"
	pic := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 4, 4)))
	before := baseline()
	tt := ui.NewTester(func() {
		ImageField("Photo", &path, pic, ImageFieldOptions{})
	}, 400, 120)
	click(t, tt, "Replace")
	click(t, tt, "Remove image")
	if path != "" {
		t.Errorf("path %q after removing", path)
	}
	find(t, tt, "Drop an image")
	click(t, tt, "Choose image")
	cues(t, before, sound.Open, sound.Delete, sound.Open)
}

func TestBugReport(t *testing.T) {
	v := Bug{Severity: "Low"}
	before := baseline()
	tt := ui.NewTester(func() {
		BugReport(&v, []string{"Low", "High"}, BugReportOptions{})
	}, 500, 600)
	click(t, tt, "Send report")
	typeInto(t, tt, "Title", "Crash on save")
	typeInto(t, tt, "Steps to reproduce", "Open, save")
	click(t, tt, "Browse")
	click(t, tt, "Send report")
	if v.Title != "Crash on save" || v.Steps != "Open, save" {
		t.Errorf("value %+v", v)
	}
	cues(t, before, sound.Open, sound.Send)
	panics(t, "no severities", func() { render(func() { BugReport(&v, nil, BugReportOptions{}) }) })
}
