package main

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"math"
	"slices"
	"sort"
	"sync"
)

// The cooler unpacks each picture on a slow chip. Big ones make it stop answering and flash white, so
// pictures are kept under a size by using fewer colors, chosen to fit the picture.
var colorSteps = []int{0, 512, 256, 160, 104, 72, 48, 32, 22, 14} // 0 = all of them

// encodeSmall finds the most colors that still fit. More colors always means a bigger file, so it
// can halve its way there: four tries at most.
func encodeSmall(img *image.RGBA, rotate bool, limit int) []byte {
	best := encode(img, rotate, 0)
	if len(best) <= limit {
		return best
	}
	lo, hi := 1, len(colorSteps)-1
	best = nil
	for lo <= hi {
		mid := (lo + hi) / 2
		if b := encode(img, rotate, colorSteps[mid]); len(b) <= limit {
			best, hi = b, mid-1
		} else {
			if mid == len(colorSteps)-1 {
				return b
			}
			lo = mid + 1
		}
	}
	return best
}

// encodeMoving starts from what fitted last time, since pictures in a row are alike. It is quicker, and
// one step off now and then doesn't show in motion.
func encodeMoving(img *image.RGBA, rotate bool, limit int, step *int) []byte {
	for i := max(0, *step-1); ; i++ {
		b := encode(img, rotate, colorSteps[i])
		if *step = i; len(b) <= limit || i == len(colorSteps)-1 {
			return b
		}
	}
}

// changed is how much of the picture is different from the one before, 0 to 1.
func changed(a, b []byte) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 1
	}
	n := 0
	for i := 0; i+3 < len(a); i += 4 {
		if a[i] != b[i] || a[i+1] != b[i+1] || a[i+2] != b[i+2] {
			n++
		}
	}
	return float64(n*4) / float64(len(a))
}

// encoder keeps the big buffers between pictures, so memory isn't thrown away several times a second.
type encoder struct {
	pix, raw []byte
	z        bytes.Buffer
	zw       *zlib.Writer
}

var encoders = sync.Pool{New: func() any {
	k := &encoder{}
	k.zw, _ = zlib.NewWriterLevel(&k.z, 9)
	return k
}}

// encode writes a PNG with red, green, blue and alpha for every pixel, the kind the official app sends.
// colors is how many different colors to use, 0 for all of them.
func encode(img *image.RGBA, rotate bool, colors int) []byte {
	return encodeRaw(img, rotate, colors, false)
}

// encodeRaw is encode with a choice to keep the see-through parts. Those pictures are not reduced.
func encodeRaw(img *image.RGBA, rotate bool, colors int, clear bool) []byte {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	k := encoders.Get().(*encoder)
	defer encoders.Put(k)
	k.pix = slices.Grow(k.pix[:0], w*h*4)[:w*h*4]
	p := k.pix
	for y := 0; y < h; y++ {
		copy(p[y*w*4:(y+1)*w*4], img.Pix[y*img.Stride:])
	}
	if rotate {
		for i, j := 0, len(p)-4; i < j; i, j = i+4, j-4 {
			for c := 0; c < 4; c++ {
				p[i+c], p[j+c] = p[j+c], p[i+c]
			}
		}
	}
	for i := 3; i < len(p) && !clear; i += 4 {
		p[i] = 255
	}
	if colors > 0 && !clear {
		reduce(p, colors)
	}
	// rows are stored as they are when there are few colors: repeats squeeze better than differences
	raw := slices.Grow(k.raw[:0], h*(w*4+1))
	for y := 0; y < h; y++ {
		row := p[y*w*4 : (y+1)*w*4]
		if colors > 0 || y == 0 {
			raw = append(append(raw, 0), row...)
			continue
		}
		raw = append(raw, 2) // difference from the row above
		up := p[(y-1)*w*4:]
		for x, v := range row {
			raw = append(raw, v-up[x])
		}
	}
	k.raw = raw
	k.z.Reset()
	k.zw.Reset(&k.z)
	k.zw.Write(raw)
	k.zw.Close()
	var out bytes.Buffer
	out.WriteString("\x89PNG\r\n\x1a\n")
	chunk := func(kind string, d []byte) {
		binary.Write(&out, binary.BigEndian, uint32(len(d)))
		d = append([]byte(kind), d...)
		out.Write(d)
		binary.Write(&out, binary.BigEndian, crc32.ChecksumIEEE(d))
	}
	hd := make([]byte, 13)
	binary.BigEndian.PutUint32(hd, uint32(w))
	binary.BigEndian.PutUint32(hd[4:], uint32(h))
	hd[8], hd[9] = 8, 6
	chunk("IHDR", hd)
	chunk("IDAT", k.z.Bytes())
	chunk("IEND", nil)
	return out.Bytes()
}

type shade struct {
	c [3]float64
	n float64
}

