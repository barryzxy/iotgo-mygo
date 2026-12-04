# account

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `APIKeys(c *ui.Context, keys *[]APIKey; o APIKeysOptions)`

APIKeys copies and revokes masked keys; cue Pop, Delete.

### `Accessibility(c *ui.Context, value *A11y; o AccessibilityOptions)`

Accessibility sets motion, contrast, and text size; cue Toggle.

### `AccountMenu(c *ui.Context, name string; email string; items []MenuItem; chosen *string; o AccountMenuOptions)`

AccountMenu is an avatar menu with sign out; cue Open.

### `Appearance(c *ui.Context, mode *ThemeMode; density *Density; o AppearanceOptions)`

Appearance picks theme and density; cue Select.

### `AuditLog(c *ui.Context, events []AuditEvent; o AuditLogOptions)`

AuditLog lists account events on a timeline.

### `AvatarEditor(c *ui.Context, image *ui.ImageSource; change *bool; o AvatarEditorOptions)`

AvatarEditor changes or removes an avatar; cue Pop.

### `BackupCodes(c *ui.Context, codes []string; copied *int; o BackupCodesOptions)`

BackupCodes copies recovery codes; cue Pop.

### `ChangeEmail(c *ui.Context, email *string; o ChangeEmailOptions)`

ChangeEmail verifies a new email; cue Send.

### `ChangePassword(c *ui.Context, value *PasswordChange; o ChangePasswordOptions)`

ChangePassword changes the current password; cue Success.

### `ConnectedApps(c *ui.Context, apps *[]App; o ConnectedAppsOptions)`

ConnectedApps disconnects apps; cue Close.

### `DangerZone(c *ui.Context, account string; action *string; o DangerZoneOptions)`

DangerZone transfers or deletes an account; cue Warning, Delete.

### `DataExport(c *ui.Context, status *ExportStatus; progress float64; o DataExportOptions)`

DataExport requests an export with status; cue Success.

### `DevicesList(c *ui.Context, devices *[]Device; o DevicesListOptions)`

DevicesList removes devices; cue Delete.

### `ForgotPassword(c *ui.Context, email *string; o ForgotPasswordOptions)`

ForgotPassword sends a recovery link; cue Send.

### `InvoiceList(c *ui.Context, invoices []Invoice; downloaded *string; o InvoiceListOptions)`

InvoiceList downloads invoices; cue Tap.

### `LanguagePrefs(c *ui.Context, languages []string; lang *string; regions []string; region *string; o LanguagePrefsOptions)`

LanguagePrefs picks language and region; cue Open, Select.

### `Lockout(c *ui.Context, from time.Time; until time.Time; o LockoutOptions)`

Lockout counts down a sign-in lock from from to until.

### `MagicLink(c *ui.Context, email string; resent *int; o MagicLinkOptions)`

MagicLink shows check-email state with resend; cue Send.

### `NotifyPrefs(c *ui.Context, topics *[]Topic; o NotifyPrefsOptions)`

NotifyPrefs toggles email, push, and SMS by topic; cue Toggle.

### `Onboarding(c *ui.Context, steps *[]Step; o OnboardingOptions)`

Onboarding is a getting-started checklist; cue Toggle.

### `OrgSwitcher(c *ui.Context, orgs []Org; current *string; o OrgSwitcherOptions)`

OrgSwitcher switches organizations; cue Open, Select.

### `Passkey(c *ui.Context, added *bool; o PasskeyOptions)`

Passkey adds a passkey; cue Success.

### `PaymentMethods(c *ui.Context, cards []Card; chosen *string; o PaymentMethodsOptions)`

PaymentMethods picks the default card; cue Select.

### `PendingInvites(c *ui.Context, invites *[]Invite; o PendingInvitesOptions)`

PendingInvites resends and revokes invites; cue Send, Delete.

### `PlanCard(c *ui.Context, plan Plan; current bool; change *bool; o PlanCardOptions)`

