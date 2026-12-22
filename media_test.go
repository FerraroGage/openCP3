package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"testing"
)

func TestCleanTitle(t *testing.T) {
	for a, b := range map[string]string{
		"Low Desert (Official Audio)": "Low Desert", "Song (feat. Someone)": "Song", "Old One - 2011 Remaster": "Old One",
		"Song [Official Music Video]": "Song", "Stay (I Missed You)": "Stay (I Missed You)", "(Official Video)": "(Official Video)",
	} {
		if got := cleanTitle(a); got != b {
			t.Errorf("%q became %q, want %q", a, got, b)
		}
	}
}

// A busy picture has to end up small, and crisp black on white must come through untouched.
func TestEncodeSmall(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, LW, LH))
	r := rand.New(rand.NewSource(1))
	for y := 0; y < LH; y++ {
		for x := 0; x < LW; x++ {
			n := r.Intn(14)
			im.Set(x, y, color.RGBA{uint8(x/2 + n), uint8(y/2 + n), uint8((x+y)/4 + n), 255})
			if y > 280 {
				v := uint8(255 * ((x / 3) % 2))
				im.Set(x, y, color.RGBA{v, v, v, 255})
			}
		}
	}
	full := encode(im, false, 0)
	b := encodeSmall(im, false, 20<<10)
	t.Logf("%d KB to %d KB", len(full)>>10, len(b)>>10)
	if len(b) > 20<<10 {
		t.Fatalf("%d bytes", len(b))
	}
	p, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	for x := 0; x < LW; x++ {
		if v, _, _, _ := p.At(x, 300).RGBA(); int(v>>8) != 255*((x/3)%2) {
			t.Fatal("sharp edges changed at", x)
		}
	}
}
