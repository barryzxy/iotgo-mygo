package notes

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

// TestHasHostLinked 钉的是「这台机器」那一挡该不该露面的判据：普通标签不算挂接，
// 写歪了的那一段也不算（认错了就会拿一句随手打的文字当一台机器去筛）。
func TestHasHostLinked(t *testing.T) {
	host := EncodeHostTag(HostRef{ID: "ab12", Address: "10.0.0.8", User: "root"})
	if HasHostLinked(Library{}) {
		t.Fatal("空库里一篇都没有，不该说有")
	}
	if HasHostLinked(Library{Notes: []Note{{ID: "a", Title: "a", Tags: []string{"运维", ""}}}}) {
		t.Fatal("只有普通标签的一篇不算挂了机器")
	}
	if HasHostLinked(Library{Notes: []Note{{ID: "a", Title: "a", Tags: []string{"{@Host:只有两段@}"}}}}) {
		t.Fatal("读不回来的坏标签不是挂接")
	}
	if !HasHostLinked(Library{Notes: []Note{{ID: "a", Title: "a"}, {ID: "b", Title: "b", Tags: []string{"运维", host}}}}) {
		t.Fatal("挂上了一篇就该说有了")
	}
}

// TestHostKeep 钉的是「只看这台机器」那一挡的判词。三条各自对应一种会静出错的比法：
// 一、认身份而不是认那串编码——配置档改了名、换了地址，那一台还是那一台，拿地址比会把
// 人自己的旧笔记筛掉；二、身份缺席时地址与用户要一起比——同一地址不同用户是两台，
// 只比地址会把别人的那几篇端过来；三、认不出机器时给 nil 而不是一个永假的判词——调用方
// 把 nil 读成「这一挡不筛」，接一个永假的，没挂机的笔记会在选「全部」时也一起消失。
func TestHostKeep(t *testing.T) {
	if HostKeep(HostRef{}) != nil {
		t.Fatal("认不出机器就该不筛，而不是给一个一篇都不留的判词")
	}
	byID := HostKeep(HostRef{ID: "ab12", Address: "10.0.0.8", User: "root"})
	// 同一身份，地址与用户都已经换了（配置档改过）。
	moved := Note{ID: "a", Tags: []string{"运维", EncodeHostTag(HostRef{ID: "ab12", Address: "10.0.0.99", User: "admin"})}}
	other := Note{ID: "b", Tags: []string{EncodeHostTag(HostRef{ID: "cd34", Address: "10.0.0.8", User: "root"})}}
	plain := Note{ID: "c", Tags: []string{"运维", "{@App:iotgo-test@}"}}
	two := Note{ID: "d", Tags: []string{EncodeHostTag(HostRef{ID: "cd34", Address: "10.0.0.9", User: "root"}), EncodeHostTag(HostRef{ID: "ab12"})}}
	if !byID(moved) {
		t.Error("改了地址还是同一台，那几篇不该被筛掉")
	}
	if byID(other) {
		t.Error("同一地址不同身份是另一台，别机的笔记漏进来了")
	}
	if byID(plain) {
		t.Error("没挂机器的一篇不该出现在「这台机器」那一挡里")
	}
	if !byID(two) {
		t.Error("挂了两台的一篇，任一条对得上就算")
	}

	// 只认得地址的那一台：台账里没登记过它（宿主手上只有地址与用户），而笔记当初是挂着
	// 配置档身份写下的。这一挡要还能把那些篇端回来，否则换了一次入口就像笔记丢了。
	byAddr := HostKeep(HostRef{Address: "10.0.0.8", User: "root"})
	if !byAddr(Note{ID: "e", Tags: []string{EncodeHostTag(HostRef{ID: "ab12", Address: "10.0.0.8", User: "root"})}}) {
		t.Error("地址与用户对得上就该留着")
	}
	if byAddr(Note{ID: "f", Tags: []string{EncodeHostTag(HostRef{ID: "ab12", Address: "10.0.0.8", User: "admin"})}}) {
		t.Error("同一地址不同用户是两台，只比地址会把别人的端过来")
	}
}

// TestHostTagRoundTrip 钉那一段编码：地址、用户名与配置档名里什么都可能出现（中文、
// 百分号、@、斜杠、冒号），编出去还得读得回同一个四格。读不回就意味着人挂好的机器
// 在某一天会变成一台陌生的机器。
func TestHostTagRoundTrip(t *testing.T) {
	cases := []HostRef{
		{ID: "ab12", Address: "10.0.0.8", User: "root", Label: "web01"},
		{ID: "ab12", Address: "例.中国", User: "zhang@corp", Label: "机房/A:3"},
		{ID: "ab12", Address: "10.0.0.8", User: "100%sure", Label: ""},
		{ID: "ab12", Address: "", User: "", Label: ""},
	}
	for _, want := range cases {
		tag := EncodeHostTag(want)
		if !strings.HasPrefix(tag, "{@Host:") || !strings.HasSuffix(tag, "@}") {
			t.Fatalf("形状不对：%q", tag)
		}
		got, ok := ParseHostTag(tag)
		if !ok {
			t.Fatalf("读不回自己写出去的那一条：%q", tag)
		}
		if got != want {
			t.Fatalf("往返变了：\n got %#v\nwant %#v", got, want)
		}
	}
}

