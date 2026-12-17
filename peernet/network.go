package peernet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"bicameral-protocol/protocol"
)

type Remote struct {
	URL, Fingerprint string
	Actors           []string
}
type Config struct {
	Listen, Mesh, Cert, Key string
	LocalActors             []string
	Peers                   []Remote
	WideProofs              bool `json:",omitempty"`
}
type access interface {
	Dispatch(args []string) (any, error)
	ApplyShared(mesh string, batch []protocol.Event, actors []string) (int, error)
}
type sharingRequest struct {
	Have       []string
	WideProofs bool `json:",omitempty"`
}

func Load(path string) (Config, error) {
	var c Config
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	err = readJSON(f, 128<<10, &c)
	return c, err
}

func readJSON(src io.Reader, limit int64, into any) error {
	raw, err := io.ReadAll(io.LimitReader(src, limit+1))
	if err != nil {
		return err
	}
	if int64(len(raw)) > limit {
		return fmt.Errorf("message too large")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if err = d.Decode(into); err != nil {
		return err
	}
	if d.Decode(new(json.RawMessage)) != io.EOF {
		return fmt.Errorf("expected a single JSON document")
	}
	return nil
}
func pin(cert *x509.Certificate) string {
	sum := sha256.Sum256(cert.Raw)
	return hex.EncodeToString(sum[:])
}
func validCert(s tls.ConnectionState, pins map[string]Remote) (Remote, error) {
	if len(s.PeerCertificates) != 1 {
		return Remote{}, fmt.Errorf("expected one peer certificate")
	}
	cert := s.PeerCertificates[0]
	if now := time.Now(); now.Before(cert.NotBefore) || now.After(cert.NotAfter) {
		return Remote{}, fmt.Errorf("peer certificate expired or not yet valid")
	}
	p, ok := pins[pin(cert)]
	if !ok {
		return Remote{}, fmt.Errorf("unrecognized peer certificate")
	}
	return p, nil
}
func peers(c Config) (map[string]Remote, error) {
	if c.Listen == "" || c.Mesh == "" || len(c.Peers) == 0 || len(c.Peers) > 32 || len(c.LocalActors) == 0 {
		return nil, fmt.Errorf("incomplete peer network configuration")
	}
	pins := map[string]Remote{}
	actors := map[string]bool{}
	claim := func(a string) error {
		if a == "" || actors[a] {
			return fmt.Errorf("invalid or repeatedly assigned actor")
		}
		actors[a] = true
		return nil
	}
	for _, a := range c.LocalActors {
		if err := claim(a); err != nil {
			return nil, err
		}
	}
	for _, p := range c.Peers {
		u, err := url.Parse(p.URL)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
			return nil, fmt.Errorf("peer URL must be an HTTPS origin")
		}
		raw, err := hex.DecodeString(p.Fingerprint)
		if err != nil || len(raw) != 32 || hex.EncodeToString(raw) != p.Fingerprint || pins[p.Fingerprint].URL != "" || len(p.Actors) == 0 {
			return nil, fmt.Errorf("invalid or duplicate peer identity")
		}
		for _, a := range p.Actors {
			if err := claim(a); err != nil {
				return nil, err
			}
		}
		pins[p.Fingerprint] = p
	}
	return pins, nil
}

func Run(ctx context.Context, c Config, store access) error {
	pins, err := peers(c)
	if err != nil {
		return err
	}
	pair, err := tls.LoadX509KeyPair(c.Cert, c.Key)
	if err != nil {
		return err
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return err
	}
	if _, ok := pins[pin(leaf)]; ok {
		return fmt.Errorf("local TLS identity is listed as a peer")
	}
	listener, err := net.Listen("tcp", c.Listen)
	if err != nil {
		return err
	}
	defer listener.Close()
	server := &http.Server{
		ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, MaxHeaderBytes: 8192,
		TLSConfig: &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{pair}, ClientAuth: tls.RequireAnyClientCert,
			VerifyConnection: func(s tls.ConnectionState) error { _, err := validCert(s, pins); return err }},
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.URL.Path != "/v1/share" {
				http.NotFound(w, r)
				return
			}
			peer, err := validCert(*r.TLS, pins)
			if err != nil {
				http.Error(w, "unknown peer", http.StatusForbidden)
				return
			}
			var req sharingRequest
			if err = readJSON(r.Body, 640<<10, &req); err != nil {
				http.Error(w, "invalid inventory", http.StatusBadRequest)
				return
			}
			actors, _ := json.Marshal(peer.Actors)
			have, _ := json.Marshal(req.Have)
			args := []string{"share-atomic", c.Mesh, string(actors), string(have)}
			if c.WideProofs && req.WideProofs {
				args = append(args, "wide")
			}
			value, err := store.Dispatch(args)
			if err != nil {
				http.Error(w, "share unavailable", http.StatusConflict)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(value)
		}),
	}
	stop := context.AfterFunc(ctx, func() { server.Close() })
	defer stop()
	for _, p := range c.Peers {
		go pull(ctx, c, p, pair, store)
	}
	err = server.ServeTLS(listener, "", "")
	if err == http.ErrServerClosed && ctx.Err() != nil {
		return nil
	}
	return err
}

func pull(ctx context.Context, c Config, p Remote, pair tls.Certificate, store access) {
	t := &http.Transport{TLSClientConfig: &tls.Config{
		MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{pair},
		// The explicitly installed exact certificate pin is the trust anchor.
		InsecureSkipVerify: true,
		VerifyConnection: func(s tls.ConnectionState) error {
			_, err := validCert(s, map[string]Remote{p.Fingerprint: p})
			return err
		},
	}}
	defer t.CloseIdleConnections()
	client := &http.Client{Transport: t, Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	timer := time.NewTicker(time.Second)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		n, err := pullOnce(ctx, c, p, client, store)
		if err != nil {
			log.Printf("peer %s: %v", p.URL, err)
			continue
		}
		if n > 0 {
			log.Printf("peer %s: accepted %d events", p.URL, n)
		}
	}
}

func pullOnce(ctx context.Context, c Config, p Remote, client *http.Client, store access) (int, error) {
	v, err := store.Dispatch([]string{"ids", c.Mesh})
	if err != nil {
		return 0, err
	}
	raw, err := json.Marshal(sharingRequest{Have: v.([]string), WideProofs: c.WideProofs})
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", p.URLWithPath(), bytes.NewReader(raw))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	r, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("share HTTP %d", r.StatusCode)
	}
	var batch protocol.Share
	limit := int64(128 << 10)
	if c.WideProofs {
		limit = protocol.WideProofResponseBytes
	}
	if err = readJSON(r.Body, limit, &batch); err != nil {
		return 0, err
	}
	if len(batch.Events) == 0 {
		return 0, nil
	}
	return store.ApplyShared(c.Mesh, batch.Events, c.LocalActors)
}

func (p Remote) URLWithPath() string {
	u, _ := url.Parse(p.URL)
	u.Path = "/v1/share"
	return u.String()
}
