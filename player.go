package main

import (
	_ "embed"
	"encoding/json"
	"image"
	"image/draw"
	"io"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Video backgrounds. YouTube's own embedded player (or a local file) runs in a small Edge window
// that sits off the desktop, and its picture is copied from there. Nothing is downloaded.

//go:embed player.html
var playerHTML []byte

var ytID = regexp.MustCompile(`^yt:[A-Za-z0-9_-]{11}$`)

var player struct {
	sync.Mutex
	src      string
	h        uintptr
	started  time.Time
	checked  time.Time
	w, hgt   int // size of the page itself, without the window's title bar
	last     *image.RGBA
	lastSrc  string
	lastGood time.Time
}

// keepPlayer opens, keeps or closes the player so it only runs while a video layout is showing.
func keepPlayer(src string) {
	player.Lock()
	defer player.Unlock()
	if src != "" && !ytID.MatchString(src) && !isVideo(src) {
		src = ""
	}
	player.src = src
	if time.Since(player.checked) < time.Second {
		return
	}
	player.checked = time.Now()
	player.h = playerWindow()
	switch {
	case src == "" && player.h != 0:
		stopPlayer(player.h)
		player.h, player.w = 0, 0
	case src != "" && player.h == 0 && time.Since(player.started) > 12*time.Second:
		player.started, player.w = time.Now(), 0
		if !startPlayer() {
			logf("could not open the video player: Microsoft Edge was not found")
		}
	case src != "" && player.h != 0:
		parkPlayer(player.h)
	}
}

func isVideo(n string) bool {
	n = strings.ToLower(n)
	return strings.HasSuffix(n, ".mp4") || strings.HasSuffix(n, ".webm")
}

func videoFrame(src string, thumb bool) image.Image {
	player.Lock()
	defer player.Unlock()
	if !thumb && src != "" && src == player.src && player.h != 0 && player.w > 0 {
		if im, ok := grab(player.h).(*image.RGBA); ok && im != nil {
			// the page is at the bottom of the window, centred, under the title bar
			b := im.Bounds()
			w, h := min(player.w, b.Dx()), min(player.hgt, b.Dy())
			x := (b.Dx() - w) / 2
			out := image.NewRGBA(image.Rect(0, 0, w, h))
			draw.Draw(out, out.Rect, im, image.Pt(x, b.Dy()-h-min(x, b.Dy()-h)), draw.Src)
			player.last, player.lastSrc = out, src
		}
	}
	if player.last != nil && player.lastSrc == src {
		return player.last
	}
	return nil
}

func playerRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /player", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin") // YouTube needs to see where it is embedded
		w.Write(playerHTML)
	})
	m.HandleFunc("GET /api/player", func(w http.ResponseWriter, r *http.Request) {
		player.Lock()
		defer player.Unlock()
		js(w, map[string]string{"src": player.src})
	})
	m.HandleFunc("POST /api/player", func(w http.ResponseWriter, r *http.Request) {
		var p struct{ W, H int }
		if json.NewDecoder(io.LimitReader(r.Body, 200)).Decode(&p) == nil && p.W > 0 && p.W < 8000 && p.H > 0 && p.H < 8000 {
			player.Lock()
			player.w, player.hgt = p.W, p.H
			player.Unlock()
		}
		js(w, true)
	})
	m.HandleFunc("GET /media/{name}", func(w http.ResponseWriter, r *http.Request) {
		n := filepath.Base(r.PathValue("name"))
		if !isVideo(n) {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dataDir(), "images", n))
	})
}
