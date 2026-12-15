package navigation

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// NavTree 是嵌套的链接，可以展开；open 装着文件夹的路径。
func NavTree(label string, list []Node, chosen *string, open map[string]bool) ui.Element {
	return tree("NavTree", label, list, chosen, open, nil, sound.Tap)
}