PlanCard shows the current plan with change; cue Tap.

### `Privacy(c *ui.Context, settings *[]Setting; o PrivacyOptions)`

Privacy toggles privacy settings; cue Toggle.

### `ProfileSettings(c *ui.Context, profile *Profile; o ProfileSettingsOptions)`

ProfileSettings saves name, handle, and bio; cue Success.

### `Providers(c *ui.Context, providers []string; chosen *string; o ProvidersOptions)`

Providers chooses a sign-in provider; cue Tap.

### `ResetPassword(c *ui.Context, value *ResetValue; o ResetPasswordOptions)`

ResetPassword resets with strength and confirmation; cue Success.

### `RoleSelect(c *ui.Context, label string; roles []Role; chosen *string)`

RoleSelect picks a role with its description; cue Select.

### `SecurityScore(c *ui.Context, score int; steps []SecurityStep; o SecurityScoreOptions)`

SecurityScore shows a score ring with steps.

### `Sessions(c *ui.Context, sessions *[]Session; o SessionsOptions)`

Sessions signs out other sessions; cue Close.

### `SignIn(c *ui.Context, value *Credentials; providers []string; action *string; o SignInOptions)`

SignIn signs in with providers and forgot; cue Tap, Error.

### `SignOut(c *ui.Context, name string; o SignOutOptions)`

SignOut shows the signed-out state with sign in; cue Tap.

### `SignUp(c *ui.Context, value *SignUpValue; o SignUpOptions)`

SignUp registers with terms; cue Success.

### `TeamMembers(c *ui.Context, members *[]Member; o TeamMembersOptions)`

TeamMembers lists members with roles and remove; cue Delete.

### `TwoFactor(c *ui.Context, code *string; resent *int; verified *bool; o TwoFactorOptions)`

TwoFactor verifies six digits with resend; cue Success.

### `Usage(c *ui.Context, resources []Resource; o UsageOptions)`

Usage shows usage meters by resource.

### `VerifyBanner(c *ui.Context, email string; resent *int; o VerifyBannerOptions)`

VerifyBanner asks to verify an email with resend; cue Send.

### `Welcome(c *ui.Context, slides []Slide; page *int; o WelcomeOptions)`

Welcome steps through slides, then shows done; cue Tap.

## 类型

### `type A11y { ReduceMotion, HighContrast bool; TextSize int }`

### `type APIKey { ID, Name, Prefix, Secret, Created string; Revoked bool }`

### `type APIKeysOptions { Title, Copy, Copied, Revoke, Revoked, Label string }`

### `type AccessibilityOptions { Title, Motion, MotionNote, Contrast, ContrastNote, Text, Size, Glyph, Sample string }`

### `type AccountMenuOptions { Label, SignOut string }`

### `type App { ID, Name, Access, Since, Icon string }`

### `type AppearanceOptions { Title, Theme, Light, Dark, System, Density, Compact, Comfortable, Spacious string }`

### `type AuditEvent { ID, Actor, Action, Time string; Kind AuditKind }`

### `type AuditKind { int }`

### `type AuditLogOptions { Title, Empty string }`

### `type AvatarEditorOptions { Title, Hint, Change, Remove string }`

### `type BackupCodesOptions { Title, Subtitle, Copied string }`

### `type Card { ID, Brand, Last4, Expiry string }`

### `type ChangeEmailOptions { Title, Current, Email, Verify, Sent string }`

### `type ChangePasswordOptions { Title, Current, New, Submit, Long, Different, Changed string }`

### `type ConnectedAppsOptions { Title, Disconnect, Empty, Label string }`

### `type Credentials { Email, Password string }`

### `type DangerZoneOptions { Title, Transfer, TransferNote, TransferAction string; Delete, DeleteNote, DeleteAction, Confirm string; Forever, Cancel, Label string }`

### `type DataExportOptions { Title, Note, Request, Preparing, Ready, Download, URL string }`

