package main

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"
)

const video = "https://www.youtube.com/watch?v=abc&t=75s&list=xyz#part"

func TestRoutes(t *testing.T) {
	for _, u := range []string{video, "https://youtu.be/abc", "https://m.youtube.com/shorts/abc", "https://youtube.com/embed/123", "https://music.youtube.com/watch?v=x"} {
		if !youtubeVideo(u) {
			t.Error(u)
		}
	}
	for _, u := range []string{"https://notyoutube.com/watch?v=x", "https://youtube.com.example.org/watch?v=x", "https://youtube.com/account", "https://youtube.com/redirect?q=x", "https://youtube.com:123/watch?v=x", "https://netflix.com/watch/123", "https://youtu.be/", "https://youtube.com/watch?v=1\r\nX:abc"} {
		if youtubeVideo(u) {
			t.Error(u)
		}
	}
}
func TestSingleUse(t *testing.T) {
	done := make(chan struct{})
	handler := redirectHandler("10.0.0.2", "10.0.0.3:8000", "/unique", video, done)
	for _, tc := range []struct {
		method, ip, path, host string
		want                   int
	}{
		{"GET", "10.0.0.4", "/unique", "10.0.0.3:8000", 404},
		{"GET", "10.0.0.2", "/unique", "other", 404},
		{"HEAD", "10.0.0.2", "/unique", "10.0.0.3:8000", 404},
		{"GET", "10.0.0.2", "/wrong", "10.0.0.3:8000", 404},
		{"GET", "10.0.0.2", "/unique?extra", "10.0.0.3:8000", 404},
		{"GET", "10.0.0.2", "/unique", "10.0.0.3:8000", 302},
		{"GET", "10.0.0.2", "/unique", "10.0.0.3:8000", 404},
	} {
		r := httptest.NewRequest(tc.method, tc.path, nil)
		r.RemoteAddr = tc.ip + ":9000"
		r.Host = tc.host
		out := httptest.NewRecorder()
		handler.ServeHTTP(out, r)
		if out.Code != tc.want || out.Body.Len() != 0 {
			t.Fatal(tc, out.Code)
		}
		if tc.want == 404 && out.Header().Get("Location") != "" {
			t.Fatal("disclosed URL")
		}
	}
	select {
	case <-done:
	default:
		t.Fatal("missing delivery signal")
	}
}
func TestListenerLifecycle(t *testing.T) {
	for _, mode := range []string{"fetch", "timeout", "rejected"} {
		t.Run(mode, func(t *testing.T) {
			var address string
			wait := 2 * time.Second
			if mode == "timeout" {
				wait = 30 * time.Millisecond
			}
			_, err := viaBrowser(net.IPv4(127, 0, 0, 1), "127.0.0.1", video, wait, func(raw string) (string, error) {
				u, e := url.Parse(raw)
				if e != nil {
					t.Fatal(e)
				}
				address = u.Host
				if mode == "rejected" {
					return "", errors.New("TV rejected request")
				}
				if mode == "fetch" {
					client := http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
					res, e := client.Get(raw)
					if e != nil {
						t.Fatal(e)
					}
					defer res.Body.Close()
					b, e := io.ReadAll(res.Body)
					if e != nil || len(b) != 0 || res.StatusCode != 302 || res.Header.Get("Location") != video || res.Header.Get("Cache-Control") != "no-store" || res.Header.Get("Referrer-Policy") != "no-referrer" {
						t.Fatal(res.Status, res.Header)
					}
				}
				return "TV", nil
			})
			if address == "" || (err == nil) != (mode == "fetch") {
				t.Fatal(mode, err)
			}
			if conn, e := net.DialTimeout("tcp", address, time.Second); e == nil {
				conn.Close()
				t.Fatal("listener left open")
			}
		})
	}
}
