package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Smooth playback. The cooler can play an H.264 file by itself and lay a see-through picture on top, which
// is how the official app shows videos. The editor page turns the clip into 240 x 320 H.264 with the
// encoder built into Edge, this file wraps that as an .mp4, and the render loop uploads it once.

type clipState struct {
	Need   string `json:"need"`  // key of the clip the current layout wants
	Ready  bool   `json:"ready"` // it has been made
	On     bool   `json:"on"`    // the cooler is playing it
	Src    string `json:"src"`
	Rotate bool   `json:"rotate"`
	Error  string `json:"error"`
}

var clip struct {
	sync.Mutex
	st     clipState
	failed map[string]time.Time
}

func clipSource(l *Layout) string {
	switch {
	case !l.Smooth:
	case l.Bg == "video" && isVideo(l.Video):
		return l.Video
	case l.Bg == "image" && strings.HasSuffix(strings.ToLower(l.Image), ".gif"):
		return l.Image
	}
	return ""
}

func clipPath(key string) string { return filepath.Join(dataDir(), "clips", key+".mp4") }

// wantClip says which finished clip to play for this layout, or "" to draw everything here.
func wantClip(c *Config, l *Layout) string {
	src := clipSource(l)
	clip.Lock()
	defer clip.Unlock()
	if src == "" {
		clip.st = clipState{}
		return ""
	}
	sum := sha1.Sum(fmt.Appendf(nil, "1|%s|%s|%.3f|%.3f|%.3f|%.0f|%v|%v|%s", src, l.Fit, l.Zoom, l.PanX, l.PanY, l.Blur, l.Gray, c.Rotate, l.C1))
	key := fmt.Sprintf("%x", sum[:8])
	if key != clip.st.Need {
		clip.st = clipState{Need: key, Src: src, Rotate: c.Rotate}
	}
	clip.st.Ready = fileExists(clipPath(key))
	if !clip.st.Ready || time.Since(clip.failed[key]) < 10*time.Minute {
		clip.st.On = false
		return ""
	}
	return key
}

func clipNow() clipState { clip.Lock(); defer clip.Unlock(); return clip.st }

func clipDone(key string, err error) {
	clip.Lock()
	defer clip.Unlock()
	if clip.failed == nil {
		clip.failed = map[string]time.Time{}
	}
	if clip.st.Need != key {
		return
	}
	clip.st.On, clip.st.Error = err == nil, ""
	if err != nil {
		clip.failed[key] = time.Now()
		clip.st.Error = "The cooler didn't take the clip (" + err.Error() + "). Showing it the usual way for now."
	}
}

// sendClip uploads a file for the cooler to show behind the pictures.
func (c *Cooler) sendClip(name string, b []byte) error {
	return c.send(name, b, 20*time.Second)
}

var blankPNG = sync.OnceValue(func() []byte { return encode(image.NewRGBA(image.Rect(0, 0, LW, LH)), false, 0) })

func clipRoutes(m *http.ServeMux) {
	// body: length of the header (4 bytes), a JSON header, then the frames one after another
	m.HandleFunc("POST /api/clip", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if st := clipNow(); key == "" || key != st.Need {
			http.Error(w, "that clip is no longer wanted", 409)
			return
		}
		if e := r.URL.Query().Get("error"); e != "" {
			logf("smooth clip: %.200s", e)
			clip.Lock()
			clip.st.Error = e
			clip.Unlock()
			js(w, true)
			return
		}
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 40<<20))
		if err == nil {
			b, err = muxClip(b)
		}
		if err == nil {
			err = saveClip(key, b)
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		logf("smooth clip made: %d KB", len(b)>>10)
		js(w, true)
	})
}

func saveClip(key string, b []byte) error {
	p := clipPath(key)
	os.MkdirAll(filepath.Dir(p), 0o755)
	// keep the newest few
	old, _ := filepath.Glob(filepath.Join(filepath.Dir(p), "*.mp4"))
	if len(old) >= 12 {
		first, at := "", time.Now()
		for _, f := range old {
			if s, err := os.Stat(f); err == nil && s.ModTime().Before(at) {
				first, at = f, s.ModTime()
			}
		}
		os.Remove(first)
	}
	if err := os.WriteFile(p+".tmp", b, 0o644); err != nil {
		return err
	}
	return os.Rename(p+".tmp", p)
}

type clipHead struct {
	W, H int
	AVCC []byte // decoder setup
	Size []uint32
	Dur  []uint32 // thousandths of a second
	Key  []bool
}

