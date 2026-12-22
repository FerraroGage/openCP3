package main

import (
	"encoding/hex"
	"testing"
)

// Bytes captured from the official app.
func TestCaptured(t *testing.T) {
	p, _ := hex.DecodeString("504f535420636f6e6e20310d0a5365714e756d6265723d300d0a446174653d313739373833333337343931300d0a0d0a")
	if g := hex.EncodeToString(packFrame(p)); g != "5a0035504f535420636f6e6e20310d0a5365714e756d6265723d300d0a446174653d313739373833333337343931300d0a0d0a5e5a" {
		t.Fatal(g)
	}
	if g := hex.EncodeToString(packFrame([]byte("ab\x5a\x5bcd"))); g != "5a000b61625b015b0263644a5a" {
		t.Fatal(g)
	}
}
