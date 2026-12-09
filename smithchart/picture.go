package smithchart

import "image"

// Picture 将一帧图表画进给定尺寸的位图。Props.View 可为 nil；OnPick 被忽略。结果可用于 PNG 导出或缩略图。
func Picture(width, height int, props Props) image.Image {
	return PictureWithOptions(width, height, props, PictureOptions{})
}