// TestHostTagRejectsGarbage 说的是「认不出就当不是挂接」这一半：段数不对、顺序不对、
// 转义半截、或者字段里出现没转义的分隔符，一律不是一块我们写的标签。认错了就会拿
// 一段人随手打的文字当一台机器去连。
func TestHostTagRejectsGarbage(t *testing.T) {
	bad := []string{
		"",
		"普通标签",
		"{@Host:only@}",
		"{@Host:a@Address:h@User:u@}",          // 少了 Label
		"{@Host:a@User:u@Address:h@Label:l@}",  // 顺序换了
		"{@Host:a@Address:h@User:u@Label:%4@}", // 转义只有半截
		"{@Host:a@Address:10.0.0.8@User:ro@Label:raw@host@}", // 字段里没转义的 @
		"{@Host:@Address:h@User:u@Label:l@}",                 // ID 为空不是一台机器
	}
	for _, tag := range bad {
		if h, ok := ParseHostTag(tag); ok {
			t.Fatalf("不该认出来：%q -> %#v", tag, h)
		}
	}
}

// TestGroupTagRoundTrip 与 host 那一档同一个道理，只是只有一个字段。
func TestGroupTagRoundTrip(t *testing.T) {
	for _, path := range []string{"机房", "机房/A 排", "机房/3:柜", "a%b"} {
		tag := EncodeGroupTag(path)
		got, ok := ParseGroupTag(tag)
		if !ok || got != path {
			t.Fatalf("往返变了：%q -> %q %v", tag, got, ok)
		}
	}
	for _, tag := range []string{"{@HostGroup:@}", "{@HostGroup:a@b@}", "机房"} {
		if _, ok := ParseGroupTag(tag); ok {
			t.Fatalf("不该认出来：%q", tag)
		}
	}
}

// TestPlainTagRules 是普通标签那三条：空、含逗号、以保留前缀 `{@` 开头都不许。逗号
// 是那一栏的分隔符，`{@` 是结构串的开头——让人手打出那三个字符，就等于允许他造出一
// 台假机器挂在笔记上。
func TestPlainTagRules(t *testing.T) {
	for _, tag := range []string{"机房", "A/B", "带 空 格", "中文"} {
		if err := ValidPlainTag(tag); err != nil {
			t.Fatalf("%q 该合法：%v", tag, err)
		}
	}
	bad := []string{"", "带,逗号", "{@Host:a@Address:b@User:c@Label:d@}", "{@"}
	for _, tag := range bad {
		if err := ValidPlainTag(tag); !errors.Is(err, ErrBadTag) {
			t.Fatalf("%q 该被拒：%v", tag, err)
		}
	}
}

// TestNormalizeTags 钉规范形：空的丢掉、TrimSpace、普通标签按字面去重、结构串按身份
// 去重且按当前值重编。库里只该有这一种形状，否则两个窗口各算各的，会写出两份顺序
// 不同的同一组标签。
func TestNormalizeTags(t *testing.T) {
	host := EncodeHostTag(HostRef{ID: "aa", Address: "10.0.0.1", User: "root", Label: "web"})
	group := EncodeGroupTag("机房/A")
	in := []string{" 运维 ", "", "运维", host, "{@Host:aa@Address:别的@User:x@Label:y@}", group, "手工"}
	out := NormalizeTags(in)
	want := []string{"运维", host, group, "手工"}
	if !slices.Equal(out, want) {
		t.Fatalf("规范形不对：\n got %v\nwant %v", out, want)
	}
	// 相对顺序要保住：人刚点的那一条不该跳到列表中间去。
	if got := NormalizeTags([]string{"b", "a"}); !slices.Equal(got, []string{"b", "a"}) {
		t.Fatalf("不该排序：%v", got)
	}
}

