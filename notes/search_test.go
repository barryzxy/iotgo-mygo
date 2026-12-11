package notes

import "testing"

// TestMatchesIsOneFieldNotThree 钉的是搜索的形状：小写之后先把「标题 + 换行 + 正文」
// 当一个串查一次，而不是标题优先、其次正文、最后标签那三级。三级优先会让一句横跨
// 标题末行与正文首行的话谁都搜不到。
func TestMatchesIsOneFieldNotThree(t *testing.T) {
	if !Matches("nginx 端口", "机房笔记", "nginx 端口写在下面\n其实同一行", nil) {
		t.Fatal("标题与正文当一个串查才对")
	}
	if Matches("上面下面", "上面", "下面", nil) {
		t.Fatal("串没连着跨过换行时不该当成一整句命中")
	}
	if !Matches("Web01", "笔记", "今天看了那台机器", []string{EncodeHostTag(HostRef{ID: "aa", Label: "web01"})}) {
		t.Fatal("host 串要比它的名字")
	}
	if !Matches("10.0.0.8", "笔记", "正文里没写地址", []string{EncodeHostTag(HostRef{ID: "aa", Address: "10.0.0.8"})}) {
		t.Fatal("host 串也要比地址")
	}
	if !Matches("机房", "笔记", "正文干净", []string{EncodeGroupTag("机房/A")}) {
		t.Fatal("主机组串要比路径")
	}
	if Matches("机房", "笔记", "正文干净", []string{"{@HostGroup:别的@}"}) {
		t.Fatal("别的路径不该命中")
	}
}

// TestTermsPipeIsOr 说的是 `|` 那一挡：多个词是并集，谁先命中都算；只打了几个竖线
// 等于没在筛，而不是筛出一片空白。
func TestTermsPipeIsOr(t *testing.T) {
	tags := []string{"运维"}
	if !Matches("网关|运维", "笔记", "正文", tags) {
		t.Fatal("任一词命中就算命中")
	}
	if Matches("网关|防火墙", "笔记", "正文", tags) {
		t.Fatal("两个词都没中时不该算命中")
	}
	if !Matches("运维", "笔记", "正文", tags) {
		t.Fatal("不带竖线时该照常比标签")
	}
	if len(Terms("||")) != 0 || len(Terms("")) != 0 {
		t.Fatal("空词表要当没在筛")
	}
	rows := Flatten(Library{Version: Version, Notes: []Note{{ID: "a", Title: "只有一篇", Order: 0}}},
		TreeOptions{Query: "  "})
	if len(rows) != 1 {
		t.Fatalf("只打空格不该把那一篇筛掉：%v", labels(rows))
	}
}

// TestMatchesCaseAndSpaces 钉大小写与首尾空格：查询与内容都按小写比，两侧的空不算
// 内容的一部分——人打「 web01 」时想要的是同一个结果。
func TestMatchesCaseAndSpaces(t *testing.T) {
	if !Matches("  WEB01  ", "笔记", "一台 web01 在那儿", nil) {
		t.Fatal("大小写与首尾空格不该影响命中")
	}
	if Matches("web01", "笔记", "正文干净", nil) {
		t.Fatal("没写的字不该凭空命中")
	}
}
