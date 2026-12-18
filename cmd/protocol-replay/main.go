package main

import (
	"bicameral-protocol/protocol"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

// checkKeys rejects ambiguous JSON member names before decoding the typed bundle.
func checkKeys(d *json.Decoder, depth int) error {
	if depth > 12 {
		return fmt.Errorf("JSON nesting exceeds limit")
	}
	tok, err := d.Token()
	if err != nil {
		return err
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			key, err := d.Token()
			if err != nil {
				return err
			}
			name, ok := key.(string)
			if !ok || seen[name] {
				return fmt.Errorf("invalid or duplicate JSON key %v", key)
			}
			switch name {
			case "Manifest", "Events", "Previous", "Successor", "PreviousSignature", "SuccessorSignature", "Approvals", "Admissions", "Version", "Seed", "EpochUnixMS", "PeriodMS", "Members", "Edges", "VoicePolicy", "EvaluatorKey", "Outcome", "Decision", "Task", "Attestation", "Action", "ConfidenceBP", "MeasuredUnixMS",
				"ID", "Key", "Mind", "Actor", "Kind", "Seq", "Beat", "Prev", "To", "Label", "Learned", "Cut", "Signature", "Meta", "Inventory", "Proposal":
			default:
				return fmt.Errorf("unknown JSON key %q", name)
			}
			seen[name] = true
			if err := checkKeys(d, depth+1); err != nil {
				return err
			}
		}
	case json.Delim('['):
		for d.More() {
			if err := checkKeys(d, depth+1); err != nil {
				return err
			}
		}
	default:
		return nil
	}
	_, err = d.Token()
	return err
}

func verifyTransition(path string, membership bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return err
	}
	if len(raw) > limit {
		return fmt.Errorf("transition proof exceeds size limit")
	}
	if err := checkKeys(json.NewDecoder(bytes.NewReader(raw)), 0); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if membership {
		var transition protocol.MembershipTransition
		if err := decodeProof(dec, &transition); err != nil {
			return err
		}
		if err := transition.Verify(); err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]any{
			"Approvals": len(transition.Approvals), "Admissions": len(transition.Admissions),
			"PreviousMind": transition.Previous.ID(), "SuccessorMind": transition.Successor.ID(), "Verified": true})
	}
	var rotation protocol.Rotation
	if err := decodeProof(dec, &rotation); err != nil {
		return err
	}
	if err := rotation.Verify(); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"Actor": rotation.Actor, "PreviousMind": rotation.Previous.ID(),
		"SuccessorMind": rotation.Successor.ID(), "Verified": true})
}

func decodeProof(dec *json.Decoder, proof any) error {
	if err := dec.Decode(proof); err != nil {
		return err
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return fmt.Errorf("expected exactly one transition proof")
	}
	return nil
}

func run() error {
	if len(os.Args) == 3 && os.Args[1] == "--verify-rotation" {
		return verifyTransition(os.Args[2], false)
	}
	if len(os.Args) == 3 && os.Args[1] == "--verify-membership" {
		return verifyTransition(os.Args[2], true)
	}

	if len(os.Args) == 3 && os.Args[1] == "--create-checkpoint" {
		checkpoint, err := protocol.CreateBackupCheckpoint(os.Args[2])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(checkpoint)
	}
	if len(os.Args) == 4 && os.Args[1] == "--verify-checkpoint" {
		if err := protocol.VerifyBackupCheckpoint(os.Args[2], os.Args[3]); err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(map[string]bool{"Verified": true})
	}
	if len(os.Args) == 3 && os.Args[1] == "--snapshot" {
		state, err := protocol.ReplaySnapshot(os.Args[2])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(state)
	}
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: protocol-replay BUNDLE.json | --snapshot INDEX.json | --verify-rotation PROOF.json | --verify-membership PROOF.json | --create-checkpoint INDEX.json | --verify-checkpoint INDEX.json CHECKPOINT.json")
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		return err
	}
	defer f.Close()
	const limit = 32 << 20
	raw, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return err
	}
	if len(raw) > limit {
		return fmt.Errorf("bundle exceeds size limit")
	}
	if err := checkKeys(json.NewDecoder(bytes.NewReader(raw)), 0); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	var b protocol.Bundle
	if err = d.Decode(&b); err != nil {
		return err
	}
	if err = d.Decode(new(json.RawMessage)); err != io.EOF {
		return fmt.Errorf("expected exactly one JSON document")
	}
	state, err := protocol.Replay(b)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(state)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
