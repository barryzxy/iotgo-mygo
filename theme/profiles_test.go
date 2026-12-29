package theme

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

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

// Options 携带非空强调色与圆角，供 Apply 直接使用。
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

// 装了 Family 的档必须真的按明暗取族里那一支：For 里把族与 Accent 的先后写反，
// 选档时标好的深色那一支就会被一颗 hex 顶掉，深色主题里又沉回去。
func TestProfileFamilyResolvesPerMode(t *testing.T) {
	for _, p := range Profiles() {
		if p.Family == "" {
			continue
		}
		fam, ok := FamilyByName(p.Family)
		if !ok {
			t.Fatalf("%s 档引用了不存在的族 %q", p.Name, p.Family)
		}
		for _, dark := range []bool{false, true} {
			var got *ui.Theme
			o := p.Options()
			o.Base = Base(dark)
			// 不把明暗交给 tt.SetDark：NewTesterWith 已经跑过一轮视图，Apply 里的
			// SetTheme 把 themeSet 立了，此后 SetDark 只记下桌面明暗、不再换主题。
			// 直接喂 Base，验的正是「取基色主题那一档」而非全局 IsDark。
			tt := ui.NewTesterWith(func() {
				got = For(o)
				ui.Box()
			}, 40, 40, ui.TesterOptions{Now: time.Unix(0, 0)})
			tt.Frame()
			if got.Dark != dark {
				t.Fatalf("%s 档没跟上明暗：要 dark=%v，得到 %v", p.Name, dark, got.Dark)
			}
			if want := fam.Color(dark); got.Accent != want {
				t.Errorf("%s 档 dark=%v 强调色为 %v，应为族里的 %v", p.Name, dark, got.Accent, want)
			}
		}
	}
}
