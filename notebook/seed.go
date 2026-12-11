package notebook

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
)

// noteSeedRelease 是第一次绑定笔记库时那一步：没种过才塞一篇更新说明进去。
//
// 为什么 flag 存到 localstore 而不是 settings：种没种过属于「数据」而不是「怎么看」，
// 与用户是否会清库有关系；把它塞进 settings JSON 就出现「settings 说种过而库已经空」
// 这类现场。localstore 与各自的 app.db 同生同老，而共享库是所有 app 共用的——flag 留在
// 本 app 的 KV 里，恰好就是「每个 app 一份更新说明」那句话的存法（各 app 的更新内容不同）。
//
// 为什么不拿标题或 tag 判重：一篇「更新说明」被用户改名或被删后，从行为上看
// 都是「不想要这篇」——所以只用 flag 说话，不看当前库里的名字。
//
// 为什么还要查一次正文哈希：库现在是共享的一本。同一个 app 升级前已经种过一篇、旧 KV
// 那一本并进共享库时又带了一份同样的字，只看 flag 就会再种第三篇。认 notes.Hash(正文)
// 而不是标题：人改得了标题，改不了他还没动过的那一篇正文。
func (b *Book) noteSeedRelease() {
	// 没给正文就是不种。这一句必须挡在最前面：不然宿主那边 embed 漏了一个文件，
	// 库里就凭空多出一篇空正文的「更新说明」，而 flag 已经落下，再也不会被纠正。
	if b.o.SeedBody == "" {
		return
	}
	if raw, found, err := b.kvGet(KeySeededRelease); err == nil && found && len(raw) > 0 {
		return
	}
	sum := notes.Hash(b.o.SeedBody)
	for _, n := range b.noteLib.Notes {
		if notes.Hash(n.Body) == sum {
			_ = b.kvPut(KeySeededRelease, []byte("1"))
			return
		}
	}
	now := time.Now()
	next, one := notes.NewNote(b.noteLib.Clone(), "", now)
	next = notes.SetTitle(next, one.ID, b.tr("Release Notes"), now)
	next = notes.SetBody(next, one.ID, b.o.SeedBody, now)
	// 种进去的那一篇也是本 app 写的：不打来源，共享库里就看不出它是哪个 app 种的了。
	next = notes.SetAppSource(next, one.ID, b.o.App, now)
	saved, err := b.noteStore.Save(next)
	if err != nil {
		// 落不回就算了：下一次进 notesBind 会重试。warning 条由 notesWrite 一路
		// 已经说过，这里不重复。
		return
	}
	b.noteLib = saved
	_ = b.kvPut(KeySeededRelease, []byte("1"))
}
