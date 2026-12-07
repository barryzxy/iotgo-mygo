package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// UploadButton accepts a dropped path and shows progress.
func UploadButton(label string, path *string, progress any) ui.Element {
	if path == nil {
		panic("button: UploadButton needs a path")
	}
	root := progressButton(label, progress)
	root.OnFileDrop(func(files []string) {
		if len(files) == 0 {
			return
		}
		*path = files[0]
		sound.Play(sound.Drop)
		kit.Log("UploadButton", "dropped", "count", len(files))
	})
	return root
}
