package display

import "github.com/egoist/mygo/ui"

// Avatar is an image or initials in a circle.
func Avatar(name string, image *ui.Bitmap) ui.Element {
	c := ui.Current()
	return avatarCircle(name, image, ui.Untrack(c.Theme).Space(10))
}
