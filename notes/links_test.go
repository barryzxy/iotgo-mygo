package notes

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// linkNote 往库里加一篇有标题有正文的笔记。三个 setter 都要走而不是手搓 Note：正文得
// 经 SetBody 才能拿到 Revision，否则测的是「一个库自己不会产出的形状」。
func linkNote(t *testing.T, l Library, id, title, body string, now time.Time) Library {
	t.Helper()
	l, n := NewNote(l, "", now)
	if id != "" && n.ID != id {
		l.Notes[len(l.Notes)-1].ID = id
		n.ID = id
	}
	l = SetTitle(l, n.ID, title, now)
	return SetBody(l, n.ID, body, now)
}

// [[..]] 在三种「原样显示给人看」的地方不算引用：围栏代码块、行内码、链接目标。一篇
// 讲双链语法的笔记整篇都是这些，认了就会凭空多出一堆断链。
func TestParseWikiRefsSkipsCode(t *testing.T) {
	body := "正文里有 [[目标]] 一条。\n" +
		"```\n[[围栏里的]]\n```\n" +
		"波浪围栏里也不该算：\n~~~\n[[波浪里的]]\n~~~\n" +
		"行内码 `[[行内]]` 不算，`[[还没闭合的行内\n" +
		"链接目标 [[不算]](/看看 [[这个]]/x) 也不算。\n" +
		"半截的 [[ 不算引用。\n"
	refs := ParseWikiRefs(body)
	if len(refs) != 1 {
		t.Fatalf("parsed %d refs (%q), want only the one in the prose", len(refs), refTitles(refs))
	}
	if refs[0].Title != "目标" || refs[0].Line != 0 {
		t.Errorf("ref = %+v, want 目标 on line 0", refs[0])
	}
}

// 波浪号围栏必须能关掉：曾经「开围栏」那一挡排在「关围栏」前面，于是 ~~~ 之后整篇都
// 被当成代码块，双链静默失效。
func TestParseWikiRefsTildeFenceCloses(t *testing.T) {
	refs := ParseWikiRefs("~~~\n[[不在]]\n~~~\n[[在后]]\n")
	if len(refs) != 1 || refs[0].Title != "在后" {
		t.Fatalf("got %q, want only 在后 (the tilde fence did not close)", refTitles(refs))
	}
}

// | 右边是显示文字，左边才是拿去解析的标题；两端的首尾空白是手打的，不算内容。
func TestParseWikiRefLabel(t *testing.T) {
	refs := ParseWikiRefs("[[ 网关配置 | 那台网关 ]]")
	if len(refs) != 1 {
		t.Fatalf("got %d refs, want 1", len(refs))
	}
	if refs[0].Title != "网关配置" || refs[0].Label != "那台网关" {
		t.Errorf("ref = %+v, want title 网关配置 and label 那台网关", refs[0])
	}
	// 区间含两边的括号：UI 拿它直接喂 Selection 与 Replacement。
	if got := refs[0].Start; got != 0 {
		t.Errorf("Start = %d, want 0", got)
	}
	if end := refs[0].End; end != len("[[ 网关配置 | 那台网关 ]]") {
		t.Errorf("End = %d, want %d", end, len("[[ 网关配置 | 那台网关 ]]"))
	}
}

// 取的是第一个 ]]，所以后面多余的 ]] 不会被吞进标题；标题本身带方括号得认得下
// （笔记真叫「[待办] 网关」），而跨行与再嵌一层 [[ 不算。
func TestParseWikiRefBounds(t *testing.T) {
	refs := ParseWikiRefs("[[a]] b]]\n")
	if len(refs) != 1 || refs[0].Title != "a" {
		t.Fatalf("got %q, want only a", refTitles(refs))
	}
	if got := ParseWikiRefs("[[[待办] 网关]]"); len(got) != 1 || got[0].Title != "[待办] 网关" {
		t.Errorf("a bracketed title read %q", refTitles(got))
	}
	if got := ParseWikiRefs("[[一\n二]]"); len(got) != 0 {
		t.Errorf("a ref crossing lines read %q", refTitles(got))
	}
	if got := ParseWikiRefs("[[a[[b]]"); len(got) != 0 {
		t.Errorf("a nested [[ read %q", refTitles(got))
	}
}

