package main

import (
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
	version   = "2.5.0"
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
	busy                 bool
}

func updateInfo() map[string]any {
	upd.Lock()
	defer upd.Unlock()
	return map[string]any{"current": version, "latest": upd.latest, "newer": newer(upd.latest, version), "state": upd.state, "notes": upd.notes}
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

func fetch(url string, limit int64) ([]byte, error) {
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
	return io.ReadAll(io.LimitReader(r.Body, limit))
}

// checkUpdate looks at the repo's releases and, if asked, installs the newest one.
// A download is only run when it comes from this repo and matches the checksum GitHub lists for it.
func checkUpdate(install bool) error {
	upd.Lock()
	if upd.busy {
		upd.Unlock()
		return nil
	}
	upd.busy = true
	upd.Unlock()
	defer func() { upd.Lock(); upd.busy = false; upd.Unlock() }()
	b, err := fetch(releasesURL, 4<<20)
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
	for _, r := range rs {
		for _, a := range r.Assets {
			if !r.Draft && a.Name == setupName && strings.HasPrefix(a.URL, downloadPrefix) && strings.HasPrefix(a.Digest, "sha256:") && newer(r.Tag, best) {
				best, url, sum, notes = r.Tag, a.URL, strings.TrimPrefix(a.Digest, "sha256:"), r.Notes
			}
		}
	}
	upd.Lock()
	upd.latest, upd.notes = strings.TrimPrefix(best, "v"), notes
	upd.state = "Up to date"
	if url != "" {
		upd.state = "Version " + upd.latest + " is ready"
	}
	upd.Unlock()
	if url == "" || !install {
		return nil
	}
	setUpd("Downloading " + best)
	if b, err = fetch(url, 200<<20); err != nil {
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
	setUpd("Installing " + best)
	if err = runInstaller(p); err != nil { // the installer closes this app and reopens it
		logf("update: %v", err)
		err = errors.New("Windows wouldn't run the update. Install it yourself from the GitHub page.")
		setUpd(err.Error())
	}
	return err
}

func updateLoop() {
	time.Sleep(time.Minute)
	for {
		if getCfg().AutoUpdate {
			checkUpdate(false)
			for i := 0; i < 24*60; i++ { // install once the editor is closed
				liveMu.RLock()
				idle := time.Since(editorAt) > 2*time.Minute
				liveMu.RUnlock()
				if updateInfo()["newer"] == true && idle && getCfg().AutoUpdate {
					if checkUpdate(true) != nil {
						time.Sleep(6 * time.Hour)
					}
				}
				time.Sleep(time.Minute)
			}
		}
		time.Sleep(time.Hour)
	}
}
