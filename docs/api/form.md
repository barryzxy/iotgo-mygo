# form

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `ActionBar(dirty func() bool; o ActionBarOptions; content func()) ui.Element`

ActionBar scrolls content above a Save bar shown when dirty. The flag is read

### `AddressForm(value *input.Address; country *string; countries []string; o AddressFormOptions) ui.Element`

AddressForm edits a country and a street address.

### `AdvancedSearch(fields []string; rules *[]Rule; o AdvancedSearchOptions) ui.Element`

AdvancedSearch edits field, operator and value rules.

### `AutosaveForm(edits *uint64; o AutosaveFormOptions; content func()) ui.Element`

AutosaveForm saves a pause after content bumps *edits.

### `BugReport(value *Bug; severities []string; o BugReportOptions) ui.Element`

BugReport takes title, steps, severity and an attached file.

### `ConditionalField(label string; on *bool; content func()) ui.Element`

ConditionalField shows content under a switch; its height springs.

### `Consent(terms string; agreed *bool; o ConsentOptions) ui.Element`

Consent is a terms check that enables its submit button.

### `ContactForm(value *Contact; o ContactFormOptions) ui.Element`

ContactForm takes name, email and message; Send enables when valid.

### `DirtyBar(dirty func() bool; o DirtyBarOptions) ui.Element`

DirtyBar slides up with Discard and Save while dirty. The flag is read every

### `DynamicFields(fields *[]DynamicField; kinds []string; o DynamicFieldsOptions) ui.Element`

DynamicFields adds and removes fields of chosen kinds.

### `ErrorSummary(errors []feedback.FormError; o ErrorSummaryOptions) ui.Element`

ErrorSummary counts the form's errors; each focuses its field.

### `FeedbackForm(value *Feedback; o FeedbackFormOptions) ui.Element`

FeedbackForm takes stars and a comment; Send enables once rated.

### `Field(label string; content func()) *ui.FieldElement`

Field labels the control content builds; clicking the label focuses or toggles

### `FieldGroup(label string; o FieldGroupOptions; control func()) ui.Element`

FieldGroup labels a control; its error shakes in.

### `Fieldset(legend string; o FieldsetOptions; content func()) ui.Element`

Fieldset frames fields under a legend; it fades in.

### `FileField(label string; path *string; o FileFieldOptions) ui.Element`

FileField takes a dropped file; browse opens the caller's picker.

### `FilterPanel(facets []Facet; selected *[]Filter; o FilterPanelOptions) ui.Element`

FilterPanel checks facet options with counts and clears them.

### `Form(content func()) ui.Element`

Form lays its Fields macOS-style: labels in one right-aligned column beside

### `FormCard(title string; o FormCardOptions; content func()) ui.Element`

FormCard holds titled fields on a card; it rises in.

### `FormResult(outcome Outcome; o FormResultOptions; content func()) ui.Element`

FormResult swaps the form for a success or error panel.

### `FormRow(fields []func()) ui.Element`

FormRow sets fields side by side, stacking them when narrow.

### `FormSection(title string; o FormSectionOptions; content func()) ui.Element`

FormSection groups fields under a title; it fades in.

### `HelpPopover(label string; help string) ui.Element`

HelpPopover is a "?" button opening help in a popover.

### `ImageField(label string; path *string; preview *ui.Bitmap; o ImageFieldOptions) ui.Element`

ImageField previews the caller's decoded image; pick opens its picker.

### `InlineForm(label string; value *string; o InlineFormOptions) ui.Element`

InlineForm is an input and a submit for non-blank text.

### `InviteForm(emails *[]string; role *string; roles []string; o InviteFormOptions) ui.Element`

InviteForm collects emails as chips and a role to invite.

### `LoginBox(value *Login; o LoginBoxOptions) ui.Element`

LoginBox takes email, password and remember on a card.

### `NewsletterForm(email *string; o NewsletterFormOptions) ui.Element`

NewsletterForm takes an email; on subscribe a thank-you swaps in.

### `NumberRange(label string; low *float64; high *float64; lo float64; hi float64; step float64; o NumberRangeOptions) ui.Element`

NumberRange edits low and high, pushing one to keep order.

### `PaymentForm(value *Payment; o PaymentFormOptions) ui.Element`

PaymentForm takes card, expiry, CVC and name, then pays.

### `ProfileForm(value *Profile; o ProfileFormOptions) ui.Element`

