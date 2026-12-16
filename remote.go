package main

import (
	"bufio"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	w "google.golang.org/protobuf/encoding/protowire"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

// Only implement the pairing and app-link messages used by CeDe.
type frame []byte

func (f frame) num(n w.Number, v uint64) frame {
	return w.AppendVarint(w.AppendTag(f, n, w.VarintType), v)
}
func (f frame) sub(n w.Number, v []byte) frame {
	return w.AppendBytes(w.AppendTag(f, n, w.BytesType), v)
}
func (f frame) str(n w.Number, s string) frame { return f.sub(n, []byte(s)) }
func (f frame) field(n w.Number) (frame, uint64) {
	for len(f) > 0 {
		tag, kind, l := w.ConsumeTag(f)
		if l < 0 {
			break
		}
		f = f[l:]
		if tag == n {
			switch kind {
			case w.BytesType:
				b, k := w.ConsumeBytes(f)
				if k >= 0 {
					return b, 0
				}
			case w.VarintType:
				v, k := w.ConsumeVarint(f)
				if k >= 0 {
					return nil, v
				}
			}
			break
		}
		l = w.ConsumeFieldValue(tag, kind, f)
		if l < 0 {
			break
		}
		f = f[l:]
	}
	return nil, 0
}
func (f frame) get(n w.Number) frame  { b, _ := f.field(n); return b }
func (f frame) val(n w.Number) uint64 { _, v := f.field(n); return v }

type link struct {
	*tls.Conn
	reader *bufio.Reader
	pin    string
}

func (c *link) send(f frame) error {
	_, e := c.Write(append(binary.AppendUvarint(nil, uint64(len(f))), f...))
	return e
}
func (c *link) read() (frame, error) {
	size, e := binary.ReadUvarint(c.reader)
	if e != nil {
		return nil, e
	}
	if size == 0 || size > 1048576 {
		return nil, errors.New("invalid remote message")
	}
	f := make(frame, size)
	_, e = io.ReadFull(c.reader, f)
	return f, e
}
func identity(root string, create bool) (tls.Certificate, error) {
	path := filepath.Join(root, "remote.pem")
	data, e := os.ReadFile(path)
	if os.IsNotExist(e) && create {
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return tls.Certificate{}, err
		}
		now := time.Now()
		cert := &x509.Certificate{SerialNumber: big.NewInt(now.UnixNano()), Subject: pkix.Name{CommonName: "CeDe Remote"}, NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(10, 0, 0), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
		der, err := x509.CreateCertificate(rand.Reader, cert, cert, &key.PublicKey, key)
		if err != nil {
			return tls.Certificate{}, err
		}
		data = append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})...)
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return tls.Certificate{}, err
		}
		_, e = file.Write(data)
		if err = file.Close(); e == nil {
			e = err
		}
	}
	if e != nil {
		return tls.Certificate{}, errors.New("Pair your TV first.")
	}
	return tls.X509KeyPair(data, data)
}

func dial(tv string, cert tls.Certificate, pin string) (*link, error) {
	port := "6466"
	if pin == "" {
		port = "6467"
	}
	// Android TV uses self-signed certificates. Bind the first key to the TV
	// code during pairing and require the same public key on all later calls.
	var actual string
	cfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12, InsecureSkipVerify: true,
		VerifyConnection: func(s tls.ConnectionState) error {
			if len(s.PeerCertificates) == 0 {
				return errors.New("missing TV identity")
			}
			actual = fmt.Sprintf("%x", sha256.Sum256(s.PeerCertificates[0].RawSubjectPublicKeyInfo))
			if pin != "" && pin != actual {
				return errors.New("TV identity changed. Verify the address and pair again.")
			}
			return nil
		}}
	conn, e := tls.DialWithDialer(&net.Dialer{Timeout: 6 * time.Second}, "tcp", net.JoinHostPort(tv, port), cfg)
	if e != nil {
		return nil, e
	}
	conn.SetDeadline(time.Now().Add(10 * time.Second))
	return &link{conn, bufio.NewReader(conn), actual}, nil
}

func (c *link) exchange(tag, ack w.Number, body frame) error {
	if e := c.send(frame{}.num(1, 2).num(2, 200).sub(tag, body)); e != nil {
		return e
	}
	msg, e := c.read()
	if e != nil {
		return e
	}
	if msg.val(2) != 200 || msg.get(ack) == nil {
		return errors.New("Pairing rejected. Request another code.")
	}
	return nil
}
func (c *link) begin() error {
	if e := c.exchange(10, 11, frame{}.str(1, "atvremote").str(2, "CeDe Remote")); e != nil {
		return e
	}
	options := frame{}.sub(1, frame{}.num(1, 3).num(2, 6))
	if e := c.exchange(20, 20, options.num(3, 1)); e != nil {
		return e
	}
	return c.exchange(30, 31, options.num(2, 1))
}
func (c *link) finish(cert tls.Certificate, code string) error {
	invalid := errors.New("Check the six characters on your TV and request a new code.")
	b, e := hex.DecodeString(code)
	if e != nil || len(b) != 3 {
		return invalid
	}
	peer, ok := c.ConnectionState().PeerCertificates[0].PublicKey.(*rsa.PublicKey)
	if !ok {
		return errors.New("Unsupported TV certificate.")
	}
	key, ok := cert.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return invalid
	}
	h := sha256.New()
	for _, pub := range []*rsa.PublicKey{&key.PublicKey, peer} {
		h.Write(pub.N.Bytes())
		h.Write(big.NewInt(int64(pub.E)).Bytes())
	}
	h.Write(b[1:])
	secret := h.Sum(nil)
	if secret[0] != b[0] {
		return invalid
	}
	c.SetDeadline(time.Now().Add(8 * time.Second))
	return c.exchange(40, 41, frame{}.sub(1, secret))
}

func (c *link) launch(url string) (string, error) {
	var model string
	var sent, active bool
	var features uint64
	for {
		msg, err := c.read()
		if err != nil {
			var timeout net.Error
			if sent && errors.As(err, &timeout) && timeout.Timeout() {
				return model, nil
			}
			return "", err
		}
		switch {
		case msg.get(3) != nil:
			return "", errors.New("The TV rejected the request. Check that a browser is installed.")
		case msg.get(1) != nil:
			cfg := msg.get(1)
			model = string(cfg.get(2).get(1))
			features = cfg.val(1) & (512 | 32 | 2 | 1)
			if features&512 == 0 {
				return "", errors.New("TV does not advertise app links.")
			}
			info := frame{}.num(3, 1).str(4, "1").str(5, "atvremote").str(6, "1.0.0")
			err = c.send(frame{}.sub(1, frame{}.num(1, features).sub(2, info)))
		case msg.get(2) != nil:
			err = c.send(frame{}.sub(2, frame{}.num(1, features)))
			active = true
		case msg.get(8) != nil:
			err = c.send(frame{}.sub(9, frame{}.num(1, msg.get(8).val(1))))
		case msg.get(40) != nil && active && !sent:
			if url == "" {
				return model, nil
			}
			err = c.send(frame{}.sub(90, frame{}.str(1, url)))
			sent = true
			// A launch has no positive acknowledgement. Listen for immediate errors.
			c.SetReadDeadline(time.Now().Add(1200 * time.Millisecond))
		}
		if err != nil {
			return "", err
		}
	}
}