// TestReconcileTagsRefreshesAndDrops 是主机改名与机器被删之后那一步：认得出的把三个
// 缓存字段换成新值，认不出的整条丢掉并计个数，普通标签永远保留——那是人自己写的，
// 没人有资格替机器名单裁决。
func TestReconcileTagsRefreshesAndDrops(t *testing.T) {
	old := EncodeHostTag(HostRef{ID: "aa", Address: "10.0.0.1", User: "root", Label: "旧名字"})
	gone := EncodeHostTag(HostRef{ID: "zz", Address: "10.0.0.9", User: "root", Label: "已经不在了"})
	group := EncodeGroupTag("机房/A")
	stale := EncodeGroupTag("拆掉的分组")
	tags := []string{old, gone, group, stale, "运维"}
	out, dropped := ReconcileTags(tags,
		[]HostRef{{ID: "aa", Address: "10.0.0.2", User: "ops", Label: "新名字"}},
		[]string{"机房", "机房/A"},
	)
	if dropped != 2 {
		t.Fatalf("认不出的该是两个：%d", dropped)
	}
	want := []string{EncodeHostTag(HostRef{ID: "aa", Address: "10.0.0.2", User: "ops", Label: "新名字"}), group, "运维"}
	if !slices.Equal(out, want) {
		t.Fatalf("追平结果不对：\n got %v\nwant %v", out, want)
	}
	// 分组可以只存在于配置档的路径里，表里那一行没有它——两路都由调用方并进 groups，
	// 这里要认得出那份名单的效力。
	out2, _ := ReconcileTags([]string{EncodeGroupTag("只在配置档里")}, nil, []string{"只在配置档里"})
	if len(out2) != 1 {
		t.Fatalf("配置档路径里的分组该被认下：%v", out2)
	}
	// 同一个 ID 出现两次（旧数据）：只留一份。
	dup, dropped2 := ReconcileTags([]string{old, old}, []HostRef{{ID: "aa"}}, nil)
	if len(dup) != 1 || dropped2 != 0 {
		t.Fatalf("重复的 host 串该并成一条：%v %d", dup, dropped2)
	}
}

// TestGroupWithin 说的是斜杠路径的边界：拿裸前缀比会把「机房/AB」算进「机房/A」，
// 于是筛一台机器筛出隔壁柜的笔记。
func TestGroupWithin(t *testing.T) {
	yes := [][2]string{{"机房/A", "机房"}, {"机房/A", "机房/A"}, {"机房/A/3 柜", "机房/A"}}
	for _, pair := range yes {
		if !GroupWithin(pair[0], pair[1]) {
			t.Fatalf("%q 该落在 %q 之下", pair[0], pair[1])
		}
	}
	no := [][2]string{{"机房/AB", "机房/A"}, {"机房", "机房/A"}, {"", "机房"}, {"机房", ""}}
	for _, pair := range no {
		if GroupWithin(pair[0], pair[1]) {
			t.Fatalf("%q 不该落在 %q 之下", pair[0], pair[1])
		}
	}
	if got := GroupChain("机房/A/3 柜"); !slices.Equal(got, []string{"机房", "机房/A", "机房/A/3 柜"}) {
		t.Fatalf("整条链要摊平：%v", got)
	}
	if GroupChain("") != nil {
		t.Fatal("没有分组就没有链")
	}
}

// TestHostsInGroup 是「只看这台机器所在分组」那一挡的取数：按路径而不是按 ID，
// 配置档换了名字也还在同一组里。
func TestHostsInGroup(t *testing.T) {
	groups := map[string]string{
		"aa": "机房/A/3 柜",
		"bb": "机房/B",
		"cc": "别的楼",
	}
	hosts := []HostRef{{ID: "aa"}, {ID: "bb"}, {ID: "cc"}}
	pick := HostsInGroup(hosts, func(h HostRef) string { return groups[h.ID] }, "机房")
	want := []HostRef{{ID: "aa"}, {ID: "bb"}}
	if !slices.Equal(pick, want) {
		t.Fatalf("该在机房之下的只有两台：%v", pick)
	}
	if len(HostsInGroup(hosts, func(h HostRef) string { return groups[h.ID] }, "")) != 3 {
		t.Fatal("空前缀是全都要，而不是什么都不要")
	}
}

// TestHostDisplayName 钉那一句显示口径的顺序：名字、地址、ID。三个都没有就显示一个
// 裸 ID，比显示空白让人更容易明白挂接已经断了。
func TestHostDisplayName(t *testing.T) {
	if got := (HostRef{Label: "web01", Address: "10.0.0.1"}).DisplayName(); got != "web01" {
		t.Fatalf("有名字该用名字：%q", got)
	}
	if got := (HostRef{Address: "10.0.0.1"}).DisplayName(); got != "10.0.0.1" {
		t.Fatalf("没名字退地址：%q", got)
	}
	if got := (HostRef{ID: "aabb"}).DisplayName(); got != "aabb" {
		t.Fatalf("连地址都没有就退 ID：%q", got)
	}
}
