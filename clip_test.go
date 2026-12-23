package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestMux(t *testing.T) {
	pack := func(h clipHead, data []byte) []byte {
		j, _ := json.Marshal(h)
		return append(append(binary.BigEndian.AppendUint32(nil, uint32(len(j))), j...), data...)
	}
	h := clipHead{W: 240, H: 320, AVCC: []byte{1, 66, 0, 30, 255, 225, 0, 0}, Size: []uint32{3, 2}, Dur: []uint32{33, 34}, Key: []bool{true, false}}
	b, err := muxClip(pack(h, []byte("abcde")))
	if err != nil {
		t.Fatal(err)
	}
	i := bytes.Index(b, []byte("stco"))
	if at := binary.BigEndian.Uint32(b[i+12:]); string(b[at:at+5]) != "abcde" || int(at)+5 != len(b) {
		t.Fatal("the frames are not where the index says")
	}
	for _, bad := range [][]byte{nil, {0, 0, 0, 9, 1}, pack(h, []byte("abc")), pack(clipHead{W: 240, H: 320}, nil)} {
		if _, err := muxClip(bad); err == nil {
			t.Error("a broken clip was accepted")
		}
	}
}

func TestOverlayKeepsSeeThrough(t *testing.T) {
	im := image.NewRGBA(image.Rect(0, 0, LW, LH))
	im.SetRGBA(10, 10, color.RGBA{255, 0, 0, 255})
	im.SetRGBA(11, 10, color.RGBA{0, 64, 0, 128}) // half see-through green
	p, err := png.Decode(bytes.NewReader(encodeOverlay(im, false, 1<<20)))
	if err != nil {
		t.Fatal(err)
	}
	at := func(x, y int) color.NRGBA { return color.NRGBAModel.Convert(p.At(x, y)).(color.NRGBA) }
	if at(0, 0).A != 0 || at(10, 10) != (color.NRGBA{255, 0, 0, 255}) || at(11, 10) != (color.NRGBA{0, 128, 0, 128}) {
		t.Fatal(at(0, 0), at(10, 10), at(11, 10))
	}
}
