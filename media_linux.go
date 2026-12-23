package main

import (
	"image"
	"image/color"
	"os"
	"time"
)

// A made-up song for testing: flat shapes stand in for a cover.
func readMedia(on func() bool, put func(Song)) {
	im := image.NewRGBA(image.Rect(0, 0, 300, 300))
	for y := 0; y < 300; y++ {
		for x := 0; x < 300; x++ {
			c := color.RGBA{214, 92, 52, 255}
			if dx, dy := x-150, y-130; dx*dx+dy*dy < 6400 {
				c = color.RGBA{244, 214, 160, 255}
			}
			if y > 190 {
				c = color.RGBA{38, 52, 78, 255}
			}
			im.Set(x, y, c)
		}
	}
	a, c := cover(im, "")
	if f, err := os.Open(os.Getenv("COVER")); err == nil {
		if p, _, err := image.Decode(f); err == nil {
			a, c = cover(p, "")
		}
	}
	t := time.Now()
	for ; on(); time.Sleep(time.Second) {
		put(Song{Title: or(os.Getenv("TITLE"), "Low Desert (Official Audio)"), Artist: or(os.Getenv("ARTIST"), "The Night Shift"), Pos: 80 * time.Second, End: 200 * time.Second, At: t, Playing: true, Art: a, Color: c})
	}
}

func or(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