// 同名多篇是共享库的正常状态（两个 app 各建过一篇「调试记录」）。Resolve 在这种时候
// 必须拒绝而不是挑一篇：悄悄跳到一个可能错的目标，比承认「不确定」难发现得多。
func TestResolveRefusesAmbiguousTitle(t *testing.T) {
	now := time.Now()
	l := Library{Version: Version}
	l = linkNote(t, l, "", "调试记录", "一", now.Add(-time.Hour))
	l = linkNote(t, l, "", "调试记录", "二", now)
	idx := BuildLinks(l)
	if _, ok := idx.Resolve("调试记录"); ok {
		t.Error("Resolve accepted an ambiguous title")
	}
	if got := idx.Candidates("调试记录"); len(got) != 2 {
		t.Errorf("Candidates returned %d ids, want both notes", len(got))
	}
	// 排在前面的该是最近写过的那一篇——反序了就是 stampOf/排序那两处口径坏了。
	first, ok := l.NoteByID(idx["调试记录"][0])
	if !ok || first.Body != "二" {
		t.Errorf("the first candidate is %+v, want the one updated last", first)
	}
	// 比标题的规范形而不是原文：手打多带一个空格也该认得出来。
	if got := idx.Candidates("  调试记录 "); len(got) != 2 {
		t.Errorf("a title with stray spaces found %d notes, want both", len(got))
	}
}

// 唯一命中才给跳转，并且能解析到正确那一篇。
func TestResolveUniqueTitle(t *testing.T) {
	now := time.Now()
	l := linkNote(t, Library{Version: Version}, "", "网关配置", "正文", now)
	l = linkNote(t, l, "", "别的", "正文", now)
	id, ok := BuildLinks(l).Resolve("网关配置")
	if !ok {
		t.Fatal("Resolve refused a unique title")
	}
	n, _ := l.NoteByID(id)
	if n.Title != "网关配置" {
		t.Errorf("resolved to %+v, want 网关配置", n)
	}
}

// 渲染出来的那份文本里不该再留有 [[：喂第二遍必须一个字都不变。这条盯着「渲染产物被
// 当成真本再次渲染」那类自我污染。
func TestRenderLinksIsIdempotent(t *testing.T) {
	now := time.Now()
	l := linkNote(t, Library{Version: Version}, "", "网关配置", "正文", now)
	idx := BuildLinks(l)
	id, ok := idx.Resolve("网关配置")
	if !ok {
		t.Fatal("the index does not know its own note")
	}
	body := "先看 [[网关配置]]，再看 [[不存在的那篇|它]]，`[[不该动]]`。\n"
	once := RenderLinks(body, idx)
	if twice := RenderLinks(once, idx); twice != once {
		t.Errorf("rendering twice changed the text:\n first: %q\nsecond: %q", once, twice)
	}
	if !strings.Contains(once, NoteLinkScheme+id) {
		t.Errorf("the resolved link is not in %q", once)
	}
	if !strings.Contains(once, MissingLinkScheme+EncodeMissingTitle("不存在的那篇")) {
		t.Errorf("the missing link did not carry its title: %q", once)
	}
	// 原样才是真本：渲染只服务于这一次显示。
	if strings.Contains(body, "](") {
		t.Error("the source body should not contain rendered links")
	}
	// 链接文字里的方括号要转义，否则渲染出来那一行自己把自己截断。
	bracketed := RenderLinks("[["+"[待办] 网关"+"]]", BuildLinks(linkNote(t, Library{Version: Version}, "", "[待办] 网关", "x", now)))
	if !strings.Contains(bracketed, `\[待办\] 网关`) {
		t.Errorf("the brackets in the label were not escaped: %q", bracketed)
	}
}

