package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"github.com/grandcat/zeroconf"
	"io"
	"net"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type request struct {
	Op, TV, Fingerprint, URL, Code string
	Direct                         bool
}
type result map[string]any

func validIP(s string) bool {
	ip, e := netip.ParseAddr(s)
	return e == nil && ip.Is4() && ip.IsPrivate()
}
func validURL(raw string) bool {
	u, e := url.Parse(raw)
	return e == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil && len(raw) <= 32768 && !strings.ContainsAny(raw, " \\")
}
func discover() []string {
	list := []string{}
	resolver, e := zeroconf.NewResolver(zeroconf.SelectIPTraffic(zeroconf.IPv4))
	if e != nil {
		return list
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2500*time.Millisecond)
	defer cancel()
	entries := make(chan *zeroconf.ServiceEntry, 16)
	if resolver.Browse(ctx, "_androidtvremote2._tcp", "local.", entries) != nil {
		return list
	}
	found := map[string]bool{}
	for {
		select {
		case entry, ok := <-entries:
			if !ok {
				sort.Strings(list)
				return list
			}
			for _, ip := range entry.AddrIPv4 {
				if s := ip.String(); validIP(s) && !found[s] {
					list = append(list, s)
					found[s] = true
				}
			}
		case <-ctx.Done():
			sort.Strings(list)
			return list
		}
	}
}
func readRequest(in io.Reader) (request, error) {
	var r request
	var n uint32
	if e := binary.Read(in, binary.NativeEndian, &n); e != nil {
		return r, e
	}
	if n > 256000 {
		return r, errors.New("message too large")
	}
	data := make([]byte, n)
	if _, e := io.ReadFull(in, data); e != nil {
		return r, e
	}
	return r, json.Unmarshal(data, &r)
}
func reply(out io.Writer, data result) error {
	b, e := json.Marshal(data)
	if e != nil {
		return e
	}
	if e = binary.Write(out, binary.NativeEndian, uint32(len(b))); e != nil {
		return e
	}
	_, e = out.Write(b)
	return e
}
func handle(root string, r request, in io.Reader, out io.Writer) (result, error) {
	if r.Op == "discover" {
		return result{"devices": discover()}, nil
	}
	if r.Op == "forget" {
		e := os.Remove(filepath.Join(root, "remote.pem"))
		if os.IsNotExist(e) {
			e = nil
		}
		return result{"removed": true}, e
	}
	if !validIP(r.TV) {
		return nil, errors.New("Enter the private IPv4 address from TV network settings.")
	}
	switch r.Op {
	case "pair", "check":
		r.URL = ""
	case "send":
		if !validURL(r.URL) {
			return nil, errors.New("Choose an HTTP or HTTPS address without credentials (32 KB max).")
		}
	default:
		return nil, errors.New("Unknown operation.")
	}
	pairing := r.Op == "pair"
	cert, e := identity(root, pairing)
	if e != nil {
		return nil, e
	}
	if pairing {
		c, e := dial(r.TV, cert, "")
		if e != nil {
			return nil, e
		}
		defer c.Close()
		if e = c.begin(); e != nil {
			return nil, e
		}
		if e = reply(out, result{"waiting": true}); e != nil {
			return nil, e
		}
		next, e := readRequest(in)
		if e != nil || next.Op != "confirm" {
			return nil, errors.New("Pairing cancelled.")
		}
		if e = c.finish(cert, strings.TrimSpace(next.Code)); e != nil {
			return nil, e
		}
		r.Fingerprint = c.pin
		c.Close()
	}
	if len(r.Fingerprint) != 64 {
		return nil, errors.New("Pair the TV first.")
	}
	c, e := dial(r.TV, cert, r.Fingerprint)
	if e != nil {
		return nil, e
	}
	defer c.Close()
	var model string
	if !r.Direct && youtubeVideo(r.URL) {
		model, e = viaBrowser(c.LocalAddr().(*net.TCPAddr).IP, r.TV, r.URL, 18*time.Second, c.launch)
	} else {
		model, e = c.launch(r.URL)
	}
	if e != nil {
		return nil, e
	}
	return result{"model": model, "tv": r.TV, "fingerprint": r.Fingerprint, "sent": r.Op == "send"}, nil
}
func serve(in io.Reader, out io.Writer, root string) error {
	r, e := readRequest(in)
	if e != nil {
		return e
	}
	data, e := handle(root, r, in, out)
	if e != nil {
		return reply(out, result{"error": e.Error()})
	}
	return reply(out, data)
}
