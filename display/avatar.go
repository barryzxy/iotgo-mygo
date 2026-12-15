package display

import "github.com/egoist/mygo/ui"

// Avatar 是一个圆形的图片或首字母。
func Avatar(name string, image *ui.Bitmap) ui.Element {
	c := ui.Current()
	return avatarCircle(name, image, ui.Untrack(c.Theme).Space(10))
}
