package data

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// JSONTreeOptions 用于配置 JSONTree。
type JSONTreeOptions struct {
	// Expand names an arrow; it takes the key.
	Expand string
	// Search 是过滤条的文案，同时是它的无障碍名；留空按 "Search this JSON"。
	Search string
	// Query 是宿主持有的那串查找词：给它就在树上方多一条过滤条，命中连祖先自动摊开。
	// 命中的那几个字母转 Accent；清空则退回宿主原来那一份展开集。留 nil 是原来那棵树。
	Query *string
}

// pointer escapes a key as a JSON Pointer token.
var pointer = strings.NewReplacer("~", "~0", "/", "~1")

// JSONTree shows decoded JSON colored by type; open holds pointers.
func JSONTree(label string, value any, open *ui.Set[string], o JSONTreeOptions) ui.Element {
	c := ui.Current()
	if label == "" || open == nil {
		panic(fmt.Sprintf("data: JSONTree %q needs open paths", label))
	}
	def(&o.Expand, "Expand %s")
	t := ui.Untrack(c.Theme)
	// 查找词住在宿主指针里，镜像成信号：视图只装配一轮，树要跟着刚敲的字重画就得有这根信号。
	q := ui.NewSignal("")
	if o.Query != nil {
		def(&o.Search, "Search this JSON")
		q = host(o.Query)
	}
	box := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleTree).Label(label)
	// added 记着本件替宿主摊开的那些路径：换词或清空就原样收回去，
	// 宿主自己展开的分支一枚都不动。摊开走 open 而不是另算一份，箭头才跟着转。
	var added []string
	fold := func(word string) bool {
		turned := false
		for _, p := range added {
			open.Delete(p)
			turned = true
		}
		added = nil
		if word != "" {
			for _, hit := range hits(t, value, word) {
				for _, up := range above(hit) {
					// 命中的那一行自己不用摊（它已经看得见），宿主早开着的也不记在本件账上。
					if up == hit || open.Has(up) {
						continue
					}
					open.Add(up)
					added = append(added, up)
					turned = true
				}
			}
		}
		return turned
	}
	if o.Query != nil {
		// 起手与改词都交给这条 Watch 的 apply：写宿主的折叠集不能排在装配体里
		// （那一趟的读只发生一次、写又算越界），而 apply 恰好「刚装上」与「词变了」都跑。
		painted := false
		ui.Watch(q.Get, func(word, _ string) {
			// 折叠集是靠整棵树重画才跟上箭头的（见 branch 的箭头）：折过才报一声。
			folded := fold(word)
			if painted && folded {
				box.SetChanged()
			}
			painted = true
		})
	}
	return box.Children(func() {
		if o.Query != nil {
			// 过滤条与 TableToolbar 那一条同件：自带放大镜与清空那颗 X，
			// 宿主从别处写的词也经 host 那条轮询接进来。
			ui.SearchField(q).Placeholder(o.Search).Label(o.Search).Style(s.Width(s.Fill)).
				OnChange(func() { sound.Play(sound.Tick) })
		}
		root.Children(func() {
			node(box, t, q, o.Query != nil, "JSONTree", "$", value, "$", 0, o.Expand, open)
		})
	})
}

// node 画一个节点与它的孩子：branch 是那一行，kids 是收着的那叠。lit 为真时键名
// 跟着查找词高亮（见 litRun）。路径的拼法与 hits 必须一致，否则摊开的是别的分支。
func node(root ui.Element, t *ui.Theme, q *ui.Signal[string], lit bool, component, key string, v any, path string, depth int, expand string, open *ui.Set[string]) {
	var keys []string
	var at func(k string) any
	switch v := v.(type) {
	case map[string]any:
		for k := range v {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		at = func(k string) any { return v[k] }
	case []any:
		for i := range v {
			keys = append(keys, strconv.Itoa(i))
		}
		at = func(k string) any { i, _ := strconv.Atoi(k); return v[i] }
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		branch(root, component, fmt.Sprintf(expand, key), path, depth, at != nil, open, nil, nil, func() {
			if lit {
				ui.Spans(func() []ui.Span { return litRun(t, q.Get(), key, s.FontWeight(s.Bold)) }).Style(s.SingleLine(true))
			} else {
				ui.Text(key).Style(s.FontWeight(s.Bold), s.SingleLine(true))
			}
			shown, ink := scalar(t, v)
			if at != nil {
				shown, ink = fmt.Sprintf("{%d}", len(keys)), s.Palette.TextMuted
				if _, ok := v.([]any); ok {
					shown = fmt.Sprintf("[%d]", len(keys))
				}
			} else if lit {
				// 标量的读数也会命中（见 hits），那一截同样得看得出来。
				ui.Spans(func() []ui.Span { return litRun(t, q.Get(), shown, s.TextColor(ink)) }).Style(s.SingleLine(true))
				return
			}
			ui.Text(shown).Style(s.TextColor(ink), s.SingleLine(true))
		})
		if at != nil {
			// The set is read again as the fold paints: a branch opened
			// elsewhere still shows its own children.
			kids(func() bool { return open.Has(path) }, func() {
				for _, k := range keys {
					node(root, t, q, lit, component, k, at(k), path+"/"+pointer.Replace(k), depth+1, expand, open)
				}
			})
		}
	}).Key(path)
}

// litRun 把一段文字切成命中那段与前后两段（见 kit.Marked）：大小写不敏感，
// 找 JSON 的人不会先去想清楚大小写。base 是这一行原来的样子（键名粗、标量带色），
// 三段都得带着它，不然命中会把一半字母挤成不粗。
func litRun(t *ui.Theme, word, text string, base s.Attr) []ui.Span {
	lo := strings.Index(strings.ToLower(text), strings.ToLower(word))
	if word == "" || lo < 0 {
		return []ui.Span{{Text: text, Style: base}}
	}
	out := kit.Marked(t, text, lo, lo+len(word))
	for _, i := range []int{0, 1, 2} {
		out[i].Style = s.Of(base, out[i].Style)
	}
	return out
}

// hits 找出键名或标量的读数里带这个词的节点路径。
func hits(t *ui.Theme, v any, word string) []string {
	var out []string
	want := strings.ToLower(word)
	said := func(s string) bool { return strings.Contains(strings.ToLower(s), want) }
	var walk func(v any, path string)
	walk = func(v any, path string) {
		switch v := v.(type) {
		case map[string]any:
			for k, x := range v {
				p := path + "/" + pointer.Replace(k)
				if said(k) {
					out = append(out, p)
				}
				walk(x, p)
			}
		case []any:
			for i, x := range v {
				p := path + "/" + strconv.Itoa(i)
				walk(x, p)
			}
		default:
			if shown, _ := scalar(t, v); said(shown) {
				out = append(out, path)
			}
		}
	}
	walk(v, "$")
	return out
}

// above 是一条路径的每一级祖先：键里的“/” 早在拼路径时换成了 ~1（见 pointer），
// 所以这么切不会切进键名。
func above(path string) []string {
	parts := strings.Split(path, "/")
	out := make([]string, 0, len(parts))
	for i := range parts {
		out = append(out, strings.Join(parts[:i+1], "/"))
	}
	return out
}