// reduce repaints the pixels with at most n colors. Colors that cover a flat area (backgrounds, text)
// are kept exactly; the rest are split into groups of similar ones, and each group becomes its average.
func reduce(p []byte, n int) {
	key := func(i int) uint32 { return uint32(p[i])<<16 | uint32(p[i+1])<<8 | uint32(p[i+2]) }
	rgb := func(k uint32) [3]float64 {
		return [3]float64{float64(k >> 16), float64(k >> 8 & 255), float64(k & 255)}
	}
	sorted := make([]uint32, 0, len(p)/4)
	for i := 0; i < len(p); i += 4 {
		sorted = append(sorted, key(i))
	}
	slices.Sort(sorted)
	type tally struct {
		k uint32
		n int
	}
	var count []tally
	for i, k := range sorted {
		if i == 0 || k != sorted[i-1] {
			count = append(count, tally{k, 0})
		}
		count[len(count)-1].n++
	}
	if len(count) <= n {
		return
	}
	slices.SortStableFunc(count, func(a, b tally) int { return b.n - a.n })
	var pal [][3]float64
	fixed := map[uint32]bool{}
	for _, t := range count {
		if t.n < 150 || len(pal) >= n/4 {
			break
		}
		pal = append(pal, rgb(t.k))
		fixed[t.k] = true
	}
	kept := len(pal)
	// nearly equal shades are treated as one, which keeps this quick on photos
	bin := func(k uint32) uint32 { return k>>9&0x7c00 | k>>6&0x3e0 | k>>3&0x1f }
	bins := make([]shade, 1<<15)
	for _, t := range count[kept:] {
		s, c, m := &bins[bin(t.k)], rgb(t.k), float64(t.n)
		for j := range c {
			s.c[j] += c[j] * m
		}
		s.n += m
	}
	var list []shade
	var from []int
	for b, s := range bins {
		if s.n > 0 {
			for j := range s.c {
				s.c[j] /= s.n
			}
			list = append(list, s)
			from = append(from, b)
		}
	}
	pal = append(pal, split(slices.Clone(list), n-kept)...) // split reorders what it is given
	near := func(c [3]float64) int {
		best, bd := 0, math.MaxFloat64
		for i, q := range pal {
			a, b, d := c[0]-q[0], c[1]-q[1], c[2]-q[2]
			// brightness first, plus a penalty for a different hue
			if e := 0.5*a*a + b*b + 0.35*d*d + (a-b)*(a-b) + 0.6*(d-b)*(d-b); e < bd {
				best, bd = i, e
			}
		}
		return best
	}
	for round := 0; round < 3; round++ { // settle each color on the middle of the pixels it stands for
		sum := make([]shade, len(pal))
		for _, s := range list {
			i := near(s.c)
			for j := range s.c {
				sum[i].c[j] += s.c[j] * s.n
			}
			sum[i].n += s.n
		}
		for i := kept; i < len(pal); i++ {
			if sum[i].n > 0 {
				for j := range pal[i] {
					pal[i][j] = sum[i].c[j] / sum[i].n
				}
			}
		}
	}
	to := make([][3]byte, 1<<15)
	for i, s := range list {
		q := pal[near(s.c)]
		to[from[i]] = [3]byte{byte(q[0] + 0.5), byte(q[1] + 0.5), byte(q[2] + 0.5)}
	}
	var last uint32 = 1 << 31
	var q [3]byte
	for i := 0; i < len(p); i += 4 {
		k := key(i)
		if k != last {
			last = k
			if fixed[k] {
				q = [3]byte{p[i], p[i+1], p[i+2]}
			} else {
				q = to[bin(k)]
			}
		}
		copy(p[i:], q[:])
	}
}

// soften lowers the resolution of a moving background before anything is drawn on it.
func soften(img *image.RGBA, bw, bh int) {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	for y := 0; y < h; y += bh {
		for x := 0; x < w; x += bw {
			var s [3]int
			n := 0
			for j := y; j < min(y+bh, h); j++ {
				for i := x; i < min(x+bw, w); i++ {
					o := j*img.Stride + i*4
					s[0], s[1], s[2], n = s[0]+int(img.Pix[o]), s[1]+int(img.Pix[o+1]), s[2]+int(img.Pix[o+2]), n+1
				}
			}
			for j := y; j < min(y+bh, h); j++ {
				for i := x; i < min(x+bw, w); i++ {
					o := j*img.Stride + i*4
					img.Pix[o], img.Pix[o+1], img.Pix[o+2] = uint8(s[0]/n), uint8(s[1]/n), uint8(s[2]/n)
				}
			}
		}
	}
}

// split cuts the group with the most color difference in two until there are n groups.
func split(list []shade, n int) [][3]float64 {
	type group struct {
		s     []shade
		axis  int
		score float64
		mean  [3]float64
	}
	weigh := [3]float64{0.5, 1, 0.35}
	look := func(s []shade) group {
		g := group{s: s}
		t := 0.0
		for _, x := range s {
			t += x.n
			for j := range x.c {
				g.mean[j] += x.c[j] * x.n
			}
		}
		for j := range g.mean {
			g.mean[j] /= t
		}
		for j := range g.mean {
			v := 0.0
			for _, x := range s {
				d := x.c[j] - g.mean[j]
				v += d * d * x.n
			}
			if v *= weigh[j]; v > g.score {
				g.score, g.axis = v, j
			}
		}
		return g
	}
	if len(list) == 0 || n < 1 {
		return nil
	}
	gs := []group{look(list)}
	for len(gs) < n {
		b := 0
		for i := range gs {
			if gs[i].score > gs[b].score {
				b = i
			}
		}
		g := gs[b]
		if g.score == 0 || len(g.s) < 2 {
			break
		}
		sort.Slice(g.s, func(i, j int) bool { return g.s[i].c[g.axis] < g.s[j].c[g.axis] })
		k := sort.Search(len(g.s), func(i int) bool { return g.s[i].c[g.axis] > g.mean[g.axis] })
		k = max(1, min(k, len(g.s)-1))
		gs[b] = look(g.s[:k])
		gs = append(gs, look(g.s[k:]))
	}
	out := make([][3]float64, len(gs))
	for i, g := range gs {
		out[i] = g.mean
	}
	return out
}
