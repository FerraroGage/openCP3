package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, x := range []struct {
		a, b string
		want bool
	}{{"v2.2.1-beta", "2.2.0", true}, {"v2.2.0-beta", "2.2.0", false}, {"v2.10.0", "2.9.9", true}, {"v2.1.0-beta", "2.2.0", false}, {"", "2.2.0", false}} {
		if newer(x.a, x.b) != x.want {
			t.Errorf("newer(%q,%q) != %v", x.a, x.b, x.want)
		}
	}
}

func TestUpdateChecksum(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())
	body, digest := "installer", ""
	var base string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/list" {
			fmt.Fprintf(w, `[{"tag_name":"v9.0.0","assets":[{"name":%q,"browser_download_url":"%s/dl/x","digest":"sha256:%s"}]}]`, setupName, base, digest)
			return
		}
		fmt.Fprint(w, body)
	}))
	defer s.Close()
	base = s.URL
	ou, op := releasesURL, downloadPrefix
	defer func() { releasesURL, downloadPrefix = ou, op }()
	releasesURL, downloadPrefix = base+"/list", base+"/dl/"
	digest = strings.Repeat("0", 64)
	if checkUpdate(true) == nil {
		t.Fatal("installed a file with the wrong checksum")
	}
	h := sha256.Sum256([]byte(body))
	digest = hex.EncodeToString(h[:])
	if err := checkUpdate(true); err != nil {
		t.Fatal(err)
	}
	downloadPrefix = "https://github.com/other/"
	upd.latest = ""
	checkUpdate(false)
	if upd.latest != version {
		t.Fatal("accepted a file from another address")
	}
}
