package main

import (
	"bicameral-protocol/agents"
	"bicameral-protocol/protocol"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestNativeDecisionLifecycle(t *testing.T) {
	dir := t.TempDir()
	n := node{ctx: context.Background(), store: protocol.Store{Dir: dir, KeyDir: dir}}
	anna, err := protocol.GenerateKey(filepath.Join(dir, "anna-key"))
	if err != nil {
		t.Fatal(err)
	}
	bruno, err := protocol.GenerateKey(filepath.Join(dir, "bruno-key"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := protocol.Manifest{Version: protocol.SlowClockVersion, Seed: 42, PeriodMS: 45000,
		EpochUnixMS: time.Now().UnixMilli(), Members: []protocol.Member{{ID: "anna", Key: anna}, {ID: "bruno", Key: bruno}},
		Edges: [][2]string{{"anna", "bruno"}}}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.Dispatch([]string{"init", "test", string(raw)}); err != nil {
		t.Fatal(err)
	}
	// Commit a pass with a locally held key.
	keydir := filepath.Join(dir, "test")
	if err := os.Mkdir(keydir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "anna-key"), filepath.Join(keydir, "anna.seed")); err != nil {
		t.Fatal(err)
	}
	args := []string{"native-grant", "test", "session", `{"Actor":"anna","Target":"bruno","Beat":0,"RequireJudgment":true,"InlineObservation":true,"Alternatives":["west","south"],"Observation":{"Label":"east","ConfidenceBP":9000}}`}
	if _, err := n.Dispatch(args); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Dispatch(args); err == nil {
		t.Fatal("session was reprovisioned")
	}
	listen := []string{"native-listen", "test", "session", "turn"}
	if _, err := n.native(listen, time.Now().Add(time.Minute)); err == nil {
		t.Fatal("expired view accepted")
	}
	if _, err := n.Dispatch(listen); err == nil {
		t.Fatal("voice was available before judgment")
	}
	if _, err := n.Dispatch([]string{"native-deliberate", "test", "session", "turn", "north"}); err == nil {
		t.Fatal("unknown private label accepted")
	}
	view, err := n.Dispatch([]string{"native-deliberate", "test", "session", "turn", "east"})
	if err != nil {
		t.Fatal(err)
	}
	choices := view.(map[string]any)["choices"].(map[string]string)
	if choices["D"] != "west" || choices["E"] != "south" {
		t.Fatal(choices)
	}
	token := view.(map[string]any)["view"].(string)
	commit := []string{"native-decide", "test", "session", "turn", token, "C"}
	if _, err := n.native(commit, time.Now().Add(time.Minute)); err == nil {
		t.Fatal("expired write accepted")
	}
	if _, err := n.Dispatch([]string{"native-decide", "test", "session", "turn", token, "B"}); err == nil {
		t.Fatal("unavailable choice accepted")
	}
	// A native signal advances the head without consuming the decision slot.
	signal := []string{"native-signal", "test", "session", "turn"}
	sent, err := n.Dispatch(signal)
	if err != nil {
		t.Fatal(err)
	}
	retried, err := n.Dispatch(signal)
	if err != nil || sent.(map[string]any)["event"] != retried.(map[string]any)["event"] ||
		retried.(map[string]any)["existing"] != true {
		t.Fatal(retried, err)
	}
	if _, err := n.Dispatch(commit); err == nil || !strings.Contains(err.Error(), "stale") {
		t.Fatalf("stale view accepted: %v", err)
	}
	view, err = n.Dispatch(listen)
	if err != nil {
		t.Fatal(err)
	}
	commit[4] = view.(map[string]any)["view"].(string)
	if commit[4] == token {
		t.Fatal("stale view remained valid")
	}
	if _, err := n.Dispatch([]string{"native-decide", "test", "session", "turn", token, "C"}); err == nil {
		t.Fatal("old view accepted after refresh")
	}
	var workers sync.WaitGroup
	ids := make(chan [2]string, 2)
	for _, choice := range []string{"A", "C"} {
		workers.Add(1)
		go func(choice string) {
			defer workers.Done()
			request := append(append([]string{}, commit[:5]...), choice)
			result, err := n.Dispatch(request)
			if err != nil {
				if !strings.Contains(err.Error(), "conflicting") {
					t.Error(err)
				}
				return
			}
			ids <- [2]string{result.(map[string]any)["event"].(string), choice}
		}(choice)
	}
	workers.Wait()
	close(ids)
	if len(ids) != 1 {
		t.Fatalf("competing writes succeeded %d times", len(ids))
	}
	got, err := n.Dispatch([]string{"ids", "test"})
	accepted := <-ids
	if err != nil || len(got.([]string)) != 2 || !slices.Contains(got.([]string), accepted[0]) {
		t.Fatal(got, err)
	}
	commit[5] = accepted[1]
	receipt, err := n.native(commit, time.Now().Add(time.Minute))
	if err != nil || receipt.(map[string]any)["event"] != accepted[0] ||
		receipt.(map[string]any)["existing"] != true {
		t.Fatal(receipt, err)
	}
}

func TestVerificationOutcomeNeedsCommittedDecision(t *testing.T) {
	dir := t.TempDir()
	n := node{ctx: context.Background(), store: protocol.Store{Dir: dir, KeyDir: dir}}
	keydir := filepath.Join(dir, "test")
	if err := os.Mkdir(keydir, 0700); err != nil {
		t.Fatal(err)
	}
	anna, err := protocol.GenerateKey(filepath.Join(keydir, "anna.seed"))
	if err != nil {
		t.Fatal(err)
	}
	bruno, err := protocol.GenerateKey(filepath.Join(keydir, "bruno.seed"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	manifest := protocol.Manifest{Version: protocol.SlowClockVersion, Seed: 42, PeriodMS: 45000,
		EpochUnixMS: now.UnixMilli(), Members: []protocol.Member{{ID: "anna", Key: anna}, {ID: "bruno", Key: bruno}}, Edges: [][2]string{{"anna", "bruno"}}}
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := n.Dispatch([]string{"init", "test", string(raw)}); err != nil {
		t.Fatal(err)
	}
	const session = "verify"
	g := nativeGrant{Mesh: "test", Session: session, Actor: "anna", Beat: 0, Choice: "A", TaskSelected: true, Mission: "audit", VoiceLabel: "west", EvaluatorKey: hex.EncodeToString(pub),
		Task:    &agents.VerificationTask{ID: "test-task", ExpiresUnixMS: now.Add(time.Minute).UnixMilli()},
		Options: map[string]agents.Choice{"A": {Intent: protocol.Intent{Actor: "anna", Kind: "decision", Beat: 0, To: "bruno", Label: "east"}}}}
	blob, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256([]byte(session))
	path := filepath.Join(dir, "native", hex.EncodeToString(digest[:])+".json")
	if err := n.store.SaveNativeGrant(path, blob); err != nil {
		t.Fatal(err)
	}
	query := []string{"native-task", "test", session}
	if _, err := n.Dispatch(query); err == nil {
		t.Fatal("uncommitted task returned")
	}
	event, existing, err := n.store.CommitNative("test", g.Options["A"].Intent, false, now)
	if err != nil || existing {
		t.Fatal(event, existing, err)
	}
	task, err := n.Dispatch(query)
	if err != nil {
		t.Fatal(err)
	}
	action := task.(map[string]any)["action"].(string)
	sign := func(label string) string {
		statement := protocol.OutcomeAttestation{Action: action, Label: label, ConfidenceBP: 10000,
			MeasuredUnixMS: time.Now().UnixMilli()}
		statement.Signature = hex.EncodeToString(ed25519.Sign(key, statement.Body()))
		raw, err := json.Marshal(statement)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	outcome := []string{"native-outcome", "test", session, action, sign("west")}
	invalid := append([]string{}, outcome...)
	invalid[4] = strings.Replace(invalid[4], `"west"`, `"east"`, 1)
	if _, err := n.Dispatch(invalid); err == nil {
		t.Fatal("mutated signed outcome accepted")
	}
	first, err := n.Dispatch(outcome)
	if err != nil {
		t.Fatal(err)
	}
	second, err := n.Dispatch(outcome)
	if err != nil || !reflect.DeepEqual(first, second) {
		t.Fatal(second, err)
	}
	outcome[4] = sign("east")
	if _, err := n.Dispatch(outcome); err == nil {
		t.Fatal("conflicting outcome accepted")
	}
	observed, _, reliability, err := n.verificationHistory("test", "anna", "audit", hex.EncodeToString(pub), 1, time.Now())
	if err != nil || observed == nil || observed.Observation.Label != "west" || reliability != 6125 {
		t.Fatal(observed, reliability, err)
	}
}
