package notes

import "testing"

// 写完一段直接另起一行敲 #，那一行得当场自成一块：并进上面那段会让字号与块手柄都慢一拍，
// 而大纲已经把它列出来了——切块与列大纲对「什么算标题」必须同一个答案。
func TestBlocksHeadingStartsANewBlock(t *testing.T) {
	body := "一段话\n## 小节\n继续写\n"
	blocks := Blocks(body)
	if len(blocks) != 3 {
		t.Fatalf("got %d blocks %v, want 标题把上下两段都切开", len(blocks), kindsOf(blocks))
	}
	if one := blocks[1]; one.Kind != BlockHeading || one.HeadingLevel != 2 || one.First != 1 || one.Last != 1 {
		t.Errorf("那一块 = %+v, want 只占自己那一行的二级标题", one)
	}
	// 不只要这一例对得上：大纲里每一行都得落在一个 BlockHeading 上，两处不能各说各话。
	for _, one := range Outline(body) {
		if b, ok := BlockAt(blocks, one.Line); !ok || b.Kind != BlockHeading {
			t.Errorf("大纲有 %q（第 %d 行），块却说它是 %+v", one.Text, one.Line, b)
		}
	}
	// 标题连着写正文（人还没敲空行），正文不能跟着一起变大。
	if kinds := kindsOf(Blocks("### 小标\n正文一行\n")); len(kinds) != 2 ||
		kinds[0] != BlockHeading || kinds[1] != BlockParagraph {
		t.Errorf("标题把正文并了进去：%v", kinds)
	}
	// 围栏里那行 # 是脚本注释：既不该打断代码块，也不该进大纲。
	fenced := "```\n# make clean\n```\n"
	if kinds := kindsOf(Blocks(fenced)); len(kinds) != 1 || kinds[0] != BlockCode {
		t.Errorf("围栏里的 # 被当成了标题：%v", kinds)
	}
	if n := len(Outline(fenced)); n != 0 {
		t.Errorf("围栏里的 # 进了大纲：%d 条", n)
	}
}
