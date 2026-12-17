# software

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 函数

### `ArtifactsFor(rel Release) []Artifact`

ArtifactsFor returns the files of a release worth offering, in the order the

### `Fetch(rawURL string; dst string; onProgress func(done total int64)) error`

Fetch writes the file at rawURL to dst, saying how far it has got. The whole

### `FormatBytes(n int64) string`

FormatBytes says a package's size the way a person reads one off a download

### `InstallPackage(path string) error`

InstallPackage hands a landed package to this machine.

### `Installable(kind string; name string) bool`

Installable answers whether this machine can be asked to run an artifact. Two

### `LocalTarget() string`

LocalTarget is this machine the way the release service names it, which is

### `New(o Options) *Shelf`

New takes the shelf's world in. It is not a ui.Element factory, so it does not

### `NewPortal(o PortalOptions) *Portal`

NewPortal wraps a host's session as the shelf's reader. A Portal built without

### `NotesOverflow(notes string; lines int; runes int) bool`

NotesOverflow says whether release notes need more room than the block the

### `Origin(raw string) string`

Origin is the "https://host" part of an address, and "" for anything that is

### `ParseApps(raw json.RawMessage) []App, int64, error`

ParseApps reads the service's answer about which applications it hosts, and

### `ParseCatalog(raw json.RawMessage) Catalog, error`

ParseCatalog reads one page of releases.

### `SafeName(name string) string`

SafeName is an artifact's name as a file this app is willing to write: the

### `TargetsFor(apps []App; appCode string) []string`

TargetsFor is the platform list one filter drop-down should hold: the

### `VerifySHA256(path string; want string) error`

VerifySHA256 checks a downloaded file against the digest the service

## 类型

### `type App { Name string; IsDefault bool; Gated bool (Gated is the service's own say-so about whether its packages need a); Targets []string; DownloadTotal int64 (DownloadTotal spans every version and platform of this application, so); TargetTotals map[string]int64 }`

### `type Artifact { ID uint; Kind string; Name string; Size int64; SHA256 string; FromVersion string; URL string (URL is empty for an artifact the service guards, which is how the shelf); Gated bool }`

### `type Catalog { Releases []Release; Total int64; Page int; PageSize int }`

### `type Cloud { interface{} }`

### `type InstallError { Path string; Command string; Err error }`

### `type Options { Cloud Cloud (Cloud may be nil - a shelf built before the host has a session is allowed); Service string (Service is the release service's own origin, "https://host" and nothing); PackagesDir func() string (PackagesDir is where a taken package is written. It is the host's because); CacheDir func() string (CacheDir is where the shelf keeps the last answer it read, so the next run); Post func(fn func()) (Post runs fn on the main thread. Every write to the shelf's fields happens); Words Words (Words are the page's strings; unset ones fall back to English.); FormatCount func( int64) string (FormatCount renders a download figure. Left nil, the shelf prints the); Logf func(format string, args ...any) (Logf routes the reads that cost part of the page but not the page - a); Launch func(path string) error (Launch hands a landed package to the operating system, which is what runs); Reveal func(path string) }`

### `type Portal { o PortalOptions }`

### `type PortalOptions { BaseURL func() string (BaseURL answers with the release service's own origin, "https://host" and); LoggedIn func() bool (LoggedIn says whether there is a session to send. The shelf needs the truth); Token func() string (Token returns the current bearer token, or "" when there is none.); HTTP *http.Client (HTTP is the client the calls go out on. Unset gets a thirty second one:) }`

### `type Release { ID uint; App string; Target string; Version string; Notes string; Channel string; BuiltAt string; IsCurrent bool; DownloadCount int64; Artifacts []Artifact }`

### `type Shelf { o Options; w Words; rev *ui.Signal[int] (rev is the rebuild signal: every field below is read while the page is); open *ui.Signal[bool] (open keeps the platform picker's popup open across a rebuild. It lives here); apps []App; releases []Release; siteTotal int64; total int64; partial bool; loading bool; busy uint (busy is the artifact id being taken, zero when nothing is: one package at a); done, size int64; err, msg string (err and msg are the last thing worth saying about the last round trip; the); readAt time.Time (readAt is when what is on screen was read: the service's own answer when one); cached *shelfCache (cached is the file read off disk, kept for the window's life so turning the); app, target string (app and target are the two filters, held as the service spells them or as); targetIsDefault bool (targetIsDefault says the platform filter is still the shelf's own opening choice); notes map[uint]bool (notes remembers which release notes were opened; files, which packages this); files map[uint]string; aside float32 (aside is the application column's width, read and written by the split.); listScroll, detailScroll *ui.ScrollState (The two scroll positions, so re-reading the stream does not throw the) }`

### `type Words { WindowTitle string (WindowTitle names the shelf window; the host reads it for); PlatformSoftware string (The column headings and the two filter words.); AllApplications string; AllPlatforms string; ThisMachine string; ThisMachineAt string; Loading string (What the page says while it has nothing to show, and why.); EmptyTitle string; EmptyFilter string; EmptyNone string; LastRead string (LastRead is when the shelf on screen was read, which the page says because a); PartialRead string (The counts are the service's, so the page states them with its own words); InAll string; DownloadsN string; DownloadsOf string; Built string; ShowNote string (The notes fold: two presses, two words, so a screen reader hears what the); CollapseNote string; SignInHint string (Sign-in, said twice: once as a hint in the toolbar, once as the refusal a); NeedsSignIn string; SignInFirst string; Download string (The two presses and where they leave the file.); Install string; Refresh string; PackageFolder string; ShowInFolder string; SavedTo string; ProgressOf string; Started string; InstallHint string; NothingTaken string; NotTakeable string; NotReady string; Current string (The current release and this machine's platform, as badges.); ThisMachineBadge string; KindInstaller string (The kinds, spelled out because the service's kinds are its own words and); KindArchive string; KindDelta string; KindSums string; KindScript string; KindManifest string; KindFile string }`

## 常量

### `KindArchive `

### `KindDelta `

### `KindInstaller `

### `KindManifest `

### `KindScript `

### `KindSums `

