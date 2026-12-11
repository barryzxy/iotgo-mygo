package notes

// 草稿：那一版「改了但还没存上」的正文。
//
// 为什么落盘而不是只留在内存：笔记窗口是跟着连接窗口一起关的，进程被杀、机器没电、
// 或者人直接关了终端，内存里那一份就没了——而那恰恰是刚写了一段最要紧的东西的时候。
// 自动保存有自己的节拍（几秒一次），崩在两次之间的字总得有个地方放着。
//
// 为什么放在库根的 .drafts/ 而不是各 app 自己的存储里：正文的真本就是那支 .md，恢复
// 时要问的是「这一篇上次没存下来的是哪一版」，而 ID 是两本 app 共用的（共享库）。放
// 在自己那侧会变成「在 modbus 里改的稿，换到另一个 app 就看不见」。
//
// 它不是文稿内容，所以不进整本导出（note_export.go 排除 .drafts/）：恢复记录是本机的
// 状态，带着时间戳与窗口名，拷给别人只会让人多删一次。

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// DraftRecord 是一份没存下来的编辑。Window 是留下它的那扇窗口（哪个主机、哪个会话），
// 只用来在恢复时说得清「这是你在哪儿写的」，不参与任何判定。
type DraftRecord struct {
	Text      string
	UpdatedAt time.Time
	Window    string
}

// draftRel 是一篇的草稿该落的相对路径。ID 必须像个 ID：它直接进文件名，而共享库里的
// 索引是可以被人手改的 JSON，一个 "../../app" 就能让「存一份草稿」变成「写库根外面」。
// 我们自己的 ID 是十六进制串，含点、含横杠之外的分隔、或空的那些一律不收。
func draftRel(id string) (string, bool) {
	if id == "" || len(id) > 64 || strings.ContainsAny(id, `/\.`) {
		return "", false
	}
	return DraftsDirName + "/" + id + ".json", true
}

// SaveDraft 写一份草稿。同目录临时文件 + rename，与索引同一条原子写法：读到半截的
// JSON 等于那份稿子没了，而它正是「上一次没存下来」唯一的那一份。
func SaveDraft(root, id string, d DraftRecord) error {
	if root == "" {
		return ErrNoRoot
	}
	rel, ok := draftRel(id)
	if !ok {
		return fmt.Errorf("notes: bad draft id %q", id)
	}
	if len(d.Text) > MaxNotePayload {
		// 一篇写超了上限的草稿存下去也恢复不了（过不了 Validate），存它只是占地方。
		return fmt.Errorf("%w: %d bytes over %d", ErrTooLarge, len(d.Text), MaxNotePayload)
	}
	blob, err := json.Marshal(d)
	if err != nil {
		return err
	}
	return writeFileAtomic(root, rel, blob)
}

// LoadDrafts 读出库根下那些没存下来的编辑（键是笔记 ID），并报告读坏了或超上限而丢掉
// 的那几个文件名——调用方把它们并给 Events.Stuck：那都是「盘上有东西而我们处理不了」，
// 与「该进回收站却没挪动」是同一句话术。
//
// 单份坏掉不挡其余的：一个只有半截 JSON 的草稿文件不该让人这一轮的其他编辑都回不来。
func LoadDrafts(root string) (map[string]DraftRecord, []string) {
	if root == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(filepath.Join(root, DraftsDirName))
	if err != nil {
		return nil, nil // 没有这个目录是常态（从没崩过），不算见闻
	}
	out := make(map[string]DraftRecord)
	var stuck []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".json") {
			continue
		}
		id := strings.TrimSuffix(name, ".json")
		raw, err := os.ReadFile(filepath.Join(root, DraftsDirName, name))
		if err != nil {
			stuck = append(stuck, name)
			continue
		}
		var d DraftRecord
		if err := json.Unmarshal(raw, &d); err != nil {
			stuck = append(stuck, name)
			continue
		}
		if d.Text == "" {
			// 空正文不是「一版没存下来的编辑」，删掉它只是省一次问人；顺手清掉，
			// 否则下一次启动还会读它一遍。
			_ = DropDraft(root, id)
			continue
		}
		if len(d.Text) > MaxNotePayload {
			// 过不了的闸门就在恢复这一步先闸掉：让人点一下「接回」然后报「这篇太大了
			// 保存不了」，比不给他那个按钮坏得多。
			stuck = append(stuck, name)
			_ = DropDraft(root, id) // 删不掉也不拦恢复：下一轮启动照旧会再问一次
			continue
		}
		out[id] = d
	}
	return out, stuck
}

// DropDraft 删掉一篇的草稿。存成功之后与用户明确说「不要这一版」的时候各调一次；
// 删不动不报错给调用方——那不影响正文已经好好落在 .md 里这件事，而下一轮启动会再问
// 一次「接回」，人还能选丢弃。
func DropDraft(root, id string) error {
	if root == "" {
		return ErrNoRoot
	}
	rel, ok := draftRel(id)
	if !ok {
		return fmt.Errorf("notes: bad draft id %q", id)
	}
	err := os.Remove(absUnder(root, rel))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
