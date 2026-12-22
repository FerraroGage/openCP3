package main

import "testing"

func TestParseArgus(t *testing.T) {
	v, s := parseArgus([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"{\"cpu\":{\"name\":\"x\",\"clockMHz\":4650,\"packageCelsius\":46.5,\"packageWatts\":null}}"}],"isError":false}}`))
	if s != "ok" || v["cputemp"] != 46.5 || v["cpuclock"] != 4650 || len(v) != 2 {
		t.Fatal(v, s)
	}
	v, s = parseArgus([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"AI access is turned off in Argus."}],"isError":true}}`))
	if v != nil || s != "AI access is turned off in Argus." {
		t.Fatal(v, s)
	}
	if _, s = parseArgus([]byte("junk")); s == "ok" {
		t.Fatal("took junk")
	}
}
