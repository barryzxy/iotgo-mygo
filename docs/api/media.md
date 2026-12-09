# media

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `AlbumCard(title string; artist string; art *ui.Bitmap; playing *bool; o AlbumCardOptions) ui.Element`

AlbumCard is a cover whose play button rises.

### `AudioPlayer(label string; clip Clip; pos *time.Duration; playing *bool; o AudioPlayerOptions) ui.Element`

AudioPlayer plays a synthesized clip with play, seek and time.

### `AvatarUpload(label string; image *ui.Bitmap; f *Framing; o AvatarUploadOptions) ui.Element`

AvatarUpload frames an image in a circle; save plays Success.

### `Captions(label string; lines []Caption; pos *time.Duration; o CaptionsOptions) ui.Element`

Captions shows the caption at pos, fading between lines.

### `Carousel(label string; n int; at *int; slide func(i int); o CarouselOptions) ui.Element`

Carousel springs between slides; arrows, dots, keys, drags.

### `Cassette(label string; title string; playing *bool; o CassetteOptions) ui.Element`

Cassette turns its reels while playing.

### `Chapters(label string; chapters []Chapter; pos *time.Duration; o ChaptersOptions) ui.Element`

Chapters lists chapters; picking one moves pos to its start.

### `Collage(label string; images []*ui.Bitmap; o CollageOptions) ui.Element`

Collage sets one large image beside the rest.

### `Compare(label string; before *ui.Bitmap; after *ui.Bitmap; split *float64; o CompareOptions) ui.Element`

Compare splits before and after at a dragged divider.

### `CoverFlow(label string; covers []*ui.Bitmap; at *int; o CoverFlowOptions) ui.Element`

CoverFlow turns covers in 3D around the chosen one.

### `Cropper(label string; image *ui.Bitmap; crop *Crop; o CropperOptions) ui.Element`

Cropper drags and resizes a crop box over an image.

### `DrumPad(label string; pads []sound.Piece; hit *int; o DrumPadOptions) ui.Element`

DrumPad pads play drums and flash; hit is the last.

### `Equalizer(label string; bands []string; gains []float64; o EqualizerOptions) ui.Element`

Equalizer edits band gains; the curve follows.

### `Filmstrip(label string; frames []*ui.Bitmap; pos *time.Duration; total time.Duration; o FilmstripOptions) ui.Element`

Filmstrip shows frames on film under a playhead at pos.

### `Gallery(label string; images []*ui.Bitmap; open *int; o GalleryOptions) ui.Element`

Gallery is an image grid; open shows one large.

### `ImageFilters(label string; image *ui.Bitmap; filter *Filter; o ImageFiltersOptions) ui.Element`

ImageFilters previews filter presets on a thumbnail strip.

### `ImageStack(label string; images []*ui.Bitmap; top *int; o ImageStackOptions) ui.Element`

ImageStack fans images; a click brings the next forward.

### `ImageView(label string; image *ui.Bitmap; o ImageViewOptions) ui.Element`

ImageView fades an image in; nil shows a loading placeholder.

### `Lyrics(label string; lines []Line; pos *time.Duration; o LyricsOptions) ui.Element`

Lyrics lights the line at pos and scrolls to it.

### `MediaGrid(label string; items []MediaItem; picked *int; o MediaGridOptions) ui.Element`

MediaGrid shows photos and clips with type badges.

### `Metronome(label string; bpm *float64; playing *bool; o MetronomeOptions) ui.Element`

Metronome swings an arm at bpm and ticks each beat.

### `MiniBar(track Track; playing *bool; pos *time.Duration; o MiniBarOptions) ui.Element`

MiniBar is a compact player row with progress.

### `NetImage(label string; url string; o NetImageOptions) ui.Element`

NetImage draws a remote image over a themed placeholder.

### `NowPlaying(track Track; pos *time.Duration; o NowPlayingOptions) ui.Element`

NowPlaying shows a track's cover, title, artist and progress.

### `PhotoGrid(label string; images []*ui.Bitmap; o PhotoGridOptions) ui.Element`

PhotoGrid lays out mixed sizes; tiles lift.

### `Piano(label string; note *int; o PianoOptions) ui.Element`

Piano keys play notes and press down.

### `PlayerControls(label string; playing *bool; shuffle *bool; repeat *Repeat; o PlayerControlsOptions) ui.Element`

PlayerControls has previous, play, next, shuffle and repeat.

### `Playlist(label string; tracks []Track; playing *int; o PlaylistOptions) ui.Element`

Playlist lists tracks; the playing one shows moving bars.

### `PodcastCard(episode Track; playing *bool; o PodcastCardOptions) ui.Element`

