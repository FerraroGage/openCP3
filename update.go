package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	version   = "2.8.1"
	repo      = "FerraroGage/openCP3"
	setupName = "openCP3-Setup.exe"
)

var releasesURL = "https://api.github.com/repos/" + repo + "/releases?per_page=10"
var downloadPrefix = "https://github.com/" + repo + "/releases/download/"

type release struct {
	Tag    string `json:"tag_name"`
	Draft  bool   `json:"draft"`
	Notes  string `json:"body"`
	Assets []struct {
		Name   string `json:"name"`
		URL    string `json:"browser_download_url"`
		Digest string `json:"digest"`
	} `json:"assets"`
}

var upd struct {
	sync.Mutex
	latest, state, notes string
	busy, installing     bool
	pct                  int       // download progress
	checked              time.Time // last time GitHub answered
	now                  string    // what is new in the version that is running
}

func updateInfo() map[string]any {
	upd.Lock()
	defer upd.Unlock()
	return map[string]any{"current": version, "latest": upd.latest, "newer": newer(upd.latest, version), "state": upd.state, "notes": upd.notes, "installing": upd.installing, "pct": upd.pct, "now": upd.now}
}

func setUpd(s string) { upd.Lock(); upd.state = s; upd.Unlock() }

// newer compares the numbers in tags like v2.2.0-beta.
func newer(a, b string) bool {
	p := func(s string) (n [3]int) {
		s, _, _ = strings.Cut(strings.TrimPrefix(s, "v"), "-")
		for i, x := range strings.SplitN(s, ".", 3) {
			n[i], _ = strconv.Atoi(x)
		}
		return
	}
	x, y := p(a), p(b)
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

func fetch(url string, limit int64, progress func(int)) ([]byte, error) {
	rq, _ := http.NewRequest("GET", url, nil)
	rq.Header.Set("User-Agent", "openCP3/"+version)
	cl := http.Client{Timeout: 5 * time.Minute}
	r, err := cl.Do(rq)
	if err != nil {
		return nil, errors.New("Couldn't reach GitHub.")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub answered %d.", r.StatusCode)
	}
	var b bytes.Buffer
	part := make([]byte, 64<<10)
	for {
		n, err := r.Body.Read(part)
		b.Write(part[:n])
		if progress != nil && r.ContentLength > 0 {
			progress(int(100 * int64(b.Len()) / r.ContentLength))
		}
		if err == io.EOF {
			return b.Bytes(), nil
		}
		if err != nil || int64(b.Len()) > limit {
			return nil, errors.New("The download was cut off. Try again.")
		}
	}
}

// checkUpdate looks at the repo's releases and, if asked, installs the newest one.
// A download is only run when it comes from this repo and matches the checksum GitHub lists for it.
func checkUpdate(install bool) (err error) {
	upd.Lock()
	for i := 0; upd.busy && !upd.installing && i < 100; i++ { // let a check that is under way finish
		upd.Unlock()
		time.Sleep(100 * time.Millisecond)
		upd.Lock()
	}
	if upd.busy {
		upd.Unlock()
		return nil
	}
	upd.installing, upd.pct = install, 0
	upd.busy = true
	upd.Unlock()
	done := false
	defer func() {
		upd.Lock()
		upd.busy = false
		upd.installing = done && err == nil // stays on until the installer closes this copy
		upd.Unlock()
	}()
	b, err := fetch(releasesURL, 4<<20, nil)
	if err != nil {
		setUpd(err.Error())
		return err
	}
	var rs []release
	if err = json.Unmarshal(b, &rs); err != nil {
		return err
	}
	best, url, sum := version, "", ""
	notes := ""
	now := ""
	for _, r := range rs {
		if v, _, _ := strings.Cut(strings.TrimPrefix(r.Tag, "v"), "-"); v == version && !r.Draft {
			now = r.Notes
		}
		for _, a := range r.Assets {
			if !r.Draft && a.Name == setupName && strings.HasPrefix(a.URL, downloadPrefix) && strings.HasPrefix(a.Digest, "sha256:") && newer(r.Tag, best) {
				best, url, sum, notes = r.Tag, a.URL, strings.TrimPrefix(a.Digest, "sha256:"), r.Notes
			}
		}
	}
	upd.Lock()
	short, _, _ := strings.Cut(strings.TrimPrefix(best, "v"), "-")
	upd.latest, upd.notes, upd.now, upd.checked = short, notes, now, time.Now()
	upd.state = "Up to date"
	if url != "" {
		upd.state = "Version " + upd.latest + " is ready"
	}
	upd.Unlock()
	if url == "" || !install {
		return nil
	}
	setUpd("Downloading " + upd.latest)
	if b, err = fetch(url, 200<<20, func(p int) { upd.Lock(); upd.pct = p; upd.Unlock() }); err != nil {
		setUpd(err.Error())
		return err
	}
	h := sha256.Sum256(b)
	if !strings.EqualFold(hex.EncodeToString(h[:]), sum) {
		err = errors.New("The download didn't match GitHub's checksum, so it wasn't installed.")
		setUpd(err.Error())
		return err
	}
	d := filepath.Join(dataDir(), "update")
	os.MkdirAll(d, 0o755)
	p := filepath.Join(d, setupName)
	if err = os.WriteFile(p, b, 0o755); err != nil {
		return err
	}
	logf("installing %s", best)
	setUpd("Installing " + upd.latest)
	done = true
	if err = runInstaller(p); err != nil { // the installer closes this app and reopens it
		logf("update: %v", err)
		err = errors.New("Windows wouldn't run the update. Install it yourself from the GitHub page.")
		setUpd(err.Error())
	}
	return err
}

// stale is true when it has been a while since the last look at GitHub.
func stale(d time.Duration) bool {
	upd.Lock()
	defer upd.Unlock()
	return time.Since(upd.checked) > d
}

func updateLoop() {
	time.Sleep(10 * time.Second)
	var retry time.Time
	for ; ; time.Sleep(20 * time.Second) {
		if !getCfg().AutoUpdate || time.Now().Before(retry) {
			continue
		}
		if stale(30 * time.Minute) {
			if checkUpdate(false) != nil {
				retry = time.Now().Add(10 * time.Minute)
				continue
			}
		}
		liveMu.RLock()
		closed := time.Since(editorAt) > time.Minute
		liveMu.RUnlock()
		if closed && updateInfo()["newer"] == true { // never while the editor is open: there it's a button
			if checkUpdate(true) != nil {
				retry = time.Now().Add(6 * time.Hour)
			} else {
				retry = time.Now().Add(10 * time.Minute)
			}
		}
	}
}
