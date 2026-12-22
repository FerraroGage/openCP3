package main

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// CPU temperature needs a driver, which this app doesn't have. Argus (a task manager) does, and can
// share its readings with other programs once "Allow AI clients" is on in its settings. This starts
// Argus' own bridge (argus.exe --mcp) and asks it for the current numbers. It only reads.
var argus struct {
	sync.Mutex
	v     map[string]float64
	state string // "", "missing", "ok", or what Argus said instead of an answer
	at    time.Time
}

func argusPath() string {
	if p := os.Getenv("ARGUS_EXE"); p != "" {
		return p
	}
	return filepath.Join(os.Getenv("ProgramFiles"), "Argus", "argus.exe")
}

func needsArgus() bool {
	for _, l := range getCfg().Layouts {
		for _, w := range l.Widgets {
			if t := w.Type + w.Text; strings.Contains(t, "cputemp") || strings.Contains(t, "cpupower") || strings.Contains(t, "cpuclock") {
				return true
			}
		}
	}
	return false
}

func setArgus(state string, v map[string]float64) {
	argus.Lock()
	argus.state, argus.v, argus.at = state, v, time.Now()
	argus.Unlock()
}

func argusState() string {
	argus.Lock()
	defer argus.Unlock()
	return argus.state
}

// argusAdd fills in readings nothing else supplied.
func argusAdd(v map[string]float64) {
	argus.Lock()
	defer argus.Unlock()
	if time.Since(argus.at) > 12*time.Second {
		return
	}
	for k, x := range argus.v {
		if _, ok := v[k]; !ok {
			v[k] = x
		}
	}
}

func argusLoop() {
	for ; ; time.Sleep(5 * time.Second) {
		if !needsArgus() {
			continue
		}
		if _, err := os.Stat(argusPath()); err != nil {
			setArgus("missing", nil)
			time.Sleep(20 * time.Second)
			continue
		}
		cmd := exec.Command(argusPath(), "--mcp")
		quiet(cmd)
		in, err1 := cmd.StdinPipe()
		out, err2 := cmd.StdoutPipe()
		if err1 != nil || err2 != nil || cmd.Start() != nil {
			setArgus("Argus would not start its bridge.", nil)
			continue
		}
		argusTalk(in, out)
		in.Close()
		t := time.AfterFunc(3*time.Second, func() { cmd.Process.Kill() })
		cmd.Wait()
		t.Stop()
	}
}

func argusTalk(in io.Writer, out io.Reader) {
	lines := make(chan []byte)
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		defer close(lines)
		r := bufio.NewReaderSize(out, 1<<16)
		for {
			b, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			select {
			case lines <- b:
			case <-stop:
				return
			}
		}
	}()
	ask := func(id int, method, params string) ([]byte, bool) {
		m := `{"jsonrpc":"2.0",`
		if id > 0 {
			m += `"id":1,`
		}
		if _, err := io.WriteString(in, m+`"method":"`+method+`","params":`+params+"}\n"); err != nil {
			return nil, false
		}
		if id == 0 {
			return nil, true
		}
		select {
		case b, ok := <-lines:
			return b, ok
		case <-time.After(8 * time.Second):
			return nil, false
		}
	}
	if _, ok := ask(1, "initialize", `{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"openCP3","version":"`+version+`"}}`); !ok {
		return
	}
	ask(0, "notifications/initialized", "{}")
	for needsArgus() {
		b, ok := ask(1, "tools/call", `{"name":"get_overview","arguments":{}}`)
		if !ok {
			return
		}
		v, msg := parseArgus(b)
		setArgus(msg, v)
		wait := 2 * time.Second
		if msg != "ok" {
			wait = 5 * time.Second
		}
		time.Sleep(wait)
	}
}

func parseArgus(b []byte) (map[string]float64, string) {
	var r struct {
		Error  *struct{ Message string }
		Result struct {
			IsError bool
			Content []struct{ Text string }
		}
	}
	if json.Unmarshal(b, &r) != nil {
		return nil, "Argus answered in a form openCP3 can't read."
	}
	if r.Error != nil {
		return nil, r.Error.Message
	}
	if len(r.Result.Content) == 0 {
		return nil, "Argus sent an empty answer."
	}
	text := r.Result.Content[0].Text
	if r.Result.IsError {
		return nil, strings.TrimSpace(text)
	}
	var o struct {
		CPU struct {
			ClockMHz, PackageCelsius, PackageWatts *float64
		}
	}
	if json.Unmarshal([]byte(text), &o) != nil {
		return nil, "Argus answered in a form openCP3 can't read."
	}
	v := map[string]float64{}
	for k, p := range map[string]*float64{"cputemp": o.CPU.PackageCelsius, "cpupower": o.CPU.PackageWatts, "cpuclock": o.CPU.ClockMHz} {
		if p != nil && *p > 0 {
			v[k] = *p
		}
	}
	if _, ok := v["cputemp"]; !ok {
		return v, "Argus is sharing, but it has no CPU temperature either."
	}
	return v, "ok"
}
