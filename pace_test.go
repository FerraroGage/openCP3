package main

import (
	"testing"
	"time"
)

func TestPacer(t *testing.T) {
	p := newPacer()
	for i := 0; i < 60; i++ {
		p.sent(50*time.Millisecond, 20<<10, true)
	}
	if p.every != paceBest {
		t.Fatal("a quick cooler should get full speed, not", p.every)
	}
	for i := 0; i < 15; i++ { // it falls behind
		p.sent(400*time.Millisecond, 20<<10, true)
	}
	if p.every < 600*time.Millisecond || p.size > 25<<10 {
		t.Fatal("didn't ease off:", p.every, p.size)
	}
	for i := 0; i < 80; i++ {
		p.sent(50*time.Millisecond, 14<<10, true)
	}
	if p.every > 120*time.Millisecond {
		t.Fatal("didn't recover:", p.every)
	}
}
