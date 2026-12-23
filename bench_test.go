package main

import "testing"

func BenchmarkFrame(b *testing.B) {
	cfgMu.Lock()
	cfg = defaults()
	cfgMu.Unlock()
	for _, l := range templates() {
		c := defaults()
		c.Layouts = []Layout{l}
		b.Run(l.Name+"/draw", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				renderAs(&c, true)
			}
		})
		img := renderAs(&c, true)
		b.Run(l.Name+"/pack", func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				encodeSmall(img, false, 36<<10)
			}
		})
	}
}
