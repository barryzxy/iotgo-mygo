package tmaitools

import "fmt"

// PageWords 是工具箱页上的每一句话。库没有自己的翻译器：每个字段都带英文默认，
// 宿主把自己已经译好的那几个盖上来（口径同 form.SettingsPageOptions 的散字段，
// 集中成一个结构是因为这一页要说的话比设置页多——计数、空态、副行各有其词）。
type PageWords struct {
	// Title 是左栏顶上的页名，留空就不占一行。
	Title string
	// NavLabel 给左栏整栏当无障碍名。
	NavLabel string
	// ListTitle 是中栏列表的抬头。
	ListTitle string
	// Count 跟着列表条数，须含一个 %d。
	Count string
	// SearchLabel 与 SearchPlaceholder 是搜索框自己的说法。
	SearchLabel, SearchPlaceholder string
	// SearchSub 是搜索态下替掉分节名的那一行副标。
	SearchSub string
	// SectionEmpty 用于分节里一件工具都没有。
	SectionEmpty string
	// SearchEmpty 用于一个命中都没有。
	SearchEmpty string
	// MainEmpty 用于选中的工具没有 Build，面板区空着。
	MainEmpty string
	// ToggleSide 是右栏工具条那颗的无障碍名与 tooltip。
	ToggleSide string
}

// withDefaults 把没填的字段补成英文默认。
func (w PageWords) withDefaults() PageWords {
	def(&w.NavLabel, "Tool categories")
	def(&w.ListTitle, "Tools")
	def(&w.Count, "%d tools")
	def(&w.SearchLabel, "Search tools")
	def(&w.SearchPlaceholder, "Name, id or keyword")
	def(&w.SearchSub, "Matching tools")
	def(&w.SectionEmpty, "This section has no tools yet.")
	def(&w.SearchEmpty, "No tool matches that search.")
	def(&w.MainEmpty, "This tool draws its own panel.")
	def(&w.ToggleSide, "Toggle side panel")
	return w
}

// def 把空字符串字段设成英文默认文案。
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// say 填宿主给的说法模板。%d 与 %s 都由库拼，
// 所以换语言只换词序，不必再改代码里的格式化。
func say(format string, args ...any) string {
	if format == "" {
		return ""
	}
	return fmt.Sprintf(format, args...)
}
