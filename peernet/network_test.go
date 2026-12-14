package peernet

import (
	"crypto/tls"
	"crypto/x509"
	"strings"
	"testing"
	"time"
)

func TestVerifiedIdentityAndExpiry(t *testing.T) {
	certificate := &x509.Certificate{Raw: []byte("fixture certificate"),
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	peer := Remote{URL: "https://neighbor:8443", Actors: []string{"carla"}}
	state := tls.ConnectionState{PeerCertificates: []*x509.Certificate{certificate}}
	pins := map[string]Remote{pin(certificate): peer}
	if got, err := validCert(state, pins); err != nil || got.Actors[0] != "carla" {
		t.Fatal(got, err)
	}
	if _, err := validCert(state, nil); err == nil {
		t.Fatal("unconfigured cert was accepted")
	}
	certificate.NotAfter = time.Now().Add(-time.Second)
	if _, err := validCert(state, pins); err == nil {
		t.Fatal("expired cert was accepted")
	}
}

func TestRequestCannotSelectActor(t *testing.T) {
	var req sharingRequest
	if err := readJSON(strings.NewReader(`{"Have":[],"Actors":["other"]}`), 4096, &req); err == nil {
		t.Fatal("remote caller chose its own actor scope")
	}
}
