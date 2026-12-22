package main

import (
	"image"
	"image/color"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/fogleman/gg"
	xdraw "golang.org/x/image/draw"
)

// Song is what the current music player reports.
type Song struct {
	Title, Artist, App string
	Pos, End           time.Duration
	At                 time.Time // when Pos was right
	Playing            bool
	Art                *image.RGBA // square
	Color              color.RGBA  // dark color taken from the cover
}

var media struct {
	sync.Mutex
	song Song
	want time.Time // last time something needed it
	run  bool
}

func usesMedia(l *Layout) bool {
	for _, w := range l.Widgets {
		if w.Type == "media" || w.Type == "art" {
			return true
		}
	}
	return l.Bg == "album"
}

// useMedia keeps the music reader going while a layout needs it.
func useMedia(l *Layout) {
	if usesMedia(l) {
		nowPlaying()
	}
}

func nowPlaying() Song {
	media.Lock()
	defer media.Unlock()
	media.want = time.Now()
	if !media.run {
		media.run = true
		go func() {
			readMedia(func() bool {
				media.Lock()
				defer media.Unlock()
				return time.Since(media.want) < 10*time.Second
			}, func(s Song) {
				if s.Title == "" {
					s = windowSong()
				}
				media.Lock()
				media.song = s
				media.Unlock()
			})
			media.Lock()
			media.run = false
			media.Unlock()
		}()
	}
	return media.song
}

// windowSong falls back to Spotify's window title ("Artist - Song").
func windowSong() (s Song) {
	for _, w := range listWindows() {
		if w.Exe == "spotify.exe" {
			if a, t, ok := strings.Cut(w.Title, " - "); ok {
				return Song{Title: t, Artist: a, Playing: true}
			}
		}
	}
	return
}

var extra = regexp.MustCompile(`(?i)\s*([(\[](feat|ft|with|official|lyric|audio|video|visuali[sz]er|hd|4k|[^)\]]*remaster|[^)\]]*official)[^)\]]*[)\]]|\s-\s[^-]*(remaster|official|single version|lyrics)[^-]*$)`)

func cleanTitle(t string) string {
	if c := strings.TrimSpace(extra.ReplaceAllString(t, "")); c != "" {
		return c
	}
	return t
}

func cover(src image.Image, app string) (*image.RGBA, color.RGBA) {
	b := src.Bounds()
	n := min(b.Dx(), b.Dy())
	if strings.Contains(strings.ToLower(app), "spotify") && b.Dx() == 300 && b.Dy() == 300 && plainEdge(src) {
		b = image.Rect(b.Min.X+33, b.Min.Y, b.Min.X+267, b.Min.Y+234) // Spotify frames its covers
		n = 234
	}
	x, y := b.Min.X+(b.Dx()-n)/2, b.Min.Y+(b.Dy()-n)/2
	out := image.NewRGBA(image.Rect(0, 0, 240, 240))
	xdraw.CatmullRom.Scale(out, out.Rect, src, image.Rect(x, y, x+n, y+n), xdraw.Src, nil)
	// average, with colorful pixels counting most, then darkened so white text stays readable
	var r, g, bl, t float64
	for i := 0; i < len(out.Pix); i += 28 {
		p, q, s := float64(out.Pix[i]), float64(out.Pix[i+1]), float64(out.Pix[i+2])
		w := math.Max(p, math.Max(q, s)) - math.Min(p, math.Min(q, s)) + 4
		r, g, bl, t = r+p*w, g+q*w, bl+s*w, t+w
	}
	r, g, bl = r/t, g/t, bl/t
	k := math.Min(1, 58/math.Max(1, 0.3*r+0.59*g+0.11*bl))
	return out, color.RGBA{uint8(r * k), uint8(g * k), uint8(bl * k), 255}
}

