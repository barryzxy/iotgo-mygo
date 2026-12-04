# packager

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `DefaultTargets() []Target`

DefaultTargets are the desktop platforms hosts usually ship.

## 类型

### `type Config { Pkg string (Pkg is the package to build, e.g. "./cmd/app".); Bin string (Bin is the output base name, e.g. "iotgo-serial".); OutDir string (OutDir holds artifacts; "build" when empty.); Version, Commit, Date string (Version, Commit and Date are stamped through -ldflags -X.); Targets []Target (Targets empty means DefaultTargets.); Var string (Var is the ldflags symbol for Version; "main.Version" when empty.); Tags []string (Tags are build tags, Extra adds raw -ldflags entries.); Extra []string }`

### `type Job { Target Target; Path string; Args []string; Env []string }`

### `type Target { OS, Arch string }`