// 断链要能列出来（人会直接在文件管理器里改 .md、删掉被链的那一篇），但歧义不算断链：
// 那条有 Candidates 可问，说成「找不到」是骗人。
func TestBrokenLinks(t *testing.T) {
	now := time.Now()
	l := linkNote(t, Library{Version: Version}, "", "写这篇的人", "指向 [[没有的]] 一次。", now)
	l = linkNote(t, l, "", "另一篇", "同样指向 [[没有的]]。", now)
	broken := BrokenLinks(l, BuildLinks(l))
	if len(broken) != 2 {
		t.Fatalf("got %d broken links, want one per referring note (%+v)", len(broken), broken)
	}
	for _, b := range broken {
		if b.Title != "没有的" || b.Line != 0 {
			t.Errorf("broken link = %+v, want 没有的 on line 0", b)
		}
	}
	if got := BrokenLinks(l, BuildLinks(SetTitle(l, l.Notes[0].ID, "没有的", now))); len(got) != 0 {
		// 标题补齐之后两条都不该再报：这条盯着「索引与断链共用同一份 key 规则」。
		t.Errorf("after the target appeared, still %d broken links", len(got))
	}
}

// 反向链接按文字找：同名两篇都该列出引用者。「谁写了这句话」与「这句话点去哪」是两件事。
func TestBacklinksMatchTitle(t *testing.T) {
	now := time.Now()
	l := linkNote(t, Library{Version: Version}, "", "调试记录·甲", "旧的那一篇", now.Add(-time.Hour))
	l = linkNote(t, l, "", "调试记录·乙", "新的那一篇", now)
	l = linkNote(t, l, "", "别篇", "引用了 [[不存在的名字]]。", now)
	// 「别篇」那句引用解析不到任何一篇，所以两篇都不该出现在它的反向链接里。
	if got := Backlinks(l, l.Notes[0].ID); len(got) != 0 {
		t.Errorf("an unrelated note got %d backlinks", len(got))
	}
	l = SetBody(l, l.Notes[2].ID, "引用了 [[调试记录·甲]]。", now)
	got := Backlinks(l, l.Notes[0].ID)
	if len(got) != 1 || got[0].FromTitle != "别篇" {
		t.Fatalf("backlinks = %+v, want the one note that wrote the name", got)
	}
	if !strings.Contains(got[0].Snippet, "[[调试记录·甲]]") {
		t.Errorf("the snippet lost the sentence: %q", got[0].Snippet)
	}
}

// 改名要重写引用，但要守住三条：只改指旧标题的那些、保住那人自己挑的显示文字、同名
// 歧义时一个字都不改。
func TestRewriteLinksForRename(t *testing.T) {
	now := time.Now()
	l := linkNote(t, Library{Version: Version}, "", "旧标题", "被链的那一篇", now)
	old := l.Notes[0].ID
	l = linkNote(t, l, "", "第一篇", "写着 [[旧标题]] 与 [[旧标题|它自己挑的话]]。", now)
	l = linkNote(t, l, "", "第二篇", "写着 [[别的]]，不该动。", now)

	next, changed := RewriteLinksForRename(l, old, "旧标题", "新标题", now)
	// 数的是「改了几篇」而不是「改了几处」：第一篇里有两处引用，也只算一篇。
	if changed != 1 {
		t.Fatalf("rewrote %d notes, want the one that referred to it (%q)", changed, next.Notes[1].Body)
	}
	if !strings.Contains(next.Notes[1].Body, "[[新标题]]") {
		t.Errorf("the plain ref was not rewritten: %q", next.Notes[1].Body)
	}
	if !strings.Contains(next.Notes[1].Body, "[[新标题|它自己挑的话]]") {
		t.Errorf("the label was lost: %q", next.Notes[1].Body)
	}
	if next.Notes[2].Body != "写着 [[别的]]，不该动。" {
		t.Errorf("an unrelated note changed: %q", next.Notes[2].Body)
	}
	if next.Notes[0].Body != "被链的那一篇" {
		t.Errorf("the renamed note's own body was rewritten: %q", next.Notes[0].Body)
	}
	// 另一篇顶着同一个旧标题：改哪一篇都是猜，宁可不改。
	l2 := linkNote(t, l, "", "旧标题", "撞名的另一篇", now)
	if next2, changed := RewriteLinksForRename(l2, old, "旧标题", "新标题", now); changed != 0 || next2.Notes[1].Body != l2.Notes[1].Body {
		t.Errorf("rewrote %d notes across an ambiguous title, want 0", changed)
	}
	// 改完的正文里再解析一遍，引用应该已经指向新标题。
	refs := ParseWikiRefs(next.Notes[1].Body)
	if len(refs) != 2 || refs[0].Title != "新标题" || refs[1].Title != "新标题" {
		t.Errorf("after the rewrite the refs read %q", refTitles(refs))
	}
}