ProfileForm edits name, bio and links beside an avatar.

### `QuestionBlock(prompt string; answer *string; o QuestionBlockOptions) ui.Element`

QuestionBlock asks a prompt with a hint and counted answer.

### `Repeater[T comparable](items *[]T; group func(i int, item *T); o RepeaterOptions) ui.Element`

Repeater adds and removes groups of fields, one per item.

### `RequiredLegend(o RequiredLegendOptions) ui.Element`

RequiredLegend explains the required mark; it fades in.

### `ReviewStep(sections []ReviewSection; edit *int; o ReviewStepOptions) ui.Element`

ReviewStep summarizes sections; Edit sets *edit to that section.

### `ScheduleField(label string; at *time.Time; o ScheduleFieldOptions) ui.Element`

ScheduleField edits the date and the time of one moment.

### `SettingsForm(groups []SettingGroup) ui.Element`

SettingsForm lays out grouped switch and select rows.

### `SettingsPage(category *string; cats []SettingsCategory; o SettingsPageOptions) ui.Element`

SettingsPage is a category rail over searchable rows.

```go
root, panel := form.SettingsPage(&a.category, a.categories, form.SettingsPageOptions{Title: "Device"})
// The item carries its own control: Toggle for a bare switch, otherwise Build.
// A wide control sets Stacked so it drops under the title across the row.
```

### `SettingsSections(cat SettingsCategory) ui.Element`

SettingsSections draws one category's sections on their own: the rows and the

### `ShippingForm(value *Shipping; speeds []Speed; o ShippingFormOptions) ui.Element`

ShippingForm edits an address and picks a delivery speed card.

### `StepHeader(steps []string; current int) ui.Element`

StepHeader numbers steps; connectors fill and the current step pops.

### `Survey(questions []Question; answers *[]int; o SurveyOptions) ui.Element`

Survey asks one question at a time; -1 means unanswered.

### `TypeToConfirm(name string; typed *string; o TypeToConfirmOptions) ui.Element`

TypeToConfirm enables a destructive action once name is typed exactly.

### `Wizard(steps []string; current *int; page func(i int); o WizardOptions) ui.Element`

Wizard pages through steps with Back and Next; pages slide.

## 类型

### `type ActionBarOptions { Save, Cancel string (Save and Cancel are button copy.) }`

### `type AddressFormOptions { Country string (Country labels the select; Address labels the rows.); Address input.AddressFieldOptions }`

### `type AdvancedSearchOptions { Operators []string (Operators default to contains, is, is not and starts with.); FieldLabel, OpLabel, ValueLabel, Remove, Add, Search string (The rest are labels and button copy.) }`

### `type AutosaveFormOptions { Delay time.Duration (Delay is the pause before saving; one second when zero.); Saving, Saved string (Saving and Saved are status copy.); OnSave func() (OnSave runs when the pause ends and the form saves.) }`

### `type Bug { Title, Steps, Severity, Attachment string }`

### `type BugReportOptions { Title, Steps, Severity, Attachment, Send string (Labels and button copy; Attach tunes the file field.); Attach FileFieldOptions }`

### `type ConsentOptions { Submit string (Submit labels the button the check enables.) }`

### `type Contact { Name, Email, Message string }`

### `type ContactFormOptions { Name, Email, Message, Send string (Labels first, then the error messages.); NameError, EmailError, MessageError string }`

### `type DirtyBarOptions { Message, Discard, Save string (Message, Discard and Save are caller copy.); OnSave func() (OnSave and OnDiscard are the host's hands: the bar keeps owning the cue and); OnDiscard func() }`

### `type DynamicField { Kind, Value string }`

### `type DynamicFieldsOptions { Kind, Add, Remove string (Kind labels the type select; Add and Remove label buttons.) }`

### `type ErrorSummaryOptions { Title string (Title formats the error count in.) }`

### `type Facet { Title string; Options []string; Counts []int }`

### `type Feedback { Rating int; Comment string }`

### `type FeedbackFormOptions { Rating, Comment, Send string (Rating, Comment and Send are labels.) }`

### `type FieldGroupOptions { Help, Error string (Help and Error are caller copy; errors mark controls invalid.) }`

### `type FieldsetOptions { Disabled bool (Disabled disables every field inside.) }`

### `type FileFieldOptions { Empty, Browse, Remove string (Empty, Browse and Remove are caller copy.) }`