PodcastCard shows an episode with its show, length and play.

### `Polaroids(label string; images []*ui.Bitmap; captions []string; o PolaroidsOptions) ui.Element`

Polaroids stacks tilted prints; the top one lifts on hover.

### `QualityMenu(label string; names []string; at *int; open *bool; o QualityMenuOptions) ui.Element`

QualityMenu picks a quality; the chosen one is checked.

### `Recorder(label string; state *Take; level float64; o RecorderOptions) ui.Element`

Recorder records, pauses and stops with level and time.

### `Scrubber(label string; frames []*ui.Bitmap; pos *time.Duration; total time.Duration; o ScrubberOptions) ui.Element`

Scrubber scrubs pos; a preview frame rides over the track.

### `SeekBar(label string; pos *time.Duration; buffered time.Duration; total time.Duration; o SeekBarOptions) ui.Element`

SeekBar seeks pos, showing buffered and played parts.

### `Slideshow(label string; n int; at *int; slide func(i int); o SlideshowOptions) ui.Element`

Slideshow advances slides on a timer under a progress bar.

### `Spectrum(label string; playing *bool; o SpectrumOptions) ui.Element`

Spectrum moves its bars like a spectrum while playing.

### `SpeedMenu(label string; speeds []float64; speed *float64; open *bool; o SpeedMenuOptions) ui.Element`

SpeedMenu picks a playback speed from a list.

### `Stories(label string; n int; at *int; slide func(i int); o StoriesOptions) ui.Element`

Stories advances slides under segment bars; a tap skips.

### `ThumbStrip(label string; images []*ui.Bitmap; at *int; o ThumbStripOptions) ui.Element`

ThumbStrip shows the image at picked by its thumbnail.

### `Tuner(label string; freq *float64; lo float64; hi float64; o TunerOptions) ui.Element`

Tuner is a dial over a sliding band.

### `Turntable(label string; art *ui.Bitmap; playing *bool; o TurntableOptions) ui.Element`

Turntable spins a record while playing; the arm swings on.

### `VideoFrame(label string; poster *ui.Bitmap; pos *time.Duration; total time.Duration; playing *bool; o VideoFrameOptions) ui.Element`

VideoFrame is a poster with play and controls.

### `Visualizer(label string; art *ui.Bitmap; playing *bool; o VisualizerOptions) ui.Element`

Visualizer rings moving bars around a cover while playing.

### `Volume(label string; level *float64; o VolumeOptions) ui.Element`

Volume is a mute speaker and a 0–100 slider.

### `Waveform(label string; levels []float64; played func() float64; o WaveformOptions) ui.Element`

Waveform draws a clip's levels; the played part is tinted. played reads the

### `ZoomImage(label string; image *ui.Bitmap; zoom *float64; o ZoomImageOptions) ui.Element`

ZoomImage zooms in quarter steps; drags pan.

## 类型

### `type AlbumCardOptions { Play string; Width float32 (Width of the card; zero gives the default.) }`

### `type AudioPlayerOptions { Play, Seek string }`

### `type AvatarUploadOptions { Max float64 (Max zoom; zero gives 3.); Size float32 (Size of the crop view; zero gives the default.); Zoom, Pan, Save string; Format string (Format writes the zoom; "%.1f×" when empty.) }`

### `type Caption { From, To time.Duration; Text string }`

### `type CaptionsOptions`

### `type CarouselOptions { Height float32 (Height of a slide; zero gives the default.); Slide, Back, Forth string (Slide names a dot by number; "Slide %d" by default.) }`

### `type CassetteOptions { Width float32 (Width of the tape; zero gives the default.) }`

### `type Chapter { Title string; At time.Duration }`

### `type ChaptersOptions`

### `type Clip { Notes []float64; Beat time.Duration }`

### `type CollageOptions { Gap float32 (Gap between images; zero gives the default.); Height float32 (Height of the collage; zero gives the default.) }`

### `type CompareOptions { Before, After string }`

### `type CoverFlowOptions { Size float32 (Size of a cover; zero gives the default.); Item string (Item names a cover by number; "Cover %d" by default.) }`

### `type Crop { X, Y, W, H float64 }`

### `type CropperOptions { Min float64 (Min side as a fraction; zero gives 0.1.); Move string (Move names the box; Corners its grips, top left first.); Corners [4]string }`

### `type DrumPadOptions { Names []string (Names label the pads; the piece names when empty.); Columns int (Columns per row; zero gives 3.) }`

### `type EqualizerOptions { Range float64 (Range bounds gains in dB; 12 by default.); Step float64 (Step snaps a gain; zero gives 1.); Height float32 (Height of a slider; zero gives the default.) }`

