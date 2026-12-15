package navigation

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// Page 是一个目的地的名字与路由路径。
type Page struct{ Name, Path string }

// routed 检查 pages，并找出 r 正在显示的那条最深的路径。
func routed(component, label string, r *ui.Router, pages []Page) int {
	if label == "" || r == nil || len(pages) == 0 {
		panic(fmt.Sprintf("navigation: %s %q needs a router and pages", component, label))
	}
	// 这里照读不解锁：Watch 的 getter 也调 routed，路由一变它得跟着醒；只要起手那一页
	// 的调用方（RouterTabs / SegmentNav 的装配期）自己包 ui.Untrack。
	at, path := -1, r.Path()
	for i, p := range pages {
		if p.Name == "" || !strings.HasPrefix(p.Path, "/") {
			panic(fmt.Sprintf("navigation: %s %q pages need a name and a path from /", component, label))
		}
		for _, q := range pages[:i] {
			if q.Path == p.Path {
				panic(fmt.Sprintf("navigation: %s %q lists %q twice", component, label, p.Path))
			}
		}
		inside := path == p.Path || strings.HasPrefix(path, strings.TrimSuffix(p.Path, "/")+"/")
		if inside && (at < 0 || len(p.Path) > len(pages[at].Path)) {
			at = i
		}
	}
	if at < 0 {
		panic(fmt.Sprintf("navigation: %s %q shows %q, under no page", component, label, path))
	}
	return at
}
