package navigation

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

var site = []Node{{"Guides", []Node{{"Install", nil}, {"Deploy", nil}}}, {"Changelog", nil}}

func TestNavTreeAndFileNav(t *testing.T) {
	for name, build := range map[string]func(*string, map[string]bool) ui.Element{
		"NavTree": func(s *string, o map[string]bool) ui.Element { return NavTree("Docs", site, s, o) },
		"FileNav": func(s *string, o map[string]bool) ui.Element { return FileNav("Docs", site, s, o) },
	} {
		chosen, open := "", map[string]bool{}
		tt := uitest.Open(t, func() { build(&chosen, open) }, 400, 400)
		if tt.HasText("Install") {
			t.Fatalf("%s: closed folder shows children", name)
		}
		before := baseline()
		click(t, tt, "Guides")
		if !tt.HasText("Install") || !tt.Animating() || !open["Guides"] {
			t.Fatalf("%s: did not open: %v, %q", name, open, tt.Texts())
		}
		settles(t, tt, name)
		click(t, tt, "Deploy")
		if chosen != "Guides/Deploy" {
			t.Errorf("%s: chose %q", name, chosen)
		}
		leaf := sound.Tap
		if name == "FileNav" {
			leaf = sound.Select
		}
		tt.Key(0, ui.KeyUp)
		tt.Key(0, ui.KeyUp)
		tt.Key(0, ui.KeyLeft)
		tt.Frame()
		settles(t, tt, "closing")
		if tt.HasText("Install") || open["Guides"] {
			t.Errorf("%s: Left did not close the folder: %v", name, open)
		}
		cues(t, before, sound.Toggle, leaf, sound.Toggle)
	}
	panics(t, "twin labels", func() {
		render(func() { s := ""; NavTree("x", []Node{{"A", nil}, {"A", nil}}, &s, map[string]bool{}) })
	})
	for label, want := range map[string]string{"main.go": "file-code", "notes.md": "file-text", "logo.svg": "file-image", "LICENSE": "file"} {
		if got := fileIcon(Node{Label: label}, false); got != want {
			t.Errorf("fileIcon(%s) = %s", label, got)
		}
	}
	if fileIcon(Node{Label: "src", Children: []Node{}}, true) != "folder-open" {
		t.Error("an open folder is not folder-open")
	}
}

func TestAccordionNav(t *testing.T) {
	gs := []LinkGroup{{"Account", []string{"Profile", "Security"}}, {"Billing", []string{"Plans", "Invoices"}}}
	picked, opened := [2]int{-1, -1}, 0
	tt := uitest.Open(t, func() { AccordionNav("Settings", gs, &picked, &opened) }, 400, 400)
	if !tt.HasText("Profile") || tt.HasText("Plans") {
		t.Fatalf("first group should open: %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Billing")
	settles(t, tt, "AccordionNav")
	if !tt.HasText("Plans") || tt.HasText("Profile") || opened != 1 {
		t.Errorf("one at a time: open %d, %q", opened, tt.Texts())
	}
	click(t, tt, "Invoices")
	if picked != [2]int{1, 1} {
		t.Errorf("picked %v", picked)
	}
	cues(t, before, sound.Toggle, sound.Tap)
}

func TestDrilldown(t *testing.T) {
	menu := []Node{{"Settings", []Node{{"Privacy", nil}, {"Sound", nil}}}, {"Help", nil}}
	chosen := ""
	var trail []string
	tt := uitest.Open(t, func() { Drilldown("Menu", menu, &chosen, &trail, DrilldownOptions{}) }, 400, 400)
	before := baseline()
	click(t, tt, "Settings")
	if !tt.Animating() || len(trail) != 1 {
		t.Errorf("down: slid %v, trail %v", tt.Animating(), trail)
	}
	settles(t, tt, "down")
	if !tt.HasText("Privacy") || tt.HasText("Help") {
		t.Fatalf("submenu %q", tt.Texts())
	}
	click(t, tt, "Privacy")
	if chosen != "Settings/Privacy" {
		t.Errorf("chose %q", chosen)
	}
	click(t, tt, "Back")
	settles(t, tt, "up")
	if !tt.HasText("Help") || len(trail) != 0 {
		t.Errorf("back: trail %v, %q", trail, tt.Texts())
	}
	cues(t, before, sound.Tap, sound.Tap, sound.Tap)
	// 宿主自己写 trail 也要翻到那一层：镜像只到信号->指针时，探针实测下一层
	// 根本不进来（Texts 仍停着首层的 Inbox / Folder）。
	trail = []string{"Settings"}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Privacy") || tt.HasText("Help") {
		t.Errorf("宿主写 trail 后 %q", tt.Texts())
	}
	settles(t, tt, "宿主换层")
	panics(t, "bad trail", func() {
		render(func() {
			s, tr := "", []string{"Help"}
			Drilldown("x", menu, &s, &tr, DrilldownOptions{})
		})
	})
}
