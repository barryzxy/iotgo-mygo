package notes

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "image/gif"  // 注册魔数：SniffImage 只解配置，但这几个包不引进来 DecodeConfig 不认识
	_ "image/jpeg" //
	_ "image/png"  //

	_ "golang.org/x/image/webp"
)

// PruneTrash 清掉回收站里过了保留期的那几项（连同附件夹），返回删掉的条数。只在启动
// Load 时跑一遍：它删的是文件，放进任何每帧或每次保存的路径都会让「清垃圾」这件事的
// 时机变得没人说得清。
//
// 年龄优先看名字里那个纳秒前缀（moveToTrash 写的），读不动才退回文件的修改时间——
// 人从别处拖进 .trash/ 的一份没有我们的前缀，只看名字它永远不会被清，回收站于是成了
// 一个只进不出的目录。
func PruneTrash(root string, now time.Time) (int, error) {
	if root == "" {
		return 0, nil
	}
	dir := filepath.Join(root, TrashDirName)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, e := range entries {
		age, ok := trashAge(e, now)
		if !ok || age < TrashRetention {
			continue
		}
		// 名字来自 ReadDir，一定不含路径分隔符，删不出这个目录。
		if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

// trashAge 说那一进回收站的东西待了多久。ok 为 false 是「连时间都问不出来」，那种
// 一律不动：说不清它多老的时候，留下是安全的、删掉不是。
func trashAge(e os.DirEntry, now time.Time) (time.Duration, bool) {
	name := e.Name()
	if i := strings.IndexByte(name, '-'); i > 0 {
		if ns, err := strconv.ParseInt(name[:i], 10, 64); err == nil && ns > 0 {
			at := time.Unix(0, ns)
			if now.Before(at) {
				// 时钟对不齐（另一台机器同步过来的）：当刚扔进去的，再等一个周期。
				return 0, true
			}
			return now.Sub(at), true
		}
	}
	info, err := e.Info()
	if err != nil {
		return 0, false
	}
	return now.Sub(info.ModTime()), true
}

// moveToTrash 把一篇的 .md 与附件夹一起挪进 .trash/：名字带上纳秒前缀防重名（同一
// 标题删两次会走这条路）。挪不动就只断引用并留着文件——孤儿扫描会把它捡回来，
// 「删了又出现」确实烦，但悄悄丢文件更糟；日志里那句话是查现场用的。
func moveToTrash(root, rel string) error {
	src := absUnder(root, rel)
	if _, err := os.Stat(src); errors.Is(err, os.ErrNotExist) {
		// 已经不在：另一本笔记先删过它，或者人自己挪走了。没东西可扔不算失败。
		return nil
	}
	base := filepath.Base(src)
	dst := filepath.Join(root, TrashDirName, fmt.Sprintf("%d-%s", time.Now().UnixNano(), base))
	if err := os.MkdirAll(filepath.Join(root, TrashDirName), 0o700); err != nil {
		return err
	}
	if err := os.Rename(src, dst); err != nil {
		return err
	}
	// 附件夹与 .md 同名平级（*_assets / 旧 *.assets），跟着一起走。
	for i, suf := range []string{AssetsSuffix, LegacyAssetsSuffix} {
		assets := strings.TrimSuffix(src, ".md") + suf
		if _, err := os.Stat(assets); err == nil {
			adst := filepath.Join(root, TrashDirName, fmt.Sprintf("%d-%s", time.Now().UnixNano()+int64(i)+1, filepath.Base(assets)))
			_ = os.Rename(assets, adst) // 挪不动不影响正文进回收站
		}
	}
	return nil
}
