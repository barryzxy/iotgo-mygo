package smithchart

import "image"

// Picture paints one chart frame into a bitmap of the given size. Props.View may
// be nil; OnPick is ignored. The result is suitable for PNG export or thumbnails.
func Picture(width, height int, props Props) image.Image {
	return PictureWithOptions(width, height, props, PictureOptions{})
}
