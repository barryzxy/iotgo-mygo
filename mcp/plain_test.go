package mcp

import (
	"errors"
	"strings"
	"testing"
)

func TestURLNamesLoopbackAndPath(t *testing.T) {
	got := URL(27681)
	if got != "http://127.0.0.1:27681/mcp" {
		t.Errorf("URL(27681) = %q", got)
	}
}

func TestNewDefaultsAndClamp(t *testing.T) {
	wait := WaitBounds{Default: 500, Least: 50, Most: 30000}
	o := NewDefaults(27681, wait)
	if !o.Enabled || o.Port != 27681 || o.MaxWaitMS != 500 || o.MinSendGapMS != 20 {
		t.Errorf("NewDefaults gave %+v", o)
	}
	// Clamp pushes an out-of-range port and wait back to the branch's own values.
	bad := Options{Port: 99999, MaxWaitMS: -5, MinSendGapMS: 99999}
	got := Clamp(bad, 27681, wait)
	if got.Port != 27681 {
		t.Errorf("clamped port = %d, want 27681", got.Port)
	}
	if got.MaxWaitMS != 500 {
		t.Errorf("clamped wait = %d, want default 500", got.MaxWaitMS)
	}
	if got.MinSendGapMS != wait.Most {
		t.Errorf("clamped gap = %d, want ceiling %d", got.MinSendGapMS, wait.Most)
	}
}

func TestClampMSBounds(t *testing.T) {
	wait := WaitBounds{Least: 10, Most: 100}
	if ClampMS(1, wait) != 10 {
		t.Error("ClampMS below floor should rise to Least")
	}
	if ClampMS(1000, wait) != 100 {
		t.Error("ClampMS above ceiling should fall to Most")
	}
	if ClampMS(50, wait) != 50 {
		t.Error("ClampMS inside range should pass through")
	}
}

func TestDefaultPortReadsTable(t *testing.T) {
	if DefaultPort("iotgo-serial") != 27681 {
		t.Errorf("serial row = %d", DefaultPort("iotgo-serial"))
	}
	if DefaultPort("iotgo-modbus") != 27683 {
		t.Errorf("modbus row = %d", DefaultPort("iotgo-modbus"))
	}
	if DefaultPort("no-such-app") != 0 {
		t.Error("a name with no row must yield 0")
	}
}

func TestCheckPortRow(t *testing.T) {
	if err := CheckPortRow("iotgo-serial"); err != nil {
		t.Errorf("a real row must pass: %v", err)
	}
	if err := CheckPortRow("no-such-app"); err == nil {
		t.Error("a missing row must fail")
	}
	// A temporary collision is what CheckPortRow exists to catch; restore after.
	Ports["iotgo-collide"] = 27681
	if err := CheckPortRow("iotgo-collide"); err == nil {
		t.Error("two apps on one port must fail")
	}
	delete(Ports, "iotgo-collide")
}

func TestDocsAgreeWithPort(t *testing.T) {
	good := []byte("knock on http://127.0.0.1:27681/mcp")
	bad := []byte("no number here")
	if err := DocsAgreeWithPort("iotgo-serial", good); err != nil {
		t.Errorf("a doc naming the port must pass: %v", err)
	}
	if err := DocsAgreeWithPort("iotgo-serial", good, bad); err == nil {
		t.Error("a doc missing the port must fail")
	}
}

func TestUsageNamesTheDefaultPort(t *testing.T) {
	got := Usage("head line\n", 27681)
	if !strings.HasPrefix(got, "head line") {
		t.Error("Usage must lead with the branch's own headline")
	}
	if !strings.Contains(got, "default 27681") {
		t.Error("Usage must name the default port in the flag table")
	}
}

func TestParseArgs(t *testing.T) {
	wait := WaitBounds{Default: 500, Least: 10, Most: 60000}
	t.Run("good flags", func(t *testing.T) {
		a, err := ParseArgs([]string{"--mcp", "--read-only", "--mcp-port=29000", "/some/file"},
			"head", 27681, wait)
		if err != nil {
			t.Fatalf("ParseArgs: %v", err)
		}
		if a.Mode != ModeStdio || a.ReadOnly == nil || !*a.ReadOnly {
			t.Errorf("flags not applied: %+v", a)
		}
		if a.Port == nil || *a.Port != 29000 {
			t.Errorf("port = %v", a.Port)
		}
	})
	t.Run("bad flag", func(t *testing.T) {
		_, err := ParseArgs([]string{"--nope"}, "head", 27681, wait)
		if !errors.Is(err, ErrBadArg) {
			t.Errorf("unknown flag should give ErrBadArg, got %v", err)
		}
	})
	t.Run("max-wait past engine bounds", func(t *testing.T) {
		_, err := ParseArgs([]string{"--max-wait", "999999"}, "head", 27681, wait)
		if !errors.Is(err, ErrBadArg) {
			t.Errorf("out-of-range wait should give ErrBadArg, got %v", err)
		}
	})
	t.Run("non-flag left alone", func(t *testing.T) {
		a, err := ParseArgs([]string{"C:\\open.txt"}, "head", 27681, wait)
		if err != nil || a.Mode != ModeUI {
			t.Errorf("a path must not be an error: %+v %v", a, err)
		}
	})
	t.Run("Apply layers over options", func(t *testing.T) {
		a, _ := ParseArgs([]string{"--mcp-off"}, "head", 27681, wait)
		o := a.Apply(Options{Enabled: true})
		if o.Enabled {
			t.Error("--mcp-off should turn Enabled off in Apply")
		}
	})
}

func TestSetupJSONAndFillSkillDoc(t *testing.T) {
	setup := SetupJSON("iotgo-serial", "", "")
	// An empty url resolves to the table's row, an empty token to the placeholder.
	if !strings.Contains(setup, "27681") || !strings.Contains(setup, TokenPlaceholder) {
		t.Errorf("SetupJSON defaults not filled: %s", setup)
	}
	if !strings.Contains(setup, `"mcpServers"`) || !strings.Contains(setup, "iotgo-serial") {
		t.Errorf("SetupJSON shape wrong: %s", setup)
	}
	doc := FillSkillDoc("server={{server}} url={{url}} min={{minutes}} setup={{setup}}",
		"iotgo-serial", "http://x", "tok", setup, "2", "words")
	if strings.Contains(doc, "{{") {
		t.Errorf("FillSkillDoc left a placeholder: %s", doc)
	}
	if !strings.Contains(doc, "server=iotgo-serial") || !strings.Contains(doc, "min=2") {
		t.Errorf("FillSkillDoc values wrong: %s", doc)
	}
}

func TestFirstNonEmpty(t *testing.T) {
	if FirstNonEmpty("  ", "fb") != "fb" {
		t.Error("blank input should fall back")
	}
	if FirstNonEmpty(" v ", "fb") != " v " {
		t.Error("non-blank input should pass through untouched")
	}
}
