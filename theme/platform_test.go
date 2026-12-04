package theme

import "testing"

// 三套平台风格档应在圆角、材质与字体栈上各有取舍，切档才能看出差别。
func TestPlatformStylesDiffer(t *testing.T) {
	mac, win, gnome := PlatformMacOS.Style(), PlatformWindows.Style(), PlatformGnome.Style()
	if mac.Material == gnome.Material {
		t.Error("macOS 与 GNOME 材质应不同（浮起 vs 平面）")
	}
	if mac.Sans == win.Sans || win.Sans == gnome.Sans {
		t.Error("各平台应给出不同的字体栈")
	}
	if gnome.Density != DensitySnug {
		t.Errorf("GNOME 默认应为紧凑档，得到 %v", gnome.Density)
	}
}

// Style().Tune 会把平台字体与材质落到语言副本上。
func TestPlatformTune(t *testing.T) {
	lang := PlatformWindows.Style().Tune(Default())
	if lang.Typography.Sans != "Segoe UI" {
		t.Errorf("应带上平台字体，得到 %q", lang.Typography.Sans)
	}
	if lang.Effects.Material != MaterialElevated {
		t.Error("Windows 应为浮起材质")
	}
}

// PlatformAuto 解析后必须落在某个已知平台上。
func TestDetectPlatformKnown(t *testing.T) {
	switch PlatformAuto.resolved() {
	case PlatformMacOS, PlatformWindows, PlatformGnome:
	default:
		t.Errorf("检测出未知平台 %q", PlatformAuto.resolved())
	}
}
