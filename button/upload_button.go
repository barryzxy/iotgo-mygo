package button

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// UploadButton accepts a dropped path and shows progress.
func UploadButton(label string, path *string, progress float64) ui.Element {
	if path == nil {
		panic("button: UploadButton needs a path")
	}
	root := progressButton(label, progress)
	// TODO(mygo 1.0): DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })
	if files := root.DroppedFiles(); len(files) > 0 {
		*path = files[0]
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("UploadButton", "dropped", "count", len(files))
	}
	return root
}
