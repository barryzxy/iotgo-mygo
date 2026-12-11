package notes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "image/gif"  // 注册魔数：SniffImage 只解配置，但这几个包不引进来 DecodeConfig 不认识
	_ "image/jpeg" //
	_ "image/png"  //

	_ "golang.org/x/image/webp"
)

// withLock 在库根上跑一次要互斥的事。锁是 .lock 的 O_EXCL 创建——Windows 与 POSIX
// 都保证这步原子，比给整本文件上锁便宜。等不到锁不报错：两本笔记同时开着的现场里，
// 把人挡住两秒才说话是最不能接受的，而合并写回已经保证了「谁后写谁多并一点」不会丢篇。
func withLock(root string, fn func() error) error {
	lk := filepath.Join(root, lockName)
	deadline := time.Now().Add(lockTimeout)
	got := false
	for {
		f, err := os.OpenFile(lk, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			// 锁的效力在 O_EXCL 的创建本身，pid 只是给人看的注脚，写不成都无所谓。
			_, _ = f.WriteString(fmt.Sprint(os.Getpid()))
			_ = f.Close()
			got = true
			break
		}
		if !errors.Is(err, os.ErrExist) {
			break // 建不了锁（权限、目录没了）：不互斥也比干等强，错误留给 fn 自己报
		}
		if info, statErr := os.Stat(lk); statErr == nil && time.Since(info.ModTime()) > lockStale {
			_ = os.Remove(lk) // 上一任崩在路上了，遗骸清掉重来
			continue
		}
		if !time.Now().Before(deadline) {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	err := fn()
	if got {
		// 删不掉就留给下一任：文件一旦老过 lockStale 就会被当遗骸清掉，互斥不靠这句成功。
		_ = os.Remove(lk)
	}
	return err
}

// readIndexFile 读库根的索引。文件不在不是错误：那是「还没建过库」，Load 自己会补。
func readIndexFile(root string) (Library, []byte, bool, error) {
	raw, err := os.ReadFile(filepath.Join(root, IndexName))
	if errors.Is(err, os.ErrNotExist) {
		return Library{Version: Version}, nil, false, nil
	}
	if err != nil {
		return Library{}, nil, false, err
	}
	lib, err := Decode(raw)
	if err != nil {
		return Library{}, raw, true, err
	}
	return lib, raw, true, nil
}

// writeIndexFile 把索引原子写出。落盘前剥掉每一篇的 Body：正文在 .md 里，索引里再存
// 一份就有两个真本，而「谁盖谁」早晚要出事故——这是整个设计「单一权威」的那条底线。
func writeIndexFile(root string, l Library) ([]byte, error) {
	blob, err := json.MarshalIndent(strippedIndex(l), "", "  ")
	if err != nil {
		return nil, err
	}
	if err := writeFileAtomic(root, IndexName, blob); err != nil {
		return nil, err
	}
	return blob, nil
}

// strippedIndex 是拿去做索引的一份拷贝：正文清空，其余照旧。
func strippedIndex(l Library) Library {
	out := l.Clone()
	for i := range out.Notes {
		out.Notes[i].Body = ""
	}
	return out
}