// 空标题、新旧同名都该原样返回：一次「改名」把全库引用改成 [[ ]] 是数据损失。
func TestRewriteLinksRefusesEmpty(t *testing.T) {
	now := time.Now()
	l := linkNote(t, Library{Version: Version}, "", "某篇", "写着 [[目标]]。", now)
	for _, tc := range []struct{ old, new string }{{"", "新"}, {"目标", "目标"}, {"目标", " 目标 "}} {
		if next, changed := RewriteLinksForRename(l, "无此ID", tc.old, tc.new, now); changed != 0 || next.Notes[0].Body != "写着 [[目标]]。" {
			t.Errorf("old=%q new=%q rewrote %d notes", tc.old, tc.new, changed)
		}
	}
}

// 插入位置出界要夹住而不是 panic：at 来自 UI 的光标偏移，而光标可能在一篇刚被别的
// 窗口截短的正文里。
func TestInsertWikiRefClamps(t *testing.T) {
	if got := InsertWikiRef("abc", 99, "某篇"); got != "abc[[某篇]]" {
		t.Errorf("past the end gave %q", got)
	}
	if got := InsertWikiRef("abc", -1, "某篇"); got != "[[某篇]]abc" {
		t.Errorf("before the start gave %q", got)
	}
}

// 断链标题走 base64 而不是原样进 URL：标题里有空格会截断链接、有括号会打断配平，而
// 这一串不给人看，编码成短而确定的串最省事。
func TestMissingTitleRoundTrip(t *testing.T) {
	for _, title := range []string{"有 空格", "有(括号)", "有  中文 与 [ ]", ""} {
		back, ok := DecodeMissingTitle(EncodeMissingTitle(title))
		if !ok || back != title {
			t.Errorf("%q encoded to %q and read back %q (ok=%v)", title, EncodeMissingTitle(title), back, ok)
		}
	}
	if _, ok := DecodeMissingTitle("%%% 不是 base64"); ok {
		t.Error("junk decoded as a title")
	}
}

// snippetLine 越界与长行：越界要给空而不是 panic，长行按 rune 截（截断半个汉字会画出
// 一个替换字符，看起来像数据坏了）。
func TestSnippetLine(t *testing.T) {
	body := "第一行\n第二行有 [[引用]]\n"
	if got := snippetLine(body, 1); got != "第二行有 [[引用]]" {
		t.Errorf("line 1 = %q", got)
	}
	if got := snippetLine(body, 9); got != "" {
		t.Errorf("an out-of-range line = %q, want empty", got)
	}
	long := strings.Repeat("汉", 120) + " [[引用]]"
	got := snippetLine(long, 0)
	if n := utf8.RuneCountInString(got); n != 81 {
		t.Errorf("truncated to %d runes, want 80 plus the ellipsis", n)
	}
	if !utf8.ValidString(got) {
		t.Error("the truncation split a rune")
	}
}

func refTitles(refs []WikiRef) []string {
	var out []string
	for _, r := range refs {
		out = append(out, r.Title)
	}
	return out
}
