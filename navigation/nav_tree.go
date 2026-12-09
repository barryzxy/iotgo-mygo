package navigation

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// NavTree 是nested links，expand; open holds folder paths。
func NavTree(label string, list []Node, chosen *string, open map[string]bool) ui.Element {
	return tree("NavTree", label, list, chosen, open, nil, sound.Tap)
}
