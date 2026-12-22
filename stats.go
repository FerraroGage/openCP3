package main

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Proc struct {
	Name string
	CPU  float64
}

// NaN-free "missing" marker: a metric that is absent from the map has no sensor.
type Snapshot struct {
	V     map[string]float64
	Hist  map[string][]float64
	Procs []Proc
}

var (
	statMu    sync.RWMutex
	snap      = Snapshot{V: map[string]float64{}, Hist: map[string][]float64{}}
	wantProcs bool
)

func getSnap() Snapshot { statMu.RLock(); defer statMu.RUnlock(); return snap }

func statLoop() {
	for n := 0; ; n++ {
		v := map[string]float64{}
		readSystem(v)
		if n%2 == 0 {
			readLHM()
		}
		lhmMu.Lock()
		for k, x := range lhm {
			if _, ok := v[k]; !ok {
				v[k] = x
			}
		}
		lhmMu.Unlock()
		argusAdd(v)
		statMu.RLock()
		old, wp := snap, wantProcs
		statMu.RUnlock()
		h := map[string][]float64{}
		for k, x := range v {
			o := old.Hist[k]
			if len(o) >= 60 {
				o = o[len(o)-59:]
			}
			h[k] = append(append([]float64{}, o...), x)
		}
		pr := old.Procs
		if wp && n%2 == 0 {
			pr = topProcs()
		}
		statMu.Lock()
		snap = Snapshot{v, h, pr}
		statMu.Unlock()
		time.Sleep(time.Second)
	}
}

var (
	lhmMu     sync.Mutex
	lhm       = map[string]float64{}
	lhmClient = http.Client{Timeout: 700 * time.Millisecond}
	numRe     = regexp.MustCompile(`-?\d+([.,]\d+)?`)
)

type FanSensor struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	RPM  float64 `json:"rpm"`
}

var lhmFans []FanSensor

func fanList() []FanSensor {
	lhmMu.Lock()
	defer lhmMu.Unlock()
	return append([]FanSensor{}, lhmFans...)
}

type lhmNode struct {
	Text, Value, SensorId, Type string
	Children                    []lhmNode
}

// CPU temperature needs a driver, so it is read from LibreHardwareMonitor's local web page when that is running.
func readLHM() {
	out := map[string]float64{}
	var fans []FanSensor
	if r, err := lhmClient.Get("http://127.0.0.1:8085/data.json"); err == nil {
		var root lhmNode
		if json.NewDecoder(r.Body).Decode(&root) == nil {
			lhmParse(root, out, &fans)
		}
		r.Body.Close()
	}
	pickFans(fans, out)
	lhmMu.Lock()
	lhm, lhmFans = out, fans
	lhmMu.Unlock()
}

// pickFans fills in "pump" and "fan" from the header names, plus one entry per sensor for manual choice.
func pickFans(fans []FanSensor, out map[string]float64) {
	for _, f := range fans {
		out["fan:"+f.ID] = f.RPM
		t := strings.ToLower(f.Name)
		if strings.Contains(t, "pump") {
			if f.RPM >= out["pump"] {
				out["pump"] = f.RPM
			}
		} else if strings.Contains(t, "cpu") && f.RPM > out["fan"] {
			out["fan"] = f.RPM
		}
	}
}

func lhmParse(n lhmNode, out map[string]float64, fans *[]FanSensor) {
	id := strings.ToLower(n.SensorId)
	if strings.Contains(id, "/fan/") && !strings.Contains(id, "gpu") {
		if m := numRe.FindString(n.Value); m != "" {
			x, _ := strconv.ParseFloat(strings.Replace(m, ",", ".", 1), 64)
			*fans = append(*fans, FanSensor{n.SensorId, n.Text, x})
		}
	}
	if strings.Contains(id, "/temperature/") {
		if m := numRe.FindString(n.Value); m != "" {
			x, _ := strconv.ParseFloat(strings.Replace(m, ",", ".", 1), 64)
			t := strings.ToLower(n.Text)
			if x > 0 {
				if strings.Contains(id, "cpu/") {
					_, have := out["cputemp"]
					if !have || strings.Contains(t, "tctl") || strings.Contains(t, "package") {
						out["cputemp"] = x
					}
				} else if strings.HasPrefix(id, "/gpu") && t == "gpu core" {
					out["gputemp"] = x
				}
			}
		}
	}
	for _, c := range n.Children {
		lhmParse(c, out, fans)
	}
}