### `type Density { int }`

### `type Device { ID, Name, Last, Icon string }`

### `type DevicesListOptions { Title, Remove, Empty, Seen, Label string }`

### `type ExportStatus { int }`

### `type ForgotPasswordOptions { Title, Subtitle, Email, Send, Sent string }`

### `type Invite { ID, Email, Role, Sent string; Resent bool }`

### `type Invoice { ID, Number, Date, Amount, URL string; Paid bool }`

### `type InvoiceListOptions { Title, Download, Paid, Due, Label string }`

### `type LanguagePrefsOptions { Title, Language, Region, Note string }`

### `type LockoutOptions { Title, Note, Wait, Ready string }`

### `type MagicLinkOptions { Title, Message, Resend, Again string }`

### `type Member { ID, Name, Email, Role string; Owner bool }`

### `type MenuItem { ID, Label, Icon string }`

### `type NotifyPrefsOptions { Title, Email, Push, SMS, Label string }`

### `type OnboardingOptions { Title, Count, Finished string }`

### `type Org { ID, Name, Plan string; Logo ui.ImageSource }`

### `type OrgSwitcherOptions { Label, Title string }`

### `type PasskeyOptions { Title, Description, Add, Added string }`

### `type PasswordChange { Current, New string }`

### `type PaymentMethodsOptions { Title, Ending, Expires, Default, Label string }`

### `type PendingInvitesOptions { Title, Resend, Resent, Revoke, Empty, Label string }`

### `type Plan { Name, Price, Period, Note string; Features []string }`

### `type PlanCardOptions { Current, Change string }`

### `type PrivacyOptions { Title string }`

### `type Profile { Name, Handle, Bio string }`

### `type ProfileSettingsOptions { Title, Name, Handle, Bio, Save, Saved, Count string; Limit int }`

### `type ProvidersOptions { Continue string }`

### `type ResetPasswordOptions { Title, Subtitle, Password, Confirm, Submit, Weak, Strong, Mismatch string }`

### `type ResetValue { Password, Confirm string }`

### `type Resource { Name, Unit, Icon string; Used, Limit float64 }`

### `type Role { Name, Description, Icon string }`

### `type SecurityScoreOptions { Label, Out, Strong, Fair, Weak, Done string }`

### `type SecurityStep { Title string; Done bool }`

### `type Session { ID, Device, Location, Last, Icon string; Current bool }`

### `type SessionsOptions { Title, SignOut, Current, Empty, Label string }`

### `type Setting { ID, Title, Detail, Icon string; On bool }`

### `type SignInOptions { Title, Subtitle, Email, Password, Forgot, Submit, Or, Continue string; Error string }`

### `type SignOutOptions { Title, Farewell, SignIn string }`

### `type SignUpOptions { Title, Subtitle, Name, Email, Password, Rule, Terms, Submit string }`

### `type SignUpValue { Name, Email, Password string; Terms bool }`

### `type Slide { Icon, Title, Text string }`

### `type Step { ID, Title, Detail string; Done bool }`

### `type TeamMembersOptions { Title, Remove, Empty, Label string }`

### `type ThemeMode { int }`

### `type Topic { ID, Name, Detail string; Email, Push, SMS bool }`

### `type TwoFactorOptions { Title, Subtitle, Code, Resend, Verify, Verified string }`

### `type UsageOptions { Title, Format, Over string }`

### `type VerifyBannerOptions { Message, Resend, Sent string }`

### `type WelcomeOptions { Next, Start, Skip, Done, DoneNote string }`

## 常量

### `AuditBilling `

### `AuditChange `

### `AuditSecurity `

### `AuditSignIn AuditKind`

### `DensityComfortable `

### `DensityCompact Density`

### `DensitySpacious `

### `ExportIdle ExportStatus`

### `ExportPreparing `

### `ExportReady `

### `ThemeDark `

### `ThemeLight ThemeMode`

### `ThemeSystem `

