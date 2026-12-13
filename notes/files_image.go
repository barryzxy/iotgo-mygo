package notes

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"

	_ "image/gif"  // 注册魔数：SniffImage 只解配置，但这几个包不引进来 DecodeConfig 不认识
	_ "image/jpeg" //
	_ "image/png"  //

	_ "golang.org/x/image/webp"
)

// SniffImage 按魔数认一张图的格式并给出该用的扩展名。返回 ErrBadImage 的是不收的
// 类型；尺寸越界返回 ErrImageSize。解码用的是 DecodeConfig——只读头部，几百兆的
// 相机原图也不会在这里被整张解进内存。
func SniffImage(data []byte) (ext string, err error) {
	cfg, format, err := image.DecodeConfig(bytesReader(data))
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrBadImage, err)
	}
	if cfg.Width < minImageSide || cfg.Height < minImageSide {
		return "", fmt.Errorf("%w: %dx%d under %dpx", ErrImageSize, cfg.Width, cfg.Height, minImageSide)
	}
	if cfg.Width > maxImageSide || cfg.Height > maxImageSide {
		return "", fmt.Errorf("%w: %dx%d over %dpx", ErrImageSize, cfg.Width, cfg.Height, maxImageSide)
	}
	switch format {
	case "png":
		return "png", nil
	case "jpeg":
		return "jpg", nil
	case "gif":
		return "gif", nil
	case "webp":
		return "webp", nil
	}
	return "", fmt.Errorf("%w: %s", ErrBadImage, format)
}

// imageExts 是这一本笔记认的图片扩展名（不带点，全小写），与 SniffImage 收的那几种一一
// 对应。选文件的对话框与从文件管理器拖进来那一步都读它：两处各写一份清单的下场是
// 「对话框里选得到的图，拖进来却说不是图」。
var imageExts = []string{"png", "jpg", "jpeg", "gif", "webp"}

// ImageExts 给那份清单的一份拷贝——导出的得是值，否则谁都能往里加一项或抹掉一项。
func ImageExts() []string {
	return append([]string(nil), imageExts...)
}

// HasImageExt 说一个文件名字面上像不像那几种图。到底收不收仍以内容为准（SniffImage 读
// 魔数，人从微信另存为能造出叫 .jpg 的 webp），这一条只管「值不值得为它开一次读取」：
// 一次拖进来二十个文件时，不该把几百兆的视频也读进内存。大小写不论；没有扩展名的
// （相册里那种目录、或以日期命名的文件）自然不算。
func HasImageExt(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	if ext == "" {
		return false
	}
	ext = strings.TrimPrefix(ext, ".")
	for _, want := range imageExts {
		if ext == want {
			return true
		}
	}
	return false
}

// bytesReader 是 DecodeConfig 要的那点接缝。标准库没有 FromReader，包一层。
func bytesReader(data []byte) *strings.Reader {
	return strings.NewReader(string(data)) // 只读头部，字符串拷贝在 20MB 上限内付得起
}

// ImageRef 算一张图该落的相对引用与库内路径：正文里写的就是 ref（相对 .md：
// 文件名_assets/img-….png），dest 是库根下的完整相对路径。名字带内容哈希：同一张图
// 贴两遍只会落一份。
func ImageRef(l Layout, title, id string, data []byte, ext string) (ref, dest string) {
	name := NoteFileName(title, id)
	sum := shortHash(string(data))
	file := "img-" + sum[:8] + "." + ext
	dir := assetsBase(name)
	return dir + "/" + file, l.DirRel() + "/" + dir + "/" + file
}

// SaveImage 落一张图到这篇旁边的 文件名_assets/，并返回该插进正文的那一句引用。
// 上限与尺寸在 SniffImage 里判；内容寻址的名字意味着同一张图重复插入只多一次同内容写入。
//
// 布局从库里那一篇推导（title 例外：它可能是草稿里刚改过、还没写回库的那一句），因为
// 「图落在哪一层」必须与它的 .md 同一个目录，而 app 层只知道自己打开的是哪个 app——
// 让它自己拼就会把别人的笔记的图插进自己的分区。
func SaveImage(root string, lib Library, currentApp, title, id string, data []byte) (string, error) {
	if root == "" {
		return "", ErrNoRoot
	}
	if len(data) > MaxImageBytes {
		return "", fmt.Errorf("%w: %d bytes over %d", ErrTooLarge, len(data), MaxImageBytes)
	}
	ext, err := SniffImage(data)
	if err != nil {
		return "", err
	}
	n, known := lib.NoteByID(id)
	if known && n.Origin != "" {
		return saveOriginImage(n.Origin, data, ext)
	}
	l := Layout{App: currentApp}
	if known {
		l = LayoutOf(lib, currentApp, n)
	}
	// 只读的一篇不收新图：正文写不进去，那句引用就成了指向一个没人认领的文件的死链，
	// 而附件夹里会多出一张再没人生效过的图。
	if rel := ExternalRel(l, title, id); fileIsReadOnly(root, rel) {
		return "", fmt.Errorf("%w: %s", ErrReadOnly, rel)
	}
	ref, dest := ImageRef(l, title, id, data, ext)
	if err := writeFileAtomic(root, dest, data); err != nil {
		return "", err
	}
	return "![](" + ref + ")", nil
}

// saveOriginImage 给挂载的那一篇把图落在它自己的 .md 旁边。正文里那一句引用是相对
// .md 解析的（库内那一篇也是），而挂载的那一篇的 .md 在库外：图写进库里就等于插了一个
// 死链，顺便在库里留一张再没人认领的图。夹子名用源文件自己的基名（mounted.md →
// mounted_assets/），与它旁边本来就在的那一个合流，而不是另外开一个以标题命名的。
//
// 只读的一篇不收新图，与库内那一条同一个道理：正文写不回去，那句引用就是死链。
func saveOriginImage(originMD string, data []byte, ext string) (string, error) {
	if originIsReadOnly(originMD) {
		return "", fmt.Errorf("%w: %s", ErrReadOnly, originMD)
	}
	sum := shortHash(string(data))
	stem := strings.TrimSuffix(filepath.Base(originMD), filepath.Ext(originMD))
	dir := stem + AssetsSuffix
	file := "img-" + sum[:8] + "." + ext
	if err := writeFileAtomicAt(filepath.Join(filepath.Dir(originMD), dir, file), data); err != nil {
		return "", err
	}
	return "![](" + dir + "/" + file + ")", nil
}

// ------------------------------------------------------------------ 库与盘的对照
