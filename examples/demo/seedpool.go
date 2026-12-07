package main

import (
	"reflect"
	"strings"
)

// 本文件只管一件事：「刚才那串选项」怎么被后面的参数要回去。
//
// 库里最多的一类校验不是数值，而是引用完整性——choice 族要 selected ∈ items，
// data 族要规则里的字段与运算符是已提供的列，chart 族要边的两端都是已知节点，
// devtools 族要 span 的父项在它之前。反射各造一串必然对不上，于是几十张卡片
// 一起停在占位上。这里把造过的列表按参数名留档，取值时按字段名回查。

// refWords 是「这一位要从已有列表里挑」的参数名与字段名。名单写得很窄：
// 身份类字段（Name、ID）与通用名词（item、size、zone）一律不收，它们要的是
// 彼此互不相同，从列表里取反而造出双胞胎（marketing.Changelog 的 blank or
// repeated、choice.Transfer 的 distinct items 都是这么怀的）。剩下能收的都是
// 「选中项」与「引用别的项」这两个语义。
var refWords = map[string]bool{
	"selected": true, "selection": true, "current": true, "picked": true,
	"chosen": true, "active": true, "preferred": true,
	"taken": true, "unavailable": true, "hidden": true, "removed": true,
	"excluded": true, "marked": true, "flags": true, "learned": true,
	"from": true, "to": true, "target": true, "source": true,
	"field": true, "fields": true, "op": true, "operator": true, "operators": true,
}

// toWords 是引用里的「另一端」：边的终点、动作的目标。与起点取同一条会被
// 图类组件以「需要两个已知节点」拒掉，所以错开一位。
var toWords = map[string]bool{"to": true, "target": true, "end": true, "right": true, "b": true}

// rootWords 是「只能指向排在它之前的那一条」的字段：父级、上一条。首条给空，
// 组件把它当根节点，devtools.Traces 的 "span comes before its parent" 就来自这里。
var rootWords = map[string]bool{"parent": true, "above": true, "before": true, "prev": true, "previous": true}

// identity 是结构体元素对外表示自己的字段名，按优先级排：列表里的项要靠它被选中。
var identity = []string{"Name", "Label", "Title", "ID", "Key", "Text", "Value", "Path", "Version"}

// freeWords 是「这一位是人要打的字」：搜索词、草稿、标题、路径、邮箱。把它们当成
// 选择位从 pool 里抓一个名字，反而过不了校验（input.SearchField 的 query 要看着
// 像搜索词，files.RenameRow 的 name 要与任何列表无关）。
//
// 名单里不收 selected / current / country / region 这类名词：它们要的就是列表里
// 那一项，逐字相同才算数。
var freeWords = map[string]bool{
	"query": true, "search": true, "q": true, "draft": true, "comment": true,
	"text": true, "body": true, "content": true, "description": true, "summary": true,
	"message": true, "note": true, "caption": true, "subject": true, "title": true,
	"label": true, "name": true, "placeholder": true, "value": true, "answer": true,
	"code": true, "mask": true, "hex": true, "font": true, "email": true, "mail": true,
	"url": true, "href": true, "link": true, "file": true, "filename": true,
	"currency": true, "unit": true, "prefix": true, "suffix": true, "format": true,
	"fmt": true, "version": true, "password": true, "secret": true, "phone": true,
	"tel": true, "role": true, "commit": true, "author": true, "language": true,
}

// choice 看这一位是不是该从列表里取值。命中返回 (值,true)，交给 text 收尾；
// 没有留档列表时返回 false，让调用方照原来的规则造文本。
func (s *seeder) choice(a at) (string, bool) {
	ps := parts(a.hint)
	for _, p := range ps {
		if !rootWords[p] {
			continue
		}
		// 父项只能在同一列表里往前找，不能顶到上一层的选项池。
		if len(s.local) == 0 || a.el == 0 {
			return "", true // 首条没有父项：空串就是「我是根」。
		}
		return s.local[(a.el-1)%len(s.local)], true
	}
	for _, p := range ps {
		if !refWords[p] {
			continue
		}
		pool := s.poolFor(ps)
		if len(pool) == 0 {
			return "", false
		}
		if toWords[p] {
			return pool[(a.el+1)%len(pool)], true
		}
		return pool[a.el%len(pool)], true
	}
	return "", false
}

