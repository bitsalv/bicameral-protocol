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
			case "Manifest", "Events", "Previous", "Successor", "PreviousSignature", "SuccessorSignature", "Version", "Seed", "EpochUnixMS", "PeriodMS", "Members", "Edges", "VoicePolicy", "EvaluatorKey", "Outcome", "Decision", "Task", "Attestation", "Action", "ConfidenceBP", "MeasuredUnixMS",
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

func verifyRotation(path string) error {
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
		return fmt.Errorf("rotation proof exceeds size limit")
	}
	if err := checkKeys(json.NewDecoder(bytes.NewReader(raw)), 0); err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var rotation protocol.Rotation
	if err := dec.Decode(&rotation); err != nil {
		return err
	}
	if err := dec.Decode(new(json.RawMessage)); err != io.EOF {
		return fmt.Errorf("expected exactly one rotation proof")
	}
	if err := rotation.Verify(); err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{
		"Actor": rotation.Actor, "PreviousMind": rotation.Previous.ID(),
		"SuccessorMind": rotation.Successor.ID(), "Verified": true})
}

func run() error {
	if len(os.Args) == 3 && os.Args[1] == "--verify-rotation" {
		return verifyRotation(os.Args[2])
	}

	if len(os.Args) == 3 && os.Args[1] == "--snapshot" {
		state, err := protocol.ReplaySnapshot(os.Args[2])
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(state)
	}
	if len(os.Args) != 2 {
		return fmt.Errorf("usage: protocol-replay BUNDLE.json | --snapshot INDEX.json | --verify-rotation PROOF.json")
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
