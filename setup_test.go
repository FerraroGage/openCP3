package main

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSetupPage(t *testing.T) {
	var got string
	h := setupHandler("x", func(a ...string) error { got = strings.Join(a, " "); return nil })
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/install?desktop=1", nil))
	if w.Code != 403 || got != "" {
		t.Fatal("a page from elsewhere could start the install")
	}
	r := httptest.NewRequest("POST", "/install?desktop=1", nil)
	r.Header.Set("X-Cooler-Screen", "1")
	w = httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || got != "/S /window /desktop" {
		t.Fatal(w.Code, got)
	}
}
