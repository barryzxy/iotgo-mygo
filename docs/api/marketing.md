# marketing

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AnnouncePill(c *ui.Context, tag string; text string)`

AnnouncePill is a tagged news link; cue Tap.

### `AppRating(c *ui.Context, score float64; counts [5]int; o AppRatingOptions)`

AppRating is a store rating summary; counts[0] holds five stars.

### `Awards(c *ui.Context, awards []Award; o AwardsOptions)`

Awards is a row of award badges.

### `BentoFeatures(c *ui.Context, tiles []Bento; o BentoFeaturesOptions)`

BentoFeatures lays features out in tiles of two widths.

### `BillingSwitch(c *ui.Context, monthly float64; perYear float64; yearly *bool; o BillingSwitchOptions)`

BillingSwitch flips monthly and yearly billing; cue Toggle.

### `BlogCard(c *ui.Context, p Post; o BlogCardOptions)`

BlogCard is a post card with a cover; cue Tap.

### `BlogList(c *ui.Context, posts []Post; opened *string; o BlogListOptions)`

BlogList lists posts by title; cue Tap.

### `Byline(c *ui.Context, author string; photo *ui.Bitmap; date time.Time; o BylineOptions)`

Byline is an author with the date and read time.

### `CTA(c *ui.Context, title string; text string; act string; o CTAOptions)`

CTA is a call-to-action band with one action; cue Tap.

### `Careers(c *ui.Context, roles []Opening; opened *string; o CareersOptions)`

Careers lists open roles by team; cue Tap.

### `CaseStudy(c *ui.Context, cs Case; o CaseStudyOptions)`

CaseStudy is a customer story card; cue Tap.

### `Changelog(c *ui.Context, releases []Release; o ChangelogOptions)`

Changelog lists release notes, newest first.

### `ContactSection(c *ui.Context, info []ContactInfo; form *ContactForm; sent *bool; o ContactSectionOptions)`

ContactSection is contact info beside a form; cue Success.

### `CookieBanner(c *ui.Context, consent *Consent; o CookieBannerOptions)`

CookieBanner asks for cookie consent; cue Tap.

### `Download(c *ui.Context, platforms []Platform; o DownloadOptions)`

Download offers the app per platform; cue Tap.

### `FAQ(c *ui.Context, items []QA; open *string; o FAQOptions)`

FAQ opens one answer at a time; cue Toggle.

### `FeatureGrid(c *ui.Context, features []Feature; o FeatureGridOptions)`

FeatureGrid lays features out in a grid; they stagger in.

### `FeatureRow(c *ui.Context, rows []Showcase; o FeatureRowOptions)`

FeatureRow sets text beside media, sides alternating.

### `Hero(c *ui.Context, title string; text string; primary string; secondary string; o HeroOptions)`

Hero is a headline with two actions; cue Tap.

### `HeroSplit(c *ui.Context, title string; text string; act string; media *ui.Bitmap; o HeroSplitOptions)`

HeroSplit is a hero with media beside; cue Tap.

### `History(c *ui.Context, steps []Milestone; o HistoryOptions)`

History is a company timeline.

### `HowItWorks(c *ui.Context, steps []HowStep; o HowItWorksOptions)`

HowItWorks shows two to six numbered steps.

### `Integrations(c *ui.Context, apps []Integration; opened *string; o IntegrationsOptions)`

Integrations is a grid of app tiles; cue Tap.

### `LaunchCountdown(c *ui.Context, launch time.Time; o LaunchCountdownOptions)`

LaunchCountdown counts down to a launch.

### `LogoCloud(c *ui.Context, logos []Logo; o LogoCloudOptions)`

LogoCloud scrolls customer logos in a loop; hover pauses it.

### `Newsletter(c *ui.Context, email *string; sent *bool; o NewsletterOptions)`

Newsletter signs up a valid email; cue Success.

### `Partners(c *ui.Context, tiers []PartnerTier; o PartnersOptions)`

Partners shows partner tiers, the top one larger.

### `PlanCompare(c *ui.Context, plans []string; rows []CompareRow; o PlanCompareOptions)`

PlanCompare is a feature matrix; it scrolls when narrow.

### `PricingCard(c *ui.Context, p Plan; o PricingCardOptions)`

PricingCard is one plan with its features; cue Tap.

### `PricingTable(c *ui.Context, plans []Plan; picked *string; o PricingTableOptions)`

PricingTable sets plans side by side; cue Tap.

### `PromoBanner(c *ui.Context, text string; code string; o PromoBannerOptions)`

PromoBanner is a promo strip whose code copies; cue Pop.

### `PublicRoadmap(c *ui.Context, items []RoadItem; o PublicRoadmapOptions)`

PublicRoadmap shows planned, in progress and done.

### `SiteFooter(c *ui.Context, brand string; columns []FooterColumn; o SiteFooterOptions)`

SiteFooter shows links, socials and legal text; cue Tap.

### `SiteNav(c *ui.Context, brand string; links []string; active *string; act string; o SiteNavOptions)`

SiteNav folds its links into a menu; cue Open.

### `SocialProof(c *ui.Context, faces []Face; count int; o SocialProofOptions)`

SocialProof is overlapping avatars and a loved-by count.

### `StatsBand(c *ui.Context, stats []Stat; o StatsBandOptions)`

StatsBand shows big numbers that count up on arrival.

### `Team(c *ui.Context, members []Member; o TeamOptions)`

Team lays people out in a grid of lifting cards.

### `Testimonials(c *ui.Context, quotes []Quote; at *int; o TestimonialsOptions)`

Testimonials pages through quotes; cue Swipe.

### `VersusTable(c *ui.Context, us string; them string; rows []Versus; o VersusTableOptions)`

VersusTable compares us with them.

### `Waitlist(c *ui.Context, email *string; place *int; o WaitlistOptions)`

Waitlist joins an email, showing its place; cue Success.

## 类型

### `type AppRatingOptions { Store, Icon, Ratings, One string }`

### `type Award { Title, Org, Year, Icon string }`

### `type AwardsOptions { Title string }`

### `type Bento { Icon, Title, Text string; Wide bool; Media *ui.Bitmap }`

### `type BentoFeaturesOptions { Title, Text string }`

### `type BillingSwitchOptions { Monthly, Yearly, Save, Currency, Per, Billed string }`

### `type BlogCardOptions {  PostWords }`

### `type BlogListOptions { Title, Empty string;  PostWords }`

### `type BylineOptions { Role string; Minutes int;  PostWords }`

### `type CTAOptions { Note string }`

### `type CareersOptions { Title, All, Empty, Count, One string; Team *string }`

### `type Case { Company, Icon, Quote, Name, Role string; Photo, Cover *ui.Bitmap; Metrics []Metric }`

### `type CaseStudyOptions { Read string }`

### `type Cell { Included bool; Text string }`

### `type Change { Kind ChangeKind; Text string }`

### `type ChangeKind { int }`

### `type ChangelogOptions { Title, Date, Latest string; Kinds [3]string }`

### `type CompareRow { Feature string; Cells []Cell }`

### `type Consent { Decided, Analytics, Marketing bool }`

### `type ContactForm { Name, Email, Text string }`

### `type ContactInfo { Icon, Label, Value string }`

### `type ContactSectionOptions { Title, Text, Name, Email, Message, Send, Sent string }`

### `type CookieBannerOptions { Open *bool; Text, Accept, Settings, Save, Saved, Change string; Necessary, Analytics, Marketing, Always string }`

### `type DownloadOptions { Title, Text, Get string; Opened *string }`

### `type FAQOptions { Title string }`

### `type Face { Name string; Photo *ui.Bitmap }`

### `type Feature { Icon, Title, Text string }`

### `type FeatureGridOptions { Title, Text string; Columns int }`

### `type FeatureRowOptions { Title, Text string }`

### `type FooterColumn { Title string; Links []Link }`

### `type HeroOptions { Eyebrow string }`

### `type HeroSplitOptions { Eyebrow string; Points []string }`

### `type HistoryOptions { Title, Text string }`

### `type HowItWorksOptions { Title, Text string }`

### `type HowStep { Title, Text, Icon string }`

### `type Integration { Name, Text, Icon string; Connected bool }`

### `type IntegrationsOptions { Title, Text, Connected string }`

### `type LaunchCountdownOptions { Title, Text, Live string; Units [4]string }`

### `type Link { Label, URL string }`

### `type Logo { Name, Icon string }`

### `type LogoCloudOptions { Title string }`

### `type Member { Name, Role string; Photo *ui.Bitmap }`

### `type Metric { Value, Label string }`

### `type Milestone { Year, Title, Text, Icon string }`

### `type NewsletterOptions { Title, Text, Label, Send, Sent, Note string }`

### `type Opening { Title, Team, Place, Kind string }`

### `type Partner { Name, Icon, Text string }`

### `type PartnerTier { Name string; Partners []Partner }`

### `type PartnersOptions { Title, Text string }`

### `type Plan { Name, Text string; Monthly, Yearly float64; Features []string; Highlight bool; Badge string }`

### `type PlanCompareOptions { Title, Highlight, Yes, No string }`

### `type PlanWords { Currency, Per, Free, Choose, Start, Current string }`

### `type Platform { Name, Icon, Note, URL string }`

### `type Post { Title, Excerpt, Tag, Author string; Photo, Cover *ui.Bitmap; Date time.Time; Minutes int }`

### `type PostWords { Date, Read string }`

### `type PricingCardOptions {  PlanWords; Yearly, Current bool }`

### `type PricingTableOptions {  PlanWords; Yearly bool }`

### `type PromoBannerOptions { Copy, Copied string }`

### `type PublicRoadmapOptions { Title, Text, Empty, Vote, Votes string; Stages [3]string }`

### `type QA { Question, Answer string }`

### `type Quote { Text, Name, Role string; Photo *ui.Bitmap; Rating int }`

### `type Release { Version, Title string; Date time.Time; Changes []Change }`

### `type RoadItem { Title, Text string; Stage RoadStage; Votes int }`

### `type RoadStage { int }`

### `type Showcase { Eyebrow, Title, Text string; Points []string; Media *ui.Bitmap }`

### `type SiteFooterOptions { Tagline, Legal string; Socials []Social; Opened *string }`

### `type SiteNavOptions { Menu string }`

### `type Social { Label, Icon, URL string }`

### `type SocialProofOptions { Text string; Rating float64 }`

### `type Stat { Value float64; Decimals int; Prefix, Suffix, Label string }`

### `type StatsBandOptions { Title string }`

### `type TeamOptions { Title, Text string; Columns int }`

### `type TestimonialsOptions { Title, Prev, Next, Dot string }`

### `type Versus { Feature string; Us, Them bool }`

### `type VersusTableOptions { Title, Yes, No string }`

### `type WaitlistOptions { Title, Text, Label, Join, Waiting, Place, Joined string; Count int; Recent []string }`

## 常量

### `ChangeFixed `

### `ChangeImproved `

### `ChangeNew ChangeKind`

### `RoadBuilding `

### `RoadPlanned RoadStage`

### `RoadShipped `

