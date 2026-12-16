package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"os"
	"testing"
)

func TestAddress(t *testing.T) {
	if !validIP("10.0.0.1") || validIP("127.0.0.1") || validIP("1.1.1.1") || validIP("10.1.1.1:5555") {
		t.Fatal("invalid LAN address policy")
	}
}
func TestLinks(t *testing.T) {
	for _, s := range []string{"file:///a", "intent://example.org", "https://a:b@example.org", "https://example.org/\n", "https://", "javascript:1"} {
		if validURL(s) {
			t.Fatal(s)
		}
	}
	url := "https://example.org/a?b=1&c=2#fragment"
	if !validURL(url) || string(frame{}.sub(90, frame{}.str(1, url)).get(90).get(1)) != url {
		t.Fatal("link changed")
	}
}
func TestWire(t *testing.T) {
	var input, output bytes.Buffer
	reply(&input, result{"op": "send", "tv": "10.1.1.1", "url": "file:///a"})
	if e := serve(&input, &output, t.TempDir()); e != nil {
		t.Fatal(e)
	}
	var r result
	if int(binary.NativeEndian.Uint32(output.Bytes())) != output.Len()-4 || json.Unmarshal(output.Bytes()[4:], &r) != nil || r["error"] == nil {
		t.Fatal(output.String())
	}
}
func TestIdentity(t *testing.T) {
	root := t.TempDir()
	a, e := identity(root, true)
	if e != nil {
		t.Fatal(e)
	}
	b, e := identity(root, false)
	if e != nil || !bytes.Equal(a.Certificate[0], b.Certificate[0]) {
		t.Fatal("key changed")
	}
	if _, e := handle(root, request{Op: "forget"}, nil, nil); e != nil {
		t.Fatal(e)
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 0 {
		t.Fatal("key retained")
	}
}
func TestEmptyMessage(t *testing.T) {
	if (frame{0x12, 0}).get(2) == nil {
		t.Fatal("empty active request")
	}
	if (frame{0x12, 0xff}).get(2) != nil {
		t.Fatal("invalid length")
	}
}
