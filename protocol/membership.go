package protocol

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"
)

type MembershipSignature struct {
	Actor     string
	Signature string
}

// MembershipTransition is an offline provisioning proof. It can change
// membership and topology while preserving the previous clock and policy.
type MembershipTransition struct {
	Previous   Manifest
	Successor  Manifest
	Approvals  []MembershipSignature
	Admissions []MembershipSignature
}

func (m MembershipTransition) body(actor, role string) []byte {
	return canonical([]any{"membership-transition/0.1", m.Previous.ID(), m.Successor.ID(), actor, role})
}

func (m MembershipTransition) Verify() error {
	previous, err := build(m.Previous)
	if err != nil {
		return fmt.Errorf("previous manifest: %w", err)
	}
	successor, err := build(m.Successor)
	if err != nil {
		return fmt.Errorf("successor manifest: %w", err)
	}
	if m.Successor.EpochUnixMS <= m.Previous.EpochUnixMS ||
		m.Successor.Version != m.Previous.Version || m.Successor.Seed != m.Previous.Seed ||
		m.Successor.VoicePolicy != m.Previous.VoicePolicy || m.Successor.EvaluatorKey != m.Previous.EvaluatorKey {
		return fmt.Errorf("membership transition requires a later epoch and the same clock and policy")
	}
	priorKeys := make(map[string]bool, len(previous.keys))
	for _, key := range previous.keys {
		priorKeys[string(key)] = true
	}
	added := make(map[string]ed25519.PublicKey)
	for actor, key := range successor.keys {
		if old := previous.keys[actor]; old != nil {
			if !bytes.Equal(old, key) {
				return fmt.Errorf("retained actor key changed")
			}
			continue
		}
		if priorKeys[string(key)] {
			return fmt.Errorf("new actor reuses a previous key")
		}
		added[actor] = key
	}
	if len(added) == 0 && len(previous.keys) == len(successor.keys) {
		return fmt.Errorf("membership did not change")
	}
	quorum := 2*len(previous.keys)/3 + 1
	if len(m.Approvals) < quorum || len(m.Approvals) > len(previous.keys) {
		return fmt.Errorf("membership transition requires %d previous-member approvals", quorum)
	}
	if len(m.Admissions) != len(added) {
		return fmt.Errorf("each admitted actor must prove possession of its key")
	}
	if err := m.verifySigners(m.Approvals, previous.keys, "approve"); err != nil {
		return err
	}
	return m.verifySigners(m.Admissions, added, "admit")
}

func (m MembershipTransition) verifySigners(proofs []MembershipSignature, keys map[string]ed25519.PublicKey, role string) error {
	last := ""
	for _, proof := range proofs {
		key := keys[proof.Actor]
		if proof.Actor <= last || key == nil || !validHex(proof.Signature, ed25519.SignatureSize) {
			return fmt.Errorf("invalid or duplicate membership %s signer", role)
		}
		last = proof.Actor
		signature, _ := hex.DecodeString(proof.Signature)
		if !ed25519.Verify(key, m.body(proof.Actor, role), signature) {
			return fmt.Errorf("invalid membership %s signature", role)
		}
	}
	return nil
}
