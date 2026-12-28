# iotgo-mygo 的构建入口。本库不打 tag，宿主（../tmai-iotgo-* 各仓）经 go.mod 里
# 的 `replace github.com/barryzxy/iotgo-mygo => ../iotgo-mygo` 取用，所以这里不产出
# 可发布的二进制，只产出两件事：一是「原生变了以后库还能用」的证据，二是把原生的
# 破坏性变更收敛在这一处吸收掉——宿主十五仓不该各自去改调用点。
#
# 注释用中文，跟库内 Go 文件的说明性注释一致；@echo 一律英文：Windows 上 make 跑在
# cmd.exe 里，控制台代码页不是 UTF-8，中文回显会变乱码（配方里的中文路径没有这个问题，
# 因为那是交给程序自己解码的参数）。

MYGO ?= go tool mygo
MYGO_MOD ?= github.com/egoist/mygo
LIB ?= github.com/barryzxy/iotgo-mygo

# gofmt 没有排除项，所以不能写 `gofmt -w .`：`.tmp/` 里是各轮巡检的一次性工具与输出
# （链式属性扫描、uitest 转化审计那些）；旧版本这里还放过别的库的浅克隆（CrychicUI-main、
# lobe-mygo-main），现已清掉，但递归格式化这个习惯不能开。`tmp/` 里是库副本（idx2、idxtree、
# libclean 各自带 go.mod）与扫描件，同样不该被格式化。`go list ./...` 也不能当目录来源
# ——它现在就把 tmp/c32、tmp/hold、tmp/qrprobe 三处草稿当成包拖进来（倒是那三份带 go.mod
# 的库副本不在 ./... 里）。于是只能显式列目录：新增顶层包时把目录名
# 补进 GODIRS，漏了不会静默出错，只是那一个目录不被 `make fmt` 看到。
GODIRS := account agent ansi appkit block brand button chart chat choice code color \
	content dashboard data datetime desktop devtools diagram display feedback files \
	finance flag flow form formula fuzzy fx game geo health home hotkey icon input \
	kit layout learn mail marketing mdstream media motion navigation notebook notes overlay packager \
	project schedule screen series shell shop smithchart social software sound theme tileproj tmaitools toolkit tonal typography \
	uitest examples icons internal tools

# .PHONY 里写 pattern 本身，不要展开成 mcheck-button 这些具体名字：名字一进 .PHONY，
# make 就给它记下一条「无配方」的显式目标，反过来压制 mcheck-% 那条 pattern，
# 整条 migrate-check 只会回一句 Nothing to be done。
.PHONY: help build test vet fmt fmt-check demo gen gen-check migrate-check migrate-apply \
	upgrade-mygo upgrade check version mcheck-% mapply-%

help:
	@echo make build              go build ./...
	@echo make test               go test ./... includes internal/archtest rules
	@echo make vet                $(MYGO) vet ., which also runs go vet ./... see vet above
	@echo make fmt                gofmt -w over the listed package dirs
	@echo make fmt-check          fail if any .go in the tree is not gofmt'd
	@echo make demo               go run ./examples/demo
	@echo make gen                regenerate catalog, registry and docs/api
	@echo make gen-check          fail if those generated files drifted from the source
	@echo make migrate-check      list files affected by the pinned mygo, write nothing
	@echo make migrate-apply      the same with -write, after you read the migration notes
	@echo make upgrade-mygo       go get $(MYGO_MOD)@latest + tidy, library only
	@echo make check              build + test + fmt-check + gen-check + vet, the gate before a commit
	@echo make upgrade            upgrade-mygo + check; migrate steps are manual, see above
	@echo make version            show which $(MYGO_MOD) this module resolves to

build:
	go build ./...

test:
	go test ./...

vet:
	$(MYGO) vet .

# gofmt 的目录白名单同样是为了 tmp/：但 build/test 反过来用 ./...，因为它们宁可多编
# 也不愿漏掉一个新增的顶层包。两者的分工记在这：一次性 .go 草稿写进 .tmp/（Go 与
# filepath.Walk 都跳过点开头目录，archtest 的 walk 也跳），不要写进 tmp/——那里躺着
# 提交说明草稿与冒烟 exe，没带 go.mod 的 .go 草稿会被 ./... 当成包吞进编译范围，闸门
# 红得与库无关。这一轮就栽在 tmp/dgchk2/registry_gen.go 的 undefined: comp 上。
# 补上两条曾经算错过的账：`components` 早就不存在了，gofmt 遇到点不到的目录会退 2，
# 于是 `make fmt` 一直在报错退出——只因为没人把它接进 check，所以红了也没人看见；
# `appkit` 与 `smithchart` 则根本没列进来，漏了不会静默出错，但确实一直没人格式化它们。
# 新写一个顶层包就把目录名补进 GODIRS；格式本身的守卫现在由 fmt-check 兑现，
# 它跑的是 internal/archtest 的 TestGoFormat——那个按目录全扫，不依赖这张表。
fmt:
	gofmt -w $(GODIRS)

