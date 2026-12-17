package protocol

import (
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
	"reflect"
)

// Rotation links an old mind and a successor with one replacement actor key.
// Peers verify the proof offline before they provision the successor manifest.
type Rotation struct {
	Previous           Manifest
	Successor          Manifest
	Actor              string
	PreviousSignature  string
	SuccessorSignature string
}

func (r Rotation) body(role string) []byte {
	return canonical([]any{"key-rotation/0.1", r.Previous.ID(), r.Successor.ID(), r.Actor, role})
}

func (r Rotation) Verify() error {
	if _, err := build(r.Previous); err != nil {
		return fmt.Errorf("previous manifest: %w", err)
	}
	if _, err := build(r.Successor); err != nil {
		return fmt.Errorf("successor manifest: %w", err)
	}
	if r.Successor.EpochUnixMS <= r.Previous.EpochUnixMS || len(r.Previous.Members) != len(r.Successor.Members) {
		return fmt.Errorf("rotation requires a later epoch and the same membership")
	}
	var before, after string
	normalized := r.Successor
	normalized.Members = append([]Member(nil), r.Successor.Members...)
	normalized.EpochUnixMS = r.Previous.EpochUnixMS
	for i, member := range r.Previous.Members {
		if member.ID != r.Successor.Members[i].ID {
			return fmt.Errorf("rotation changes member IDs")
		}
		if member.ID != r.Actor {
			continue
		}
		before, after = member.Key, r.Successor.Members[i].Key
		normalized.Members[i].Key = before
	}
	if before == "" || before == after || !reflect.DeepEqual(r.Previous, normalized) {
		return fmt.Errorf("rotation must replace exactly one actor key")
	}
	for _, proof := range []struct{ role, key, signature string }{
		{"previous", before, r.PreviousSignature}, {"successor", after, r.SuccessorSignature},
	} {
		if !validHex(proof.signature, ed25519.SignatureSize) {
			return fmt.Errorf("invalid %s rotation signature", proof.role)
		}
		key, _ := hex.DecodeString(proof.key)
		signature, _ := hex.DecodeString(proof.signature)
		if !ed25519.Verify(key, r.body(proof.role), signature) {
			return fmt.Errorf("invalid %s rotation signature", proof.role)
		}
	}
	return nil
}