### `type Filter { Facet, Option string }`

### `type FilterPanelOptions { Clear string (Clear is the clear button's copy.) }`

### `type FormCardOptions { Description, Submit, Cancel string (Description, Submit and Cancel are caller copy.) }`

### `type FormResultOptions { SuccessTitle, SuccessText, Done, ErrorTitle, ErrorText, Retry string (Copy for the success and error panels.) }`

### `type FormSectionOptions { Description string (Description is caller copy under the title.) }`

### `type ImageFieldOptions { Empty, Choose, Replace, Remove string (Empty, Choose, Replace and Remove are caller copy.) }`

### `type InlineFormOptions { Placeholder, Submit string (Placeholder and Submit are caller copy.) }`

### `type InviteFormOptions { Emails, Placeholder, Role, Send, EmailError string (Labels, placeholder, button copy and the bad-address error.) }`

### `type Login { Email, Password string; Remember bool }`

### `type LoginBoxOptions { Email, Password, Remember, Submit string (Email, Password, Remember and Submit are labels.); Error string (Error is the caller's sign-in failure; it shakes in.) }`

### `type NewsletterFormOptions { Label, Placeholder, Subscribe, Done string (Label, Placeholder, Subscribe and Done are caller copy.) }`

### `type NumberRangeOptions { From, To string (From and To name the two inputs.) }`

### `type Outcome { int }`

### `type Payment { Number, Expiry, CVC, Name string }`

### `type PaymentFormOptions { Name, Pay string (Name and Pay are labels; the rest tune card fields.); Card input.CardNumberFieldOptions; Expiry input.ExpiryFieldOptions; CVC input.CVCFieldOptions }`

### `type Profile { Name, Bio string; Links []string; Avatar *ui.Bitmap }`

### `type ProfileFormOptions { Name, Bio, Links, Link, Remove, AddLink, Save, NameError string (Labels, button copy and the name error.) }`

### `type Question { Text string; Options []string }`

### `type QuestionBlockOptions { Hint, Placeholder string (Hint and Placeholder are copy; Max is 280 when zero.); Max int }`

### `type RepeaterOptions { Add, Remove string (Add is button copy; Remove formats the group number in.) }`

### `type RequiredLegendOptions { Text string (Text follows the mark; "Required" when empty.) }`

### `type ReviewSection { Title string; Items []display.KeyValuePair }`

### `type ReviewStepOptions { Edit, EditFor string (Edit is the link text; EditFor formats its accessible name.) }`

### `type Rule { Field, Op, Value string }`

### `type ScheduleFieldOptions { Date, Time string (Date and Time name the two inputs.) }`

### `type Setting { Title, Description string; On *bool; Choice *string; Choices []string; Control func() ui.Element (Control draws its own widget, ahead of On or Choice.); Stacked bool (Stacked puts Control under the text across the row's width, for a control) }`

### `type SettingGroup { Title string; Settings []Setting }`

### `type SettingsCategory { ID, Title, Icon string; Sections []SettingsSection }`

### `type SettingsItem { ID, Title, Description string; Build func(); Toggle *bool (Toggle 绑一个布尔字段，非 nil 时 SettingsPage 自动画裸开关（choice.SwitchOnly），); Stacked bool (Stacked puts the control under the text across the row's width. A wide) }`

### `type SettingsPageOptions { Title string (Title heads the whole page.); SearchLabel string (SearchLabel names the field for readers.); SearchPlaceholder string (SearchPlaceholder is the field's own copy.); ResultsTitle string (ResultsTitle heads matches from every category.); EmptyText string (EmptyText shows when nothing matches.) }`

### `type SettingsSection { ID, Title string; Items []SettingsItem }`

### `type Shipping { Address input.Address; Speed string }`

### `type ShippingFormOptions { Delivery string (Delivery titles the speed cards; Address labels the rows.); Address input.AddressFieldOptions }`

### `type Speed { Name, Detail string }`

### `type SurveyOptions { Progress, Back, Done string (Progress formats "%d of %d"; Back and Done are copy.) }`

### `type TypeToConfirmOptions { Prompt, Action string (Prompt formats the name in; Action labels the button.) }`

### `type WizardOptions { Back, Next, Finish string (Back, Next and Finish are button copy.) }`

## 常量

### `Failed `

### `Pending Outcome`

### `Succeeded `

