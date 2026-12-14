package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// MentionMenuOptions 调整 MentionMenu。
type MentionMenuOptions struct {
	// Empty 在无人匹配时显示。
	Empty string
}

// MentionMenu 在调用方那颗字段下面弹出与查询绑定匹配的人名。
func MentionMenu(label string, field ui.Element, query func() string, people []string, chosen *int, open *bool, o MentionMenuOptions) ui.Element {
	if label == "" || len(people) == 0 || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(people) {
		panic(fmt.Sprintf("overlay: MentionMenu %q needs people, a choice or -1, and open", label))
	}
	for _, p := range people {
		if p == "" {
			panic(fmt.Sprintf("overlay: MentionMenu %q people need names", label))
		}
	}
	def(&o.Empty, "No one found")
	root := ui.Box()
	var openSig *ui.Signal[bool]
	openSig = suggest(root, field, label, query, len(people), func(i int) string { return people[i] }, func(int) string { return "user" }, open,
		func(i int) {
			*chosen = i
			openSig.Set(false)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("MentionMenu", "chose", "index", i)
		}, o.Empty)
	moved(openSig, "MentionMenu", nil, nil)
	return root
}
