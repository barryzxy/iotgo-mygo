package theme

import (
	"encoding/json"
	"strings"
	"testing"
)

// 无 theme 的导出只含度量/字阶/动效，不含颜色，结果与设备无关。
func TestExportTokensPure(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	tk := ExportTokens(nil)
	if tk.Colors != nil || tk.Shadow != nil {
		t.Error("nil 主题不应带颜色与投影")
	}
	if tk.Height["button-md"] != Default().Metrics.HeightButtonMD {
		t.Errorf("高度应取参考 DIP，得到 %v", tk.Height["button-md"])
	}
	if tk.Radius["md"] != 6 {
		t.Errorf("默认圆角基准应为 6，得到 %v", tk.Radius["md"])
	}
	if _, ok := tk.Type["body"]; !ok {
		t.Error("字阶应含 body")
	}
	if tk.Motion["state"] != 150 {
		t.Errorf("动效应换算成毫秒，state 期望 150 得到 %v", tk.Motion["state"])
	}
}

// 给定明暗主题时附带语义色与 box-shadow，圆角随主题基准走。
func TestExportTokensWithTheme(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	tk := ExportTokens(Base(false))
	if tk.Colors["accent"] == "" || tk.Colors["text"] == "" {
		t.Error("应导出强调色与文字色")
	}
	if !strings.HasPrefix(tk.Colors["text"], "#") {
		t.Errorf("颜色应为十六进制，得到 %q", tk.Colors["text"])
	}
	if !strings.Contains(tk.Shadow["overlay"], "px") {
		t.Error("overlay 投影应拼成 box-shadow")
	}
}

// CSS 变量与 JSON 都按键排序，重复导出必须逐字节相同。
func TestExportDeterministic(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	a, b := ExportTokens(Base(true)), ExportTokens(Base(true))
	if a.CSS("x") != b.CSS("x") {
		t.Error("CSS 输出不稳定")
	}
	ja, _ := a.JSON()
	jb, _ := b.JSON()
	if string(ja) != string(jb) {
		t.Error("JSON 输出不稳定")
	}
	if !strings.Contains(a.CSS("x"), "--x-radius-md:") {
		t.Error("CSS 应带前缀变量名")
	}
}

// 导出的 JSON 必须能被标准库回读成同一棵树。
func TestExportJSONRoundTrip(t *testing.T) {
	defer Use(Default())
	if err := Use(Default()); err != nil {
		t.Fatal(err)
	}
	raw, err := ExportTokens(Base(false)).JSON()
	if err != nil {
		t.Fatal(err)
	}
	var back map[string]any
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatalf("JSON 无法回读: %v", err)
	}
	if _, ok := back["radius"].(map[string]any)["md"]; !ok {
		t.Error("回读后应仍有 radius.md")
	}
}
