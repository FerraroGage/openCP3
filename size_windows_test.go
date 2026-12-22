package main

import "testing"
import "unsafe"

func TestSizes(t *testing.T) {
	if s := unsafe.Sizeof(dcb{}); s != 28 {
		t.Fatal("DCB", s)
	}
	if s := unsafe.Sizeof(notifyIcon{}); s != 976 {
		t.Fatal("NOTIFYICONDATA", s)
	}
}

const _ = uint(28-unsafe.Sizeof(dcb{})) + uint(unsafe.Sizeof(dcb{})-28)
const _ = uint(976-unsafe.Sizeof(notifyIcon{})) + uint(unsafe.Sizeof(notifyIcon{})-976)