### `type FilmstripOptions { Height float32 (Height of a frame; zero gives the default.) }`

### `type Filter { uint8 }`

### `type Framing { Zoom, X, Y float64 }`

### `type GalleryOptions { Columns int (Columns per row; zero gives 3.); Item string (Item names a tile by number; "Photo %d" by default.); Back, Forth, Close string }`

### `type ImageFiltersOptions { Names []string (Names label the filters in order; English when empty.); Height float32 (Height of the preview; zero gives the default.) }`

### `type ImageStackOptions { Size float32 (Size is a card's width; zero gives the default.) }`

### `type ImageViewOptions { Ratio float32 (Ratio is width over height; zero gives 4:3.); Fit ui.Fit (Fit is Contain, Cover or FillBox.) }`

### `type Line { At time.Duration; Text string }`

### `type LyricsOptions { Height float32 (Height of the view; zero gives the default.) }`

### `type MediaGridOptions { Columns int (Columns per row; zero gives 3.); Photo, Clip string (Photo and Clip name the badges.) }`

### `type MediaItem { Name string; Image *ui.Bitmap; Length time.Duration }`

### `type MetronomeOptions { Min, Max float64 (Min and Max bound tempo; defaults 40, 220.); Tempo, Play string (Tempo names the stepper, Play the button.); Format string (Format writes the tempo; "%.0f BPM" when empty.) }`

### `type MiniBarOptions { Play string }`

### `type NetImageOptions { Ratio float32 (Ratio is width over height; zero gives square.); Fit ui.Fit (Fit is Contain, Cover or FillBox.); MaxSide int (MaxSide caps the decoded edge; zero uses the default.); NoFade bool (NoFade keeps the image from fading in.) }`

### `type NowPlayingOptions`

### `type PhotoGridOptions { Columns int (Columns per row; zero gives 3.) }`

### `type PianoOptions { From int (From is the lowest white MIDI key; zero gives C4.); Keys int (Keys counts white keys; zero gives 14.); Height float32 (Height of the keys; zero gives the default.) }`

### `type PlayerControlsOptions { Previous, Next, Shuffle, Repeat, Play string; OnPrevious, OnNext func() (OnPrevious and OnNext run when the user skips; nil only plays the cue.) }`

### `type PlaylistOptions`

### `type PodcastCardOptions { Minutes, Play string (Minutes writes the length; "%d min" by default.) }`

### `type PolaroidsOptions { Size float32 (Size of a photo; zero gives the default.) }`

### `type QualityMenuOptions`

### `type RecorderOptions { Record, Pause, Resume, Stop string }`

### `type Repeat { uint8 }`

### `type ScrubberOptions { Step time.Duration (Step is a key's move; zero gives 1 s.) }`

### `type SeekBarOptions { Step time.Duration (Step is a key's seek; zero gives 5 s.) }`

### `type SlideshowOptions { Every time.Duration (Every is a slide's time; zero gives 4 s.); Height float32 (Height of a slide; zero gives the default.) }`

### `type SpectrumOptions { Bars int (Bars counts the bands; zero gives 24.); Height float32 (Height of the bars; zero gives the default.) }`

### `type SpeedMenuOptions { Format string (Format writes a speed; "%g×" when empty.) }`

### `type StoriesOptions { Every time.Duration (Every is a slide's time; zero gives 5 s.); Height float32 (Height of a slide; zero gives the default.) }`

### `type Take { uint8 }`

### `type ThumbStripOptions { Height float32 (Height of the main image; zero gives the default.); Item string (Item names a thumbnail by number; "Photo %d" by default.) }`

### `type Track { Title, Artist string; Length time.Duration; Cover *ui.Bitmap }`

### `type TunerOptions { Step float64 (Step is one detent; zero gives 0.1.); Format string (Format writes the frequency; "%.1f MHz" when empty.) }`

### `type TurntableOptions { Size float32 (Size is the record's width; zero gives the default.) }`

### `type VideoFrameOptions { Play, Seek string }`

### `type VisualizerOptions { Bars int (Bars counts the bands; zero gives 48.); Size float32 (Size is the ring's width; zero gives the default.) }`

### `type VolumeOptions { Mute, Unmute string }`

### `type WaveformOptions { Height float32 (Height of the bars; zero gives the default.) }`

### `type ZoomImageOptions { Max float64 (Max zoom; zero gives 4.); Height float32 (Height of the view; zero gives the default.); In, Out string }`

## 常量

### `Cool `

### `Faded `

### `Idle Take`

### `Mono `

### `Original Filter`

### `Paused `

### `Recording `

### `RepeatAll `

### `RepeatOff Repeat`

### `RepeatOne `

### `Soft `

### `Warm `

