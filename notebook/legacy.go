package notebook

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
)

// noteLegacyTombstone 是旧 KV 那一键迁过之后的样子。留着这一键而不是删掉：一个还在用
// 旧版本的 app 读到「没这个键」与读到「已经迁过」是两件事，后者说得出为什么。
type noteLegacyTombstone struct {
	Migrated bool `json:"migrated"`
	Version  int  `json:"version"`
}

// notesAdoptLegacy 把本 app 旧的那一本（正文内联在 KV 里）并进共享文件库，然后把那一
// 键刷成墓碑。返回并完之后库的快照——Adopt 写了盘，手上那一份已经不是最新的了。
//
// 每一步失败都只记日志不报错：旧库读不回、并不进去，都不能让人开不了笔记本——他手上
// 还有共享库里那些篇能看能写。不删旧键就是这条的代价：下一帧还会再试一次，而那比丢稿便宜。
func (b *Book) notesAdoptLegacy(lib notes.Library) notes.Library {
	raw, found, err := b.kvGet(KeyLegacyLibrary)
	if err != nil || !found || len(raw) == 0 {
		return lib
	}
	var done noteLegacyTombstone
	if err := json.Unmarshal(raw, &done); err == nil && done.Migrated {
		return lib
	}
	old, err := notes.Decode(raw)
	if err != nil {
		b.log(LogWarn, "notes legacy library unreadable", "error", err)
		return lib
	}
	taken, err := b.noteStore.Adopt(old, b.o.App, time.Now())
	if err != nil {
		b.log(LogWarn, "notes legacy merge failed", "error", err)
		return lib
	}
	if taken > 0 {
		b.log(LogInfo, "notes merged from this app's own library", "notes", taken)
	}
	if blob, err := json.Marshal(noteLegacyTombstone{Migrated: true, Version: notes.Version}); err == nil {
		_ = b.kvPut(KeyLegacyLibrary, blob)
	}
	return b.noteStore.Snapshot()
}

// noteDiskSaid 把一次读写在磁盘那一侧的见闻说成人能看见的那一句，细节留在日志里。
//
// 为什么只占那一条警告位而不是多开一条：笔记本只有一句「这一库现在有点问题」的位置
// （railBad 那一行），而写失败与文件不见了在人那里是同一种「我的字怎么样了」。真正要说清
// 的是数量与文件名，那就是日志的活——人报«笔记没了»的时候，只有日志能对上现场。
func (b *Book) noteDiskSaid(ev notes.Events) {
	if ev.Adopted > 0 || ev.Imported > 0 {
		b.log(LogInfo, "notes read back from the folder", "adopted", ev.Adopted, "imported", ev.Imported)
	}
	if ev.Conflicts > 0 {
		b.noteSayWarn(b.trf("Some notes were changed outside the notebook. The other version was kept in the folder (%d).", ev.Conflicts))
		b.log(LogWarn, "notes conflicted with the files on disk", "notes", ev.Conflicts)
	}
	if len(ev.Missing) > 0 {
		b.noteSayWarn(b.trf("%d notes have no file in the folder any more.", len(ev.Missing)))
		b.log(LogWarn, "notes files missing", "ids", strings.Join(ev.Missing, ","))
	}
	if len(ev.Skipped) > 0 {
		// 收进来会让整本库存不下，所以宁可留在盘上不进库：那一句要说，但说的是
		// 「有一支文件太大没接」，不是「库坏了」。
		b.noteSayWarn(b.trf("%d files were left out of the notebook for being too large.", len(ev.Skipped)))
		b.log(LogWarn, "note files skipped for size", "files", strings.Join(ev.Skipped, ","))
	}
	if len(ev.Stuck) > 0 {
		// 该进回收站却没挪动的文件：它会被下一次孤儿扫描当成用户新丢进来的一篇再收一遍。
		b.log(LogWarn, "removed note files could not be moved", "files", strings.Join(ev.Stuck, ","))
	}
	if ev.Pruned > 0 {
		// 回收站过了保留期。这一句不是警告而是告知：他以前提不到那些文件，而目录里确实
		// 少了几支——不说一句就会变成「我的文件自己没了」那一种报障。
		b.noteSayWarn(b.trf("%d old entries were cleared from the trash.", ev.Pruned))
		b.log(LogInfo, "trash entries aged out", "files", ev.Pruned)
	}
	if len(ev.ReadOnly) > 0 {
		// 只读那几篇的编辑没被写回去：必须说，否则人以为存上了——而下一轮也不会再试
		// （基线没刷，那句「还没存」会一直挂到他自己去改文件权限）。
		b.noteSayWarn(b.trf("%d notes are read-only; their edits were not written back.", len(ev.ReadOnly)))
		b.log(LogWarn, "note files are read-only", "files", strings.Join(ev.ReadOnly, ","))
	}
	if ev.Drafts > 0 {
		// 上一次没存下来的编辑。它不是一句警告（东西在，没有丢），但也不能不声不响地
		// 摆在盘上：那一排按钮要到了眼前他才接得回去。
		b.noteSayWarn(b.trf("%d drafts were kept from the last run.", ev.Drafts))
		b.log(LogInfo, "unsaved note drafts kept", "notes", ev.Drafts)
	}
}

// noteSayWarn 占住那一条警告位。已经有一句就不插话：「存不下」与「文件不见了」同时
// 说出来只会把人带向「到底哪个坏了」，而先那一句才是他还能不能继续写的根据。
func (b *Book) noteSayWarn(text string) {
	if b.noteWarn == "" {
		b.noteWarn = text
	}
}

// notesMigration 填两条迁移的输入：只有这里拿得到全局笔记那一句原文与配置档。
// 标题用当前语言的文案存进去，是因为迁移出来的那一篇要能在树里被认出来——它是数据
// 不是界面串，所以不靠画的时候再翻译。
func (b *Book) notesMigration() notes.Migration {
	m := notes.Migration{GlobalTitle: b.tr("Notebook (migrated)"), App: b.o.App}
	if raw, found, err := b.kvGet(KeyGlobalNote); err == nil && found {
		m.GlobalBody = string(raw)
	}
	return m
}

// noteFail 存不下时说那一句共用的话术，并留一份日志。
//
// 为什么只有一句：写失败与读失败、超上限与库坏了，在界面上都是「这一步没做成」，
// 分三处各写一句早晚飘开，剩下的就是一个抹不掉的警告。真正的细节进 devlog——窗口
// 关了以后人再说「笔记没存上」，只有日志能查。ErrNoStore（纯引擎单测、没开过界面）
// 什么也不说，那是没有库，不是库坏了。
func (b *Book) noteFail(err error) {
	if errors.Is(err, notes.ErrNoStore) {
		return
	}
	b.noteSayWarn(b.tr("The notebook could not be written."))
	b.log(LogWarn, "notes save failed", "error", err)
}
