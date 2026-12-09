// Package icon 是唯一的图标入口：内嵌 Lucide SVG，按 kebab 名在第一次使用时解析。
package icon

import (
	"embed"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed svg/*.svg
var files embed.FS

var (
	names       = list()
	mu          sync.Mutex
	cache       = map[string]*ui.SVG{}
	filledCache = map[string]*ui.SVG{}
)

func list() []string {
	entries, err := files.ReadDir("svg")
	if err != nil {
		panic(err)
	}
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = strings.TrimSuffix(e.Name(), ".svg")
	}
	slices.Sort(out)
	return out
}

// Must 按 name 返回图标；缺失时 panic。
func Must(name string) *ui.SVG {
	mu.Lock()
	defer mu.Unlock()
	if s, ok := cache[name]; ok {
		return s
	}
	if _, ok := slices.BinarySearch(names, name); !ok {
		panic("icon: no icon " + name)
	}
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	s := ui.MustParseSVG(data)
	cache[name] = s
	return s
}

// Filled 按 name 返回填充版 Lucide 图标。
func Filled(name string) *ui.SVG {
	mu.Lock()
	defer mu.Unlock()
	if s, ok := filledCache[name]; ok {
		return s
	}
	if _, ok := slices.BinarySearch(names, name); !ok {
		panic("icon: no icon " + name)
	}
	data, err := files.ReadFile("svg/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	data = []byte(strings.Replace(string(data), `fill="none"`, `fill="currentColor"`, 1))
	s := ui.MustParseSVG(data)
	filledCache[name] = s
	return s
}

// Names 按顺序列出全部图标名。
func Names() []string {
	return slices.Clone(names)
}
