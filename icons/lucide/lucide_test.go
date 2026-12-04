package lucide

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// 图标必须能解析成非 nil 的 *ui.SVG，否则 ui.Icon 会画空。load 内部用
// MustParseSVG，坏数据会 panic，因此"调用不 panic 且返回非 nil"即为通过；
// 这里覆盖组件实际用到的图标，作为 vendored 数据的最低校验。
func TestIconsParse(t *testing.T) {
	for name, fn := range map[string]func() *ui.SVG{
		"Copy": Copy, "Check": Check, "X": X, "Trash": Trash, "Eraser": Eraser,
		"Plus": Plus, "Eye": Eye, "EyeOff": EyeOff, "Search": Search,
		"Upload": Upload, "Import": Import, "Download": Download,
		"Calendar": Calendar, "CalendarRange": CalendarRange, "Clock": Clock,
		"Activity": Activity, "ArrowUp": ArrowUp, "ArrowDown": ArrowDown,
		"ChevronLeft": ChevronLeft, "ChevronRight": ChevronRight,
		"ChevronDown": ChevronDown, "ChevronUp": ChevronUp,
		"FileText": FileText, "Move": Move, "CircleAlert": CircleAlert,
		"TriangleAlert": TriangleAlert, "CircleCheck": CircleCheck, "Info": Info,
		"TrendingUp": TrendingUp, "Network": Network, "GripVertical": GripVertical,
	} {
		if svg := fn(); svg == nil {
			t.Fatalf("%s 解析为空", name)
		}
	}
}

// 同名图标必须复用同一个 *ui.SVG，避免每帧重复解析浪费。
func TestLoadCaches(t *testing.T) {
	if a, b := Copy(), Copy(); a != b {
		t.Fatal("同名图标未缓存复用")
	}
}
