package tmaitools

import "strings"

// Hit 是列表里的一行：一件工具，加上它所属的分节。
type Hit struct {
	Tool    Tool
	Section Section
	// Cross 为真说明这一条是搜索跨全目录捞来的，行上要把分节名标出来；
	// 不搜索时看的就是这一节本身，再标一遍等于把同一句话写两次。
	Cross bool
}

// NormalizeQuery 把输入框里的词收成可比对的形态：去首尾空白，转小写。
// 导出是为了宿主在自己的 rail 上能用同一套判据，而不是再抄一遍 strings.ToLower。
func NormalizeQuery(q string) string { return strings.ToLower(strings.TrimSpace(q)) }

// Matches 报告工具是否命中 needle，needle 须已过 NormalizeQuery。
// 比对 id、名称、说明与关键词：id 是宿主写代码时用的词，
// 操作员搜 base64 时往往就是把标识符敲进去了。
func Matches(needle string, t Tool) bool {
	if needle == "" {
		return true
	}
	return strings.Contains(t.joined(), needle)
}

// List 返回中栏此刻该列出的行。
//
// 没有搜索词就是该分节的工具；有就跨全目录取命中，顺序跟目录走。
// 搜索态不再叠加按分节过滤：搜索本来就是跨节的，若只在本节里找，
// 搜不到时人会以为那件工具被删了，而不是自己被上一节的选中困住了。
func List(groups []Group, sectionID, query string) []Hit {
	needle := NormalizeQuery(query)
	var out []Hit
	if needle == "" {
		sec, ok := sectionByID(groups, sectionID)
		if !ok {
			return nil
		}
		for _, t := range sec.Tools {
			out = append(out, Hit{Tool: t, Section: sec})
		}
		return out
	}
	for _, sec := range allSections(groups) {
		for _, t := range sec.Tools {
			if Matches(needle, t) {
				out = append(out, Hit{Tool: t, Section: sec, Cross: true})
			}
		}
	}
	return out
}

// sectionOwning 找出装着某件工具的分节，用于清掉搜索词后把左栏挪回工具所在那一档。
// 工具的 id 全目录唯一，所以第一个命中就是它。
func sectionOwning(groups []Group, toolID string) (Section, bool) {
	for _, sec := range allSections(groups) {
		for _, t := range sec.Tools {
			if t.ID == toolID {
				return sec, true
			}
		}
	}
	return Section{}, false
}
