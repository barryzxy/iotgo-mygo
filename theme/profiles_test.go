package theme

import "testing"

// Tune 只改副本：base 的密度与材质不受影响，可安全用于预览反复套用。
func TestProfileTuneIsPure(t *testing.T) {
	p, ok := ProfileByName("compact")
	if !ok {
		t.Fatal("compact 档缺失")
	}
	base := Default()
	got := p.Tune(base)
	if got.Metrics.Density != DensityCompact || got.Effects.Material != p.Material {
		t.Errorf("Tune 未装上档位旋钮：%v/%v", got.Metrics.Density, got.Effects.Material)
	}
	if base.Metrics.Density != DensityDefault {
		t.Error("Tune 改动了传入的 base")
	}
}

// Profiles 返回副本，外部改写不会污染内置列表。
func TestProfilesCopy(t *testing.T) {
	got := Profiles()
	if len(got) == 0 {
		t.Fatal("应有内置主题档")
	}
	got[0].Name = "mutated"
	if Profiles()[0].Name == "mutated" {
		t.Error("内置列表被外部改写了")
	}
	if _, ok := ProfileByName("nope"); ok {
		t.Error("未知档位却匹配成功")
	}
}

// Options 携带非空强调色与圆角，供每帧 Apply 直接使用。
func TestProfileOptions(t *testing.T) {
	p, _ := ProfileByName("rounded")
	o := p.Options()
	if o.Accent == nil || *o.Accent != p.Accent {
		t.Error("Options 应携带该档强调色")
	}
	if o.Radius != p.Radius {
		t.Errorf("圆角应为 %v，得到 %v", p.Radius, o.Radius)
	}
}
