# social

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Bookmark(saved *bool; o BookmarkOptions) ui.Element`

Bookmark toggles saved state; cue Toggle.

### `CommentThread(comments []Comment; draft *string; o CommentThreadOptions) ui.Element`

CommentThread shows nested comments and sends replies; cue Send.

### `Community(community CommunityData; joined *bool; o CommunityOptions) ui.Element`

Community joins a community card; cue Toggle.

### `Feed(posts []PostData; fresh *bool; o FeedOptions) ui.Element`

Feed lists posts and reveals new posts; cue Notify.

### `Followers(users []User; following *map[string]bool; o FollowersOptions) ui.Element`

Followers follows back people in a list; cue Toggle.

### `Gift(gifts *[]GiftData; selected *int; o GiftOptions) ui.Element`

Gift sends gifts with counts; cue Pop.

### `GroupCard(group GroupData; o GroupCardOptions) ui.Element`

GroupCard shows group members and privacy.

### `Hashtag(tag string; count int; opened *bool; o HashtagOptions) ui.Element`

Hashtag opens a tag chip with count; cue Tap.

### `Invite(link string; contacts []User; invited *map[string]bool; o InviteOptions) ui.Element`

Invite copies a link and invites contacts; cue Pop.

### `Live(live LiveData; o LiveOptions) ui.Element`

Live shows a live stream card with viewers.

### `MediaPost(images []ui.ImageSource) ui.Element`

MediaPost shows an image grid of up to four.

### `Mentions(text *string; users []User; selected *string; o MentionsOptions) ui.Element`

Mentions suggests people after @ while typing; cue Select.

### `NotificationsFeed(notifications []SocialNotification; o NotificationsFeedOptions) ui.Element`

NotificationsFeed groups likes and follows.

### `PollPost(question string; choices *[]PollChoice; ends time.Time; voted *int; o PollPostOptions) ui.Element`

PollPost collects votes with time left; cue Select.

### `Post(post PostData; state *PostState; o PostOptions) ui.Element`

Post shows author, text, media, and actions.

### `PostActions(state *PostState; o PostActionsOptions) ui.Element`

PostActions toggles like and save, comment and share; cue Pop.

### `PostComposer(draft *string; media ui.ImageSource; mediaAdded *bool; o PostComposerOptions) ui.Element`

PostComposer edits text with count and media; cue Send.

### `ProfileBadges(badges []Badge) ui.Element`

ProfileBadges shows badges earned by a profile.

### `ProfileComplete(steps []ProfileStep; o ProfileCompleteOptions) ui.Element`

ProfileComplete shows steps needed to finish a profile.

### `ProfileHeader(user User; following *bool; o ProfileHeaderOptions) ui.Element`

ProfileHeader shows a profile and follows; cue Toggle.

### `ProfileStats(posts int; followers int; following int; o ProfileStatsOptions) ui.Element`

ProfileStats rolls post, follower, and following counts.

### `Question(question *QuestionData; vote *int; o QuestionOptions) ui.Element`

Question shows a question with votes and answers; cue Tick.

### `Ranking(users []RankedUser; o RankingOptions) ui.Element`

Ranking shows a weekly leaderboard.

### `ReactionBar(reactions *[]Reaction) ui.Element`

ReactionBar toggles reactions and counts; cue Pop.

### `Repost(action *string; o RepostOptions) ui.Element`

Repost chooses repost or quote from a menu; cue Pop.

### `Review(review ReviewData) ui.Element`

Review shows a star review with photos.

### `ShareCount(count int; o ShareCountOptions) ui.Element`

ShareCount rolls a share count.

### `SocialLinks(links []SocialLink; opened *string) ui.Element`

SocialLinks opens icon links; cue Tap.

### `StoryRing(stories []Story; opened *string) ui.Element`

StoryRing opens unseen story avatars; cue Open.

### `Testimonial(quote string; name string; role string) ui.Element`

Testimonial shows a quote, name, and role.

### `Trending(topics []Topic; o TrendingOptions) ui.Element`

Trending ranks trending topics.

### `UserCard(user User; open *bool) ui.Element`

UserCard reveals a user hover card; cue Toggle.

### `Verified(label string; o VerifiedOptions) ui.Element`

Verified shows a check badge with tooltip.

### `VoteArrows(score *int; vote *int; o VoteArrowsOptions) ui.Element`

VoteArrows changes scores; cue Tick.

### `WhoToFollow(users []User; following *map[string]bool; o WhoToFollowOptions) ui.Element`

WhoToFollow follows suggested people; cue Toggle.

## 类型

### `type Badge { ID, Name, Icon, Detail string }`

### `type BookmarkOptions { Save, Saved string }`

### `type Comment { ID, Text, Time string; Author User; Replies []Comment }`

### `type CommentThreadOptions { Placeholder, Reply string }`

### `type CommunityData { ID, Name, Description, Icon string; Members int; Cover ui.ImageSource; Faces []string }`

### `type CommunityOptions { Join, Joined, Members string }`

### `type FeedOptions { New string }`

### `type FollowersOptions { Title, FollowBack, Following, FollowsYou, Label string }`

### `type GiftData { ID, Name, Icon string; Count int }`

### `type GiftOptions { Send, Count string }`

### `type GroupCardOptions { Members string }`

### `type GroupData { ID, Name, Privacy, Icon string; Private bool; Members int; Faces []string }`

### `type HashtagOptions { Posts string }`

### `type InviteOptions { Title, Copy, Copied, Invite, Invited, Label string }`

### `type LiveData { ID, Title, Streamer string; Viewers int; Cover ui.ImageSource }`

### `type LiveOptions { Live, Viewers string }`

### `type MentionsOptions { Placeholder, Empty string }`

### `type NotificationsFeedOptions { Likes, Follows, Like, Follow, Two, Many string }`

### `type PollChoice { Text string; Votes int }`

### `type PollPostOptions { Left, Closed, Vote, Votes string; Remaining func( time.Duration) string }`

### `type PostActionsOptions { Like, Comment, Share, Save string }`

### `type PostComposerOptions { Placeholder, Media, Remove, Send, Count string; Limit int }`

### `type PostData { ID, Text, Time string; Author User; Media ui.ImageSource; Likes, Comments, Shares int }`

### `type PostOptions { Like, Comment, Share, Save string; Likes, Comments, Shares string }`

### `type PostState { Liked, Saved bool; Action string }`

### `type ProfileCompleteOptions { Title, Complete, Done string }`

### `type ProfileHeaderOptions { Follow, Following string }`

### `type ProfileStatsOptions { Posts, Followers, Following string }`

### `type ProfileStep { ID, Title string; Done bool }`

### `type QuestionData { ID, Title, Body string; Votes, Answers int; Tags []string }`

### `type QuestionOptions { Answer, Answers, Up, Down string }`

### `type RankedUser { User User; Score int }`

### `type RankingOptions { Title, Score string }`

### `type Reaction { ID, Name, Icon string; Count int; Active bool }`

### `type RepostOptions { Repost, Quote, RepostHint, QuoteHint string }`

### `type ReviewData { ID, Title, Time string; Author User; Rating int; Text string; Photos []ui.ImageSource }`

### `type ShareCountOptions { One, Label string }`

### `type SocialLink { ID, Name, Icon, URL string }`

### `type SocialNotification { ID, Kind, Time string; Actors []string }`

### `type Story { ID string; User User; Seen bool }`

### `type Topic { Tag, Category string; Posts int }`

### `type TrendingOptions { Title, Posts string }`

### `type User { ID, Name, Handle, Bio string; Avatar, Cover ui.ImageSource }`

### `type VerifiedOptions { Tooltip string }`

### `type VoteArrowsOptions { Up, Down string }`

### `type WhoToFollowOptions { Title, Follow, Following, Label string }`

