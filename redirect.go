package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"
)

// Route only video links. Leave account pages and unrelated sites on the
// encrypted remote connection, and never take a destination from HTTP input.
func youtubeVideo(raw string) bool {
	if !validURL(raw) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Port() != "" {
		return false
	}
	path := strings.Trim(u.Path, "/")
	switch strings.ToLower(u.Hostname()) {
	case "youtu.be":
		return path != "" && !strings.Contains(path, "/")
	case "youtube.com", "www.youtube.com", "m.youtube.com", "music.youtube.com":
		if path == "watch" {
			return u.Query().Get("v") != ""
		}
		kind, id, ok := strings.Cut(path, "/")
		return ok && (kind == "shorts" || kind == "embed" || kind == "live") && id != "" && !strings.Contains(id, "/")
	}
	return false
}

func redirectHandler(tv, host, path, destination string, done chan<- struct{}) http.Handler {
	var used atomic.Bool
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil || ip != tv || r.Host != host || r.Method != http.MethodGet || r.RequestURI != path || !used.CompareAndSwap(false, true) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Location", destination)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Length", "0")
		w.Header().Set("Connection", "close")
		w.WriteHeader(http.StatusFound)
		if http.NewResponseController(w).Flush() == nil {
			close(done)
		}
	})
}

// Bind only to the interface used by the verified Android TV connection.
func viaBrowser(local net.IP, tv, destination string, wait time.Duration, launch func(string) (string, error)) (string, error) {
	if local.To4() == nil || local.IsUnspecified() || !youtubeVideo(destination) {
		return "", errors.New("Invalid browser handoff.")
	}
	var key [24]byte
	if _, err := rand.Read(key[:]); err != nil {
		return "", err
	}
	path := "/" + hex.EncodeToString(key[:])
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: local})
	if err != nil {
		return "", errors.New("Could not start the temporary YouTube redirect.")
	}
	defer listener.Close()
	host := listener.Addr().String()
	done := make(chan struct{})
	server := &http.Server{Handler: redirectHandler(tv, host, path, destination, done), ReadTimeout: 3 * time.Second, WriteTimeout: 3 * time.Second, MaxHeaderBytes: 16384,
		ConnState: func(conn net.Conn, state http.ConnState) {
			if state == http.StateNew && conn.RemoteAddr().(*net.TCPAddr).IP.String() != tv {
				conn.Close()
			}
		}}
	defer server.Close()
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(listener) }()
	timer := time.NewTimer(wait)
	defer timer.Stop()
	model, err := launch("http://" + host + path)
	if err != nil {
		return "", err
	}
	select {
	case <-done:
		return model, nil
	case <-stopped:
		return "", errors.New("The temporary redirect stopped unexpectedly.")
	case <-timer.C:
		return "", errors.New("TV did not reach this computer. Check local network access or use Send directly to TV.")
	}
}
