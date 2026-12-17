# software

平台软件货架：把发布服务（upgrade 服务）上挂着的应用与版本列成左右两栏，取回它们的
安装包，并在本机把它装起来。原本住在 `tmai-iotgo-modbus` 的同一页，上收到库供六个宿主
共用，因此**库里不碰窗口、不碰凭据、不碰文案**——那三样一律由宿主注入。

## 公开面

```go
sw := software.New(software.Options{
    Cloud:       software.NewPortal(software.PortalOptions{...}), // 谁去问服务
    Service:     software.Origin(updateURL),                      // 只信这个源
    PackagesDir: func() string { return xdgPackagesDir() },        // 包落在哪儿
    Post:        app.post,                                         // 回主线程
    Words:       software.Words{Download: T("Download"), ...},     // 界面文案
})
```

- 绘制：`(*Shelf).Page()`，放在宿主自己的 `ui.Column(...).Grow(1)` 里；开窗、标题、
  主题、toast 都归宿主（本包定在第 5 层，够不到 `shell`）。
- 取包与装包：`(*Shelf).Take(appCode, art, install)`——`install` 为假只落包，为真落完
  再交给 `Launch`（不传 `Launch` 时就是 `InstallPackage`）。
- 测试与接线要读的：`Loading()` / `Releases()` / `Held(id)`，以及纯函数
  `ParseApps` / `ParseCatalog` / `SafeName` / `Fetch` / `VerifySHA256` / `Origin` /
  `FormatBytes` / `NotesOverflow` / `LocalTarget` / `TargetsFor` / `Installable`。

## 先按本机筛一档

开口时平台筛选先落在 `LocalTarget()`（`"linux-amd64"` 这种服务用的写法）上，那一档
没有发布再自己放宽成全部平台——货架上满是别的系统的安装包，等于让人自己找。
`TargetsFor` 决定下拉里出现哪几档，`Installable` 决定这一行要不要摆「安装」。

## Linux 上的「安装」

**不把包丢给桌面。** `mygo.Shell.OpenPath` 在 Linux 是「查这个 MIME 的默认程序并启动
它」，而 `application/x-debian-package` 在没装软件中心、或软件中心被关掉的机器上根本
没有主人，桌面回的是「没有应用程序注册为处理此文件」——这句话里没有包管理器，因为
从来没问过包管理器。实测一台 WSL Ubuntu 24.04：`gio mime application/x-debian-package`
就回 `No default applications`。

所以 `InstallPackage` 自己把三步定完：

1. **这台机器装包认哪个家族**：读 `/etc/os-release` 的 `ID`/`ID_LIKE`，认不出再看盘上
   有没有 `dpkg`/`rpm`/`apk`（`local.go`）。判不出家族就不摆安装按钮，只给下载——
   少一颗按钮比一次注定失败的调用诚实。
2. **该家族用哪个前端**：按 `exec.LookPath` 现挑真装着的（`apt`→`apt-get`→`dpkg`，
   `dnf`→`yum`→`zypper`→`rpm`，`apk`），前端排在低层工具之前，低层工具用来应付没有前端的
   容器。`pacman` 故意不在表里：货架上的 `PKGBUILD` 不是包，`makepkg` 才打得成包。
3. **怎么拿到 root**：`pkexec`（桌面弹 polkit，不需要终端）优先，其次 `sudo`/`doas`，
   后两者只在**有终端可答**时才用——从启动器拉起的进程没有终端，`sudo` 只会甩一句
   "a terminal is required to read the password" 就退。真起不来就返回 `InstallError`，
   里面带着能抄进终端的那句（模板是 `Words.InstallHint`，宿主记得补译）。

子进程是「启动后就不管」的：提权与补依赖都属于桌面，不该让货架看起来卡住。没有终端时
deb 家族额外挂上 `DEBIAN_FRONTEND=noninteractive`，免得 apt 在一个没人应答的对话框上
停住——`--yes` 只管 apt 自己的确认，换过配置文件的包要问的是 dpkg。

## 发布侧的三条约定

货架只是把服务上有的东西列出来，所以**发什么比怎么显示更要紧**：

- **Linux 包不要在 Windows 上打**。`mygo build` 定包里二进制的模式时读的是磁盘上那份文件的
  权限位（beta.13 `cmd/mygo/deb.go`：`info.Mode()&0o111` 为真才写 0755），而 Windows 的
  文件系统根本没有可执行位——于是打出来的 `.deb` 里 `/opt/<slug>/<slug>` 是 0644、归档里是
  0666，装得上、点不动，桌面只回一句 `Permission denied`（实测：给解出来的文件补上 `+x`
  就能跑到应用自己那句 GTK 提示）。Linux 的包要在 Linux 上构建（WSL、CI 的 ubuntu 运行器都算），
  或者在构建后用能改模式的方式重打一次。
- `mygo build` 的 `linux.formats` 默认 `deb`、`rpm`、`pkgbuild` 三件全出，同一次
  `linux-amd64` 于是挂着两行都叫「安装包」的文件——`Installable` 现在会把不相干的那行
  收成只有下载，但只发自己真测过的格式更省事（`linux: { formats: ["deb"] }`）。
- `.deb`/`.rpm` 把应用装进 `/opt/<slug>`，装完就冻在那儿：apt 没有你的源，应用自更新
  也不会走。想让应用在 Linux 上自我更新，发带 `install.sh` 的归档（装到
  `~/.local/<slug>.app`，可自我更新）；要让人用系统包管理器升级，才发 deb/rpm。

## 包落在哪儿

`PackagesDir` 由宿主给（库不引 xdg 依赖，也不管应用把文件放哪儿），本包只在那个数不存在
时按 0755 建目录、按系统默认权限（umask 022 下 0644）写包。注意 Ubuntu 默认把家目录设成
0750，直接 `apt install ./xxx.deb` 会补一句 `_apt` 读不到文件、已提权下载的通知
（`N:`，不是错误）。货架自己调 apt/apt-get 时带 `-o APT::Sandbox::User=root`，把这次回退写明，
那句通知就不再出现；`InstallError` 给人粘贴的命令也带着这个选项。

另一句 `GDBus.Error:...packagekit.service is masked` 来自系统的
`/etc/apt/apt.conf.d/20packagekit` 钩子（带 `|| true`，不影响安装结果），库不去清空
`DPkg::Post-Invoke`——那会连带清掉别的包注册的钩子。货架无终端启动 apt 时输出本就丢弃，看不到它；
在终端手敲 apt 想去掉，需要在那台机器上 `sudo systemctl unmask packagekit`。

`CacheDir` 可选，给了才会把读过的一页留到下次（`shelf-cache.json`，换服务地址即作废，同一
天才算数），让下次开窗先有脸。`Logf` 只用来记失败的取数与装包，库自己不写日志文件。
