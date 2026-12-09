# account

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `APIKeys(keys *[]APIKey; o APIKeysOptions) ui.Element`

APIKeys copies and revokes masked keys; cue Pop, Delete.

### `Accessibility(value *A11y; o AccessibilityOptions) ui.Element`

Accessibility sets motion, contrast, and text size; cue Toggle.

### `AccountMenu(name string; email string; items []MenuItem; chosen *string; o AccountMenuOptions) ui.Element`

AccountMenu is an avatar menu with sign out; cue Open.

### `Appearance(mode *ThemeMode; density *Density; o AppearanceOptions) ui.Element`

Appearance picks theme and density; cue Select.

### `AuditLog(events []AuditEvent; o AuditLogOptions) ui.Element`

AuditLog lists account events on a timeline.

### `AvatarEditor(image *ui.ImageSource; change *bool; o AvatarEditorOptions) ui.Element`

AvatarEditor changes or removes an avatar; cue Pop.

### `BackupCodes(codes []string; copied *int; o BackupCodesOptions) ui.Element`

BackupCodes copies recovery codes; cue Pop.

### `ChangeEmail(email *string; o ChangeEmailOptions) ui.Element`

ChangeEmail verifies a new email; cue Send.

### `ChangePassword(value *PasswordChange; o ChangePasswordOptions) ui.Element`

ChangePassword changes the current password; cue Success.

### `ConnectedApps(apps *[]App; o ConnectedAppsOptions) ui.Element`

ConnectedApps disconnects apps; cue Close.

### `DangerZone(account string; action *string; o DangerZoneOptions) ui.Element`

DangerZone transfers or deletes an account; cue Warning, Delete.

### `DataExport(status *ui.Signal[ExportStatus]; progress float64; o DataExportOptions) ui.Element`

DataExport requests an export with status; cue Success.

### `DevicesList(devices *[]Device; o DevicesListOptions) ui.Element`

DevicesList removes devices; cue Delete.

### `ForgotPassword(email *string; o ForgotPasswordOptions) ui.Element`

ForgotPassword sends a recovery link; cue Send.

### `InvoiceList(invoices []Invoice; downloaded *string; o InvoiceListOptions) ui.Element`

InvoiceList downloads invoices; cue Tap.

### `LanguagePrefs(languages []string; lang *string; regions []string; region *string; o LanguagePrefsOptions) ui.Element`

LanguagePrefs picks language and region; cue Open, Select.

### `Lockout(from time.Time; until time.Time; o LockoutOptions) ui.Element`

Lockout counts down a sign-in lock from from to until.

### `MagicLink(email string; resent *int; o MagicLinkOptions) ui.Element`

MagicLink shows check-email state with resend; cue Send.

### `NotifyPrefs(topics *[]Topic; o NotifyPrefsOptions) ui.Element`

NotifyPrefs toggles email, push, and SMS by topic; cue Toggle.

### `Onboarding(steps *[]Step; o OnboardingOptions) ui.Element`

Onboarding is a getting-started checklist; cue Toggle.

### `OrgSwitcher(orgs []Org; current *string; o OrgSwitcherOptions) ui.Element`

OrgSwitcher switches organizations; cue Open, Select.

### `Passkey(added *bool; o PasskeyOptions) ui.Element`

Passkey adds a passkey; cue Success.

### `PaymentMethods(cards []Card; chosen *string; o PaymentMethodsOptions) ui.Element`

PaymentMethods picks the default card; cue Select.

### `PendingInvites(invites *[]Invite; o PendingInvitesOptions) ui.Element`

PendingInvites resends and revokes invites; cue Send, Delete.

### `PlanCard(plan Plan; current *ui.Signal[bool]; change *bool; o PlanCardOptions) ui.Element`

PlanCard shows the current plan with change; cue Tap.

### `Privacy(settings *[]Setting; o PrivacyOptions) ui.Element`

Privacy toggles privacy settings; cue Toggle.

### `ProfileSettings(profile *Profile; o ProfileSettingsOptions) ui.Element`

ProfileSettings saves name, handle, and bio; cue Success.

### `Providers(providers []string; chosen *string; o ProvidersOptions) ui.Element`

Providers chooses a sign-in provider; cue Tap.

### `ResetPassword(value *ResetValue; o ResetPasswordOptions) ui.Element`

ResetPassword resets with strength and confirmation; cue Success.

### `RoleSelect(label string; roles []Role; chosen *string) ui.Element`

RoleSelect picks a role with its description; cue Select.

### `SecurityScore(score int; steps []SecurityStep; o SecurityScoreOptions) ui.Element`

SecurityScore shows a score ring with steps.

### `Sessions(sessions *[]Session; o SessionsOptions) ui.Element`

Sessions signs out other sessions; cue Close.

### `SignIn(value *Credentials; providers []string; action *string; o SignInOptions) ui.Element`

SignIn signs in with providers and forgot; cue Tap, Error.

### `SignOut(name string; o SignOutOptions) ui.Element`

SignOut shows the signed-out state with sign in; cue Tap.

### `SignUp(value *SignUpValue; o SignUpOptions) ui.Element`

SignUp registers with terms; cue Success.

### `TeamMembers(members *[]Member; o TeamMembersOptions) ui.Element`

TeamMembers lists members with roles and remove; cue Delete.

### `TwoFactor(code *string; resent *int; verified *bool; o TwoFactorOptions) ui.Element`

TwoFactor verifies six digits with resend; cue Success.

### `Usage(resources []Resource; o UsageOptions) ui.Element`

Usage shows usage meters by resource.

### `VerifyBanner(email string; resent *int; o VerifyBannerOptions) ui.Element`

VerifyBanner asks to verify an email with resend; cue Send.

### `Welcome(slides []Slide; page *int; o WelcomeOptions) ui.Element`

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

### `type SignInOptions { Title, Subtitle, Email, Password, Forgot, Submit, Or, Continue string; Error string; ErrorLive *string; ErrorSignal *ui.Signal[string] }`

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

