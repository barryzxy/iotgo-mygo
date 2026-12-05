package archtest

import (
	"path/filepath"
	"strings"
	"testing"
)

// 图标尺寸的两档常量（theme.IconSizePx=16 密集档、theme.IconSizeSmallPx=14 小档）
// 是收拢出来的单一权威；若没有守卫，明天就有人图省事再写裸 .Size(16, 16)，token
// 化白做。这条扫描锁定「图标行不得再出现裸的 16/14 见方尺寸」。
//
// 判定刻意保守：只拦同一行既有 Icon（ui.Icon / icon.Must / components.Icon 等）
// 又写死 .Size(16, 16)/.Size(14, 14) 的调用——与当初 sweep 的口径一致。非图标方框
// 恰好同尺寸（如 variables.go 的颜色色块 Box）不在此列，允许保留原数。跨行链式
// 写法（Icon 与 Size 分行）本守卫漏检，属已知边界，靠 review 兜。
func TestIconSizesUseTokens(t *testing.T) {
	walk(t, func(rel string, src []byte) {
		if filepath.Ext(rel) != ".go" || strings.HasSuffix(rel, "_test.go") {
			return
		}
		for i, ln := range strings.Split(string(src), "\n") {
			if !strings.Contains(ln, "Icon") {
				continue
			}
			if strings.Contains(ln, ".Size(16, 16)") || strings.Contains(ln, ".Size(14, 14)") {
				t.Errorf("%s:%d: 图标尺寸应取 theme.IconSizePx/IconSizeSmallPx，勿写裸数：%.60s", rel, i+1, strings.TrimSpace(ln))
			}
		}
	})
}
