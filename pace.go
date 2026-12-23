package main

import (
	"slices"
	"time"
)

// pacer decides how soon the next picture may go out. It creeps up in speed while the cooler answers
// quickly and backs off as soon as answers take longer than they should.
type pacer struct {
	every time.Duration // time from one picture to the next
	quick float64       // usual milliseconds for a small, unhurried send
	size  float64       // most bytes for a picture while things move

	// for the log
	from    time.Time
	took    []time.Duration
	bytes   int
	perSec  map[int64]int
	stopped int
}

const (
	paceBest  = 100 * time.Millisecond // ten a second. Faster made the screen flash white
	paceWorst = 1500 * time.Millisecond
)

func newPacer() *pacer { return &pacer{every: 200 * time.Millisecond, size: 30 << 10} }

// sent takes in how long a picture of n bytes took.
func (p *pacer) sent(d time.Duration, n int, moving bool) {
	ms := float64(d.Microseconds()) / 1000
	perKB := ms / (float64(n)/1024 + 8) // a picture has a fixed cost too, about that of 8 KB
	if p.quick == 0 || perKB < p.quick {
		p.quick = perKB
	}
	p.quick *= 1.002 // forget slowly, in case the first ones were lucky
	if perKB > p.quick*2.5 && ms > 60 {
		p.every = min(p.every*5/4, paceWorst)
	} else {
		p.every = max(p.every*94/100, paceBest)
	}
	p.every = max(p.every, min(d*3/2, paceWorst))
	if moving { // smaller pictures keep motion going when sending takes long
		if ms > 130 {
			p.size = max(p.size*0.92, 14<<10)
		} else if ms < 80 {
			p.size = min(p.size*1.04, 70<<10)
		}
	}
	p.took = append(p.took, d)
	p.bytes += n
	if p.perSec == nil {
		p.perSec = map[int64]int{}
	}
	p.perSec[time.Now().Unix()]++
}

// failed is for a picture the cooler accepted and then choked on.
func (p *pacer) failed() { p.every = min(max(p.every*2, 500*time.Millisecond), paceWorst); p.stopped++ }

// report writes a line a minute about how it is going, only while pictures keep changing.
func (p *pacer) report(limit int) {
	if p.from.IsZero() {
		p.from = time.Now()
	}
	if time.Since(p.from) < time.Minute {
		return
	}
	if n := len(p.took); n > 90 {
		slices.Sort(p.took)
		var per []int
		for s := p.from.Unix() + 1; s < time.Now().Unix(); s++ {
			per = append(per, p.perSec[s])
		}
		slices.Sort(per)
		logf("pace: %d pictures in a minute, %d to %d a second, usually %d. Sending took %d ms, slowest %d ms. %d KB each, limit %d KB, now every %d ms",
			n, per[len(per)/20], per[len(per)*19/20], per[len(per)/2], p.took[n/2].Milliseconds(), p.took[n-1].Milliseconds(), p.bytes/n>>10, limit>>10, p.every.Milliseconds())
	}
	p.from, p.took, p.bytes, p.perSec, p.stopped = time.Now(), p.took[:0], 0, nil, 0
}