# 只读的格式守卫。不在这里 exec gofmt -l 再判输出是否为空，而是走测试：
# 同一条命令在 cmd.exe 下与 sh 下写法不同（本仓的 make 到底用哪个 shell 取决于 PATH
# 里有没有 sh.exe），写成 Go 测试就没有这个分叉，宿主侧没有 make 也跑得到。
fmt-check:
	go test ./internal/archtest/ -run TestGoFormat -count=1

demo:
	go run ./examples/demo

# examples/demo/{catalog.txt,registry_gen.go} 与 docs/api 三份是 tools/demogen 扫源码
# 生成的：改了组件签名或加了导出件就必须重生成，否则宿主照旧文档写代码，撞到的是
# 一个不存在的参数名。demogen 按目录全扫，泛型件也进 catalog 与 docs/api（签名带着
# 类型参数那一段），但进不了 comps——Go 里 `data.TreeGrid` 不带实例化就不是一个值，
# 反射拿不到它；它们另记在 registry_gen.go 的 generics 里，写了手写示例的才有卡片。
gen:
	go run ./tools/demogen -catalog examples/demo/catalog.txt -registry examples/demo/registry_gen.go -api docs/api

# 漂移守卫：重生成之后工作区还得是干净的，红就说明「源码变了、生成物没跟上」。
# 注意它按目录全扫，别人在飞未提交的包也会被带进来，报红先认 diff 是谁的再决定提不提。
# 这条会让工作区变脏（先写后比），不想动树就单跑 `make gen` 自己看 diff。
gen-check: gen
	git diff --quiet -- examples/demo docs/api

# 升级原生的三步。0.x 的次版本 bump（0.2 -> 0.3）按破坏性变更对待：先读原生模块里的
# docs/ui/migration.md，再决定要不要落地。migrate-ui 默认只列文件，人工确认过再 -write；
# 它不会替你处理 persistent identity、c.Key 与派生绑定值，那三处要人看。
#
# 两个目标都按包逐目录展开，不整树跑：migrate-ui 只接一个目录参数，跳过的目录写死了
# .git/node_modules/vendor/build/.mygo，不认识本库的 .tmp/ 与 tmp/（那边是本仓自产的一次性
# 工具、巡检输出与几份带自己 go.mod 的库副本，历史上还放过别的库的浅克隆），整树跑会被带
# 崩。逐目录也正好对上 gofmt 那份 GODIRS；根包只有 doc.go，没有 UI 代码，不在此列。
migrate-check: $(addprefix mcheck-,$(GODIRS))

mcheck-%:
	@$(MYGO) migrate-ui $*

migrate-apply: $(addprefix mapply-,$(GODIRS))

mapply-%:
	@$(MYGO) migrate-ui -write $*

upgrade-mygo:
	@echo Upgrading $(MYGO_MOD) to latest...
	go get $(MYGO_MOD)@latest
	go mod tidy

# 提交前的闸门。库这边不需要 CGO：全仓没有 import "C"，MyGo 在 Windows 上走 purego；
# 宿主 Makefile 里那句 export CGO_ENABLED := 1 是为 sherpa 的 DLL，不适用于本文件。
#
# vet 曾经被放在闸门外：beta 期它按「装配期读窗口值与信号 Get」报到近百条，闸门开箱即红
# 就没人当真跑它。那批报的是真事——视图体只跑一次，在那里读 c.Theme()/sig.Get() 是把值读死，
# 之后主题或信号再变也没有人回来重读。逐包改成 ui.Untrack/Peek（值由宿主在别处重画带来）
# 或 ui.Dynamic/Effect（跟着信号重画）之后，全仓归零，于是接回 check 钉住；再有人写回那套
# 读法，这里当场红。剩下那 5 条「同一构建轮里的返回形状」随 navigation/components/examples
# 的迁移一并消失（TabsResult 不再背着元素的字段），不用再想办法让工具认。
#
# 和 gen-check 一样按目录全扫，别人在飞未提交的包也会被带进来；红了先认是不是自己那份。
check: build test fmt-check gen-check vet

# 版本漂移的最后一步。app 与库的 go.mod 各自 require $(MYGO_MOD)，宿主又直接 import ui，
# 所以 MVS 取高者：只升一侧不会报错，会静默按高版本编库、按低版本的期望编宿主。
# 升完在库和每个宿主各跑一次 `make version`，三个数必须相同。
#
# upgrade 不串 migrate-check：migrate-ui 的输出本来就要人逐文件看过才敢 -write，把它编进
# 自动链只会让下一步在它的退出码上卡住（见上面那条 .tmp 坑）。正确的走法是手动分四步：
# make upgrade-mygo -> make check（看它编译得过吗）-> 清掉草稿后 make migrate-check，
# 读过清单再 make migrate-apply -> make check。check 红不代表升不了，只代表得先过 migrate。
upgrade: upgrade-mygo check
	@echo Library is on:
	go list -m $(MYGO_MOD)
	@echo Now run make upgrade-mygo in each host repo, NOT make upgrade -
	@echo the latter also runs upgrade-lib, which does go get $(LIB)@latest and
	@echo retires the ../iotgo-mygo replace, so local library work stops being used.

version:
	go list -m $(MYGO_MOD)