// muxClip wraps H.264 frames in a plain .mp4 with the index first.
func muxClip(b []byte) ([]byte, error) {
	if len(b) < 4 {
		return nil, errors.New("the clip is empty")
	}
	n := int(binary.BigEndian.Uint32(b))
	if n < 2 || n > len(b)-4 {
		return nil, errors.New("the clip is cut short")
	}
	var h clipHead
	if err := json.Unmarshal(b[4:4+n], &h); err != nil {
		return nil, err
	}
	data := b[4+n:]
	total, length := 0, uint32(0)
	for i, s := range h.Size {
		total += int(s)
		if i < len(h.Dur) {
			length += h.Dur[i]
		}
	}
	if len(h.Size) == 0 || len(h.Dur) != len(h.Size) || len(h.Key) != len(h.Size) || !h.Key[0] || total != len(data) || len(h.AVCC) < 7 || h.W < 16 || h.H < 16 || h.W > 4096 || h.H > 4096 || length == 0 {
		return nil, errors.New("the clip doesn't add up")
	}
	u32 := func(v ...uint32) []byte {
		o := make([]byte, 0, len(v)*4)
		for _, x := range v {
			o = binary.BigEndian.AppendUint32(o, x)
		}
		return o
	}
	u16 := func(v ...int) []byte {
		o := make([]byte, 0, len(v)*2)
		for _, x := range v {
			o = binary.BigEndian.AppendUint16(o, uint16(x))
		}
		return o
	}
	box := func(kind string, parts ...[]byte) []byte {
		p := bytes.Join(parts, nil)
		return append(append(u32(uint32(len(p)+8)), kind...), p...)
	}
	matrix := u32(0x10000, 0, 0, 0, 0x10000, 0, 0, 0, 0x40000000)
	avc1 := box("avc1", make([]byte, 6), u16(1), make([]byte, 16), u16(h.W, h.H), u32(0x480000, 0x480000, 0), u16(1), make([]byte, 32), u16(24, 0xffff), box("avcC", h.AVCC))
	var stts, stss []uint32
	for i, d := range h.Dur {
		if k := len(stts); k > 0 && stts[k-1] == d {
			stts[k-2]++
		} else {
			stts = append(stts, 1, d)
		}
		if h.Key[i] {
			stss = append(stss, uint32(i+1))
		}
	}
	count := uint32(len(h.Size))
	ftyp := box("ftyp", []byte("isom"), u32(512), []byte("isomiso2avc1mp41"))
	moov := func(at uint32) []byte {
		stbl := box("stbl",
			box("stsd", u32(0, 1), avc1),
			box("stts", u32(0, uint32(len(stts)/2)), u32(stts...)),
			box("stss", u32(0, uint32(len(stss))), u32(stss...)),
			box("stsc", u32(0, 1, 1, count, 1)),
			box("stsz", u32(0, 0, count), u32(h.Size...)),
			box("stco", u32(0, 1, at)))
		minf := box("minf", box("vmhd", u32(1, 0, 0)), box("dinf", box("dref", u32(0, 1), box("url ", u32(1)))), stbl)
		mdia := box("mdia", box("mdhd", u32(0, 0, 0, 1000, length), u16(0x55c4, 0)), box("hdlr", u32(0, 0), []byte("vide"), make([]byte, 12), []byte("video\x00")), minf)
		tkhd := box("tkhd", u32(3, 0, 0, 1, 0, length, 0, 0, 0, 0), matrix, u32(uint32(h.W)<<16, uint32(h.H)<<16))
		mvhd := box("mvhd", u32(0, 0, 0, 1000, length, 0x10000), u16(0x100, 0), u32(0, 0), matrix, make([]byte, 24), u32(2))
		return box("moov", mvhd, box("trak", tkhd, mdia))
	}
	at := uint32(len(ftyp) + len(moov(0)) + 8)
	return bytes.Join([][]byte{ftyp, moov(at), u32(uint32(total + 8)), []byte("mdat"), data}, nil), nil
}

// encodeOverlay is the see-through picture that goes over a clip.
func encodeOverlay(img *image.RGBA, rotate bool, limit int) []byte {
	var b []byte
	for _, keep := range []uint8{0xff, 0xfc, 0xf0, 0xe0} {
		q := image.NewRGBA(img.Rect)
		for i := 0; i < len(img.Pix); i += 4 {
			a := int(img.Pix[i+3])
			if a == 0 {
				continue
			}
			for k := 0; k < 3; k++ { // from premultiplied to plain color
				v := uint8(min(255, (int(img.Pix[i+k])*255+a/2)/a))
				if keep != 0xff {
					v = v&keep | v>>7&1*^keep
				}
				q.Pix[i+k] = v
			}
			q.Pix[i+3] = uint8(a)
			if keep != 0xff {
				q.Pix[i+3] = max(uint8(a)&keep, uint8(a)>>7*uint8(a))
			}
		}
		if b = encodeRaw(q, rotate, 1, true); len(b) <= limit {
			break
		}
	}
	return b
}