// poolFor 按字段名回查列表：fields -> 参数名为 fields 的那串，field 亦然；
// 查不到就退回「最近造出的那串」——NetworkGraph 的 Edge{From,To} 要的就是 nodes。
func (s *seeder) poolFor(ps []string) []string {
	for _, p := range ps {
		for _, key := range []string{p, p + "s", strings.TrimSuffix(p, "s") + "s"} {
			if list, ok := s.pools[key]; ok && len(list) > 0 {
				return list
			}
		}
	}
	return s.pool
}

// remember 给 slice 收尾：留档这一串，并唤醒排在它前面的选择型指针。
func (s *seeder) remember(a at, list []string) {
	if len(list) == 0 {
		return
	}
	s.pool = list
	s.poolN = len(list)
	if s.pools == nil {
		s.pools = map[string][]string{}
	}
	if a.hint != "" {
		s.pools[a.hint] = list
	}
	for _, fn := range s.pending {
		fn()
	}
	s.pending = nil
}

// ident 取一个元素的对外名字：优先认得出的身份字段，否则第一个非空字符串字段。
// 图表与列表的校验拿名字当键，选中的值必须与它逐字相同，所以这里直接读回字段。
func ident(v reflect.Value) string {
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			return ""
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return ""
	}
	var first string
	for _, name := range identity {
		for i := 0; i < v.NumField(); i++ {
			f := v.Type().Field(i)
			if f.PkgPath != "" || f.Type.Kind() != reflect.String {
				continue
			}
			got := v.Field(i).String()
			if got == "" {
				continue
			}
			if first == "" {
				first = got
			}
			if f.Name == name {
				return got
			}
		}
	}
	return first
}

// freeText 问「这一位是不是自由文本」。命中 refWords 的位优先当选择位：
// data.QueryBuilder 的 fields 既像名词又像选项池，选错方向就整卡占位。
func (s *seeder) freeText(a at) bool {
	ps := parts(a.hint)
	if hasAny(refWords, ps) {
		return false
	}
	return hasAny(freeWords, ps)
}

// hasAny 报告词元里是否命中集合中的某一项。
func hasAny(set map[string]bool, ps []string) bool {
	for _, p := range ps {
		if set[p] {
			return true
		}
	}
	return false
}

// take 决定一条引用型切片取几项：路径、面包屑、选中集合只要一条真在列表里的项，
// 多取一条就可能「leaves the tree」（choice.Cascade）；其余多选位取两条才看得出勾选状态。
func (s *seeder) take(a at, n int) int {
	ps := parts(a.hint)
	if hasStem(ps, "path", "trail", "chain", "breadcrumb") || hasAny(refWords, ps) {
		return min(1, n)
	}
	return min(2, n)
}

// await 登记「等下一串列表造好再填」：form.AddressForm 的 country *string 排在
// countries []string 之前，指针得先建出来（控件吃的是指针），值延到 remember 那一步。
//
// done 是关键：fill 填上过就不再走 fallback，否则 settle 会把刚建立的引用关系
// 又抹成自由文本，卡片回到「selection is not an item」的原点。
func (s *seeder) await(a at, fill func([]string), fallback func()) {
	hint := a.hint
	done := false
	s.pending = append(s.pending, func() {
		if pool := s.poolFor(parts(hint)); len(pool) > 0 {
			fill(pool)
			done = true
		}
	})
	s.orphan = append(s.orphan, func() {
		if !done {
			fallback()
		}
	})
}

// settle 在整张卡的实参都造完之后收尾：跑一遍兜底，把仍然空着的选择位填上文本。
//
// 为什么不在 pointer() 里直接造文本：那样排在后面的列表就没机会顶掉它，而
// 顶掉必须发生在指针被交给控件之后、被组件读值之前——只有这里同时满足。
func (s *seeder) settle() {
	for _, fn := range s.orphan {
		fn()
	}
	s.orphan, s.pending = nil, nil
}
