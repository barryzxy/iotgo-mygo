package archtest

import (
	"os"
	"strings"
	"testing"
)

// faceWiring 是「工具条脸等高」契约的几个已知消费点：它们把纵向内衬交给
// theme.ControlPadY（Space 倍数），而非各写各的裸数。faces_test 只能验「结果等高」，
// 验不了「用的是不是同一个源」——有人把某件换回 t.Space(1.5)（值恰好相等）仍会绿，
// 但单一权威就此断掉。这条扫描守着接线本身：这几个文件一旦不再引用 ControlPadY，
// 直接失败并指名道姓。
//
// 它是有名单点守卫，只覆盖已定型的脸；新增 face 件是否走 token 仍靠 review +
// faces_test 的跨密度等高兜底（值不同会被抓，值相同的手抄抓不到）。之所以不做
// 「全包扫描裸 Padding(t.Space(1.5))」：下拉 option 行、number_stepper 等大量非脸
// 件本就用 1.5 做行内衬，一刀切会误伤。
var faceWiring = []string{
	"button/helpers.go", // 文字脸基底
	"input/text_box.go", // 输入框触发脸
	"choice/popup.go",   // 下拉触发脸
}

func TestFaceConsumersUseControlPadToken(t *testing.T) {
	for _, rel := range faceWiring {
		data, err := os.ReadFile(root + "/" + rel)
		if err != nil {
			t.Errorf("read %s: %v", rel, err)
			continue
		}
		if !strings.Contains(string(data), "theme.ControlPadY") {
			t.Errorf("%s 不再引用 theme.ControlPadY：工具条脸的纵向内衬须走 token，勿换回裸 t.Space", rel)
		}
	}
}
