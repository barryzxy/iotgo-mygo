package tmaitools

import (
	"testing"
)

// TestListInSection 钉不搜索时只列当前分节的工具，且这些行不标分节名：
// 人看的就是这一节，行上再写一遍节名等于把同一句话写两次。
func TestListInSection(t *testing.T) {
	groups := fixture()
	hits := List(groups, "a1", "")
	if len(hits) != 2 || hits[0].Tool.ID != "text" || hits[1].Tool.ID != "other" {
		t.Fatalf("hits %+v", hits)
	}
	for _, h := range hits {
		if h.Cross {
			t.Errorf("row %q in its own section marked cross", h.Tool.ID)
		}
		if h.Section.ID != "a1" {
			t.Errorf("row %q carries section %q", h.Tool.ID, h.Section.ID)
		}
	}
	// 空档列零行（页面据此画「这一节还空着」），存档里剩个陌生的节 id 同样回空，
	// 而不是把整个目录倒进中栏。
	if got := List(groups, "a3", ""); len(got) != 0 {
		t.Errorf("empty section listed %d rows", len(got))
	}
	if got := List(groups, "gone", ""); got != nil {
		t.Errorf("unknown section listed %v", got)
	}
}

// TestListSearchesWholeCatalog 钉搜索跨全目录取命中、不再叠加按节过滤：
// 搜索本来就是「哪一档都行」，若只在本节里找，搜不到的人只会以为工具被删了。
func TestListSearchesWholeCatalog(t *testing.T) {
	groups := fixture()
	hits := List(groups, "a1", "scroll")
	if len(hits) != 1 || hits[0].Tool.ID != "fill" || !hits[0].Cross || hits[0].Section.ID != "a2" {
		t.Fatalf("hits %+v", hits)
	}
	// id 也是搜索字段（操作员搜 base64 时敲的就是标识符），大小写与首尾空白不算区别。
	if got := List(groups, "a1", " TEXT "); len(got) != 1 || got[0].Tool.ID != "text" {
		t.Errorf("searching an id gave %v", got)
	}
	// 纯空白的输入等于没搜：这一条钉的是 NormalizeQuery 那一步，
	// 漏了它，光标停在空框里就会把跨节命中塞进列表、还把副行换成「匹配到的工具」。
	if got := List(groups, "a1", "   "); len(got) != 2 {
		t.Errorf("blank query searched the whole catalog: %v", got)
	}
	if got := List(groups, "a1", "nothing-here"); len(got) != 0 {
		t.Errorf("a word no tool has returned %v", got)
	}
	// 顺序跟目录走，不跟输入走：搜 "pane" 时四件都中，列出来的次序得是稳定的。
	if got := List(groups, "a1", "pane"); len(got) != 4 ||
		got[0].Tool.ID != "text" || got[1].Tool.ID != "other" ||
		got[2].Tool.ID != "fill" || got[3].Tool.ID != "loose" {
		t.Errorf("search order %v", got)
	}
}

// TestMatchesNeedsNormalized 钉 Matches 与 NormalizeQuery 配合的读法：宿主拿它自拼
// 筛选（rail 上的最近使用、按目录过滤）时，比对前得过一遍 NormalizeQuery，
// 否则大小写与空格各搜一套。List 已在内部替调用人做了。
func TestMatchesNeedsNormalized(t *testing.T) {
	groups := fixture()
	tl, _, ok := toolByID(groups, "fill")
	if !ok {
		t.Fatal("fixture lost the filling pane")
	}
	if !Matches(NormalizeQuery("  SCROLL "), tl) {
		t.Error("a keyword typed with caps or spaces did not match")
	}
	// 空 needle 恒真：它是「没在搜」的哨兵，不是「搜空字符串」。
	if !Matches("", tl) {
		t.Error("an empty needle should match everything")
	}
}