func plainEdge(m image.Image) bool {
	b := m.Bounds()
	r0, g0, b0, a0 := m.At(b.Min.X+10, b.Min.Y+20).RGBA()
	for y := 30; y < 220; y += 10 {
		r, g, bl, a := m.At(b.Min.X+10, b.Min.Y+y).RGBA()
		if r != r0 || g != g0 || bl != b0 || a != a0 {
			return false
		}
	}
	return true
}

func drawArt(dc *gg.Context, s Song, col color.NRGBA, x, y, W, H, radius float64) {
	n := math.Min(W, H)
	x, y = math.Round(x+(W-n)/2), math.Round(y+(H-n)/2)
	dc.DrawRoundedRectangle(x, y, n, n, math.Min(radius, n/2))
	if s.Art == nil { // a plain tile with a note
		dc.SetColor(alpha(col, 0.14))
		dc.Fill()
		dc.SetColor(alpha(col, 0.6))
		u := n / 16
		dc.DrawEllipse(x+6*u, y+11*u, 1.7*u, 1.3*u)
		dc.DrawEllipse(x+10.6*u, y+10*u, 1.7*u, 1.3*u)
		dc.DrawRectangle(x+7*u, y+4.6*u, 0.7*u, 6.4*u)
		dc.DrawRectangle(x+11.6*u, y+3.8*u, 0.7*u, 6.2*u)
		dc.MoveTo(x+7*u, y+4.6*u)
		dc.LineTo(x+12.3*u, y+3.6*u)
		dc.LineTo(x+12.3*u, y+5.2*u)
		dc.LineTo(x+7*u, y+6.2*u)
		dc.ClosePath()
		dc.Fill()
		return
	}
	m := image.NewRGBA(image.Rect(0, 0, int(n), int(n)))
	xdraw.CatmullRom.Scale(m, m.Rect, s.Art, s.Art.Rect, xdraw.Src, nil)
	dc.Clip()
	dc.DrawImage(m, int(x), int(y))
	dc.ResetClip()
}

func drawMedia(dc *gg.Context, l *Layout, w *Widget, s Song, col color.NRGBA, x, y, W, H float64) {
	title, artist := cleanTitle(s.Title), s.Artist
	if title == "" {
		title, artist = "Nothing playing", "Play a song to see it here"
	}
	th := H
	if s.End > 0 {
		bh := math.Round(math.Max(3, math.Min(6, H*0.06)))
		th = H - bh*2.6
		p := s.Pos
		if s.Playing {
			p += time.Since(s.At)
		}
		// moves in 2% steps, so the cooler isn't sent a new picture every second
		f := math.Floor(math.Max(0, math.Min(1, float64(p)/float64(s.End)))*50) / 50
		dc.SetColor(alpha(col, 0.25))
		dc.DrawRectangle(x, y+H-bh, W, bh)
		dc.Fill()
		dc.SetColor(col)
		dc.DrawRectangle(x, y+H-bh, W*f, bh)
		dc.Fill()
	}
	lines := wrap(dc, l.Font, title, W, th*0.34, 2)
	dc.SetColor(col)
	if len(lines) < 2 || H < 70 {
		fitText(dc, l.Font, title, title, x, y, W, th*0.58, w.Align)
		dc.SetColor(alpha(col, 0.75))
		fitText(dc, l.Font, artist, artist, x, y+th*0.62, W, th*0.36, w.Align)
		return
	}
	for i, t := range lines {
		fitText(dc, l.Font, t, t, x, y+float64(i)*th*0.36, W, th*0.34, w.Align)
	}
	dc.SetColor(alpha(col, 0.75))
	fitText(dc, l.Font, artist, artist, x, y+th*0.75, W, th*0.24, w.Align)
}

func songInfo() map[string]any {
	media.Lock()
	defer media.Unlock()
	s := media.song
	return map[string]any{"title": s.Title, "artist": s.Artist, "app": s.App, "cover": s.Art != nil, "playing": s.Playing, "length": s.End.Seconds()}
}
