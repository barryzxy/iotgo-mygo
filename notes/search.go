package notes

import "strings"

// Terms 把查询串拆成要比的那几个词：motty 用 `|` 当「或者」，因为它那一栏只有一个
// 输入框，而人搜「机房 A 或 B」时想要的是并集不是交集。拆完全空（人只打了几个竖线）
// 当「没在筛」，返回 nil 让调用方走「全部命中」那一路——把空列表当成「什么都不命中」
// 会画出一个谁也想不通的空白列表。
func Terms(query string) []string {
	query = strings.ToLower(strings.TrimSpace(query))
	if !strings.Contains(query, "|") {
		if query == "" {
			return nil
		}
		return []string{query}
	}
	var terms []string
	for _, term := range strings.Split(query, "|") {
		if term = strings.TrimSpace(term); term != "" {
			terms = append(terms, term)
		}
	}
	return terms
}

// Matches 判断一篇在不在查询结果里。形状照 motty 的 noteMatchesSearch，不是「标题
// 优先、其次正文、最后标签」那三级：小写之后先把「标题 + 换行 + 正文」当一个串查一次
// （于是一次命中就能同时看见标题与正文里的字），再逐个标签比。
//
// 标签分三路：host 串比它的 Label/Address/User（人搜的是那台机器，不是那一段编码），
// 主机组串比路径，普通标签比自己。任一词命中即算命中。
//
// tags 传库里那一份还是草稿那一份由调用方决定——必须传草稿的现值，否则人一边打字
// 一边看不见自己刚写的那几行（tree.go 的 Draft 钩子就是为这个）。
func Matches(query, title, body string, tags []string) bool {
	terms := Terms(query)
	if len(terms) == 0 {
		return true
	}
	contains := func(value string) bool {
		value = strings.ToLower(value)
		for _, term := range terms {
			if strings.Contains(value, term) {
				return true
			}
		}
		return false
	}
	if contains(title + "\n" + body) {
		return true
	}
	for _, tag := range tags {
		if h, ok := ParseHostTag(tag); ok {
			if contains(h.Label) || contains(h.Address) || contains(h.User) {
				return true
			}
		} else if path, ok := ParseGroupTag(tag); ok {
			if contains(path) {
				return true
			}
		} else if contains(tag) {
			return true
		}
	}
	return false
}
