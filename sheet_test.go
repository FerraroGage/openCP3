package main

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"
	"time"
)

// SHEET=file.png go test -run Sheet draws every template on one picture.
func TestSheet(t *testing.T) {
	all := templates()
	seen := map[string]bool{}
	for _, l := range all {
		if l.Group == "" || seen[l.Name] {
			t.Errorf("%q has no category or shares its name", l.Name)
		}
		seen[l.Name] = true
	}
	out := os.Getenv("SHEET")
	if out == "" {
		t.Skip()
	}
	cfgMu.Lock()
	cfg = defaults()
	cfgMu.Unlock()
	statMu.Lock()
	snap.V = map[string]float64{"cpu": 48, "gpu": 75, "gputemp": 61, "cputemp": 54, "ram": 52, "ramgb": 16.7, "ramtotal": 32, "vram": 61, "vramgb": 7.4, "vramtotal": 12, "gpupower": 212, "gpuclock": 2610, "gpufan": 40, "disk": 28, "down": 7.1e6, "up": 2e5}
	snap.Hist = map[string][]float64{}
	for k, v := range snap.V {
		for i := 0; i < 60; i++ {
			snap.Hist[k] = append(snap.Hist[k], v*(0.6+0.4*float64((i*7)%13)/13))
		}
	}
	statMu.Unlock()
	nowPlaying()
	time.Sleep(300 * time.Millisecond)
	const cols = 10
	if os.Getenv("LAST") != "" {
		all = all[len(all)-min(len(all), 34):]
	}
	m := image.NewRGBA(image.Rect(0, 0, cols*250, (len(all)+cols-1)/cols*330))
	for i, l := range all {
		c := defaults()
		c.Layouts = []Layout{l}
		draw.Draw(m, image.Rect(i%cols*250, i/cols*330, i%cols*250+240, i/cols*330+320), renderAs(&c, true), image.Point{}, draw.Src)
	}
	f, _ := os.Create(out)
	png.Encode(f, m)
	f.Close()
}
