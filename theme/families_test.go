package theme

import "testing"

// 强调色族存在的唯一理由：同一色相在深色底上要比浅色底上更亮，否则深色主题里
// 强调色会沉进背景。两列写成同一个数（或方向反了），这一族就白标定了。
func TestAccentFamiliesCalibrateByMode(t *testing.T) {
	fams := Accents()
	if len(fams) == 0 {
		t.Fatal("内置强调色族为空")
	}
	for _, f := range fams {
		if f.Name == "" {
			t.Fatal("族没有名字，选档面板无从显示")
		}
		if relativeLuminance(f.Dark) <= relativeLuminance(f.Light) {
			t.Errorf("%s 的深色那一支不比浅色亮，深色主题里会沉进背景", f.Name)
		}
		if got := f.Color(false); got != f.Light {
			t.Errorf("%s Color(false) 没交回浅色那一支", f.Name)
		}
		if got := f.Color(true); got != f.Dark {
			t.Errorf("%s Color(true) 没交回深色那一支", f.Name)
		}
	}
	// 交副本：宿主在选档面板里排序或改写，不能把内置表一起带走。
	fams[0].Name = "mutated"
	if Accents()[0].Name == "mutated" {
		t.Error("Accents 交回的不是副本")
	}
	if _, ok := FamilyByName("chartreuse"); ok {
		t.Error("未知族名应返回 false")
	}
}
