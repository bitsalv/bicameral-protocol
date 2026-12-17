package agents

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"

	"bicameral-protocol/protocol"
)

// VerificationTask bounds an agent-generated task to rechecking a local sensor.
type VerificationTask struct {
	ID            string
	Version       string
	Mission       string
	Voice         string
	Evidence      []string
	Question      string
	Expected      string
	CostLimit     int
	ExpiresUnixMS int64
}

// ProposeVerification derives the task locally from the voice and a pre-voice judgment.
func ProposeVerification(mission, judgment, voiceLabel string, view protocol.AgentView) *VerificationTask {
	if mission == "" || judgment == "" || voiceLabel == "" || judgment == voiceLabel ||
		len(view.Voice.Scores) == 0 || (len(view.Voice.Scores) > 1 && view.Voice.Scores[0].Count == view.Voice.Scores[1].Count) {
		return nil
	}
	task := &VerificationTask{Version: "sensor-verification/0.1", Mission: mission,
		Voice: view.Voice.ID, Evidence: view.Cut, Question: "Check whether a fresh local observation supports the private judgment or the neighborhood voice.",
		Expected: "fresh-local-observation", CostLimit: 1, ExpiresUnixMS: view.ClosesUnixMS + 60_000}
	data, _ := json.Marshal([]any{task.Version, mission, view.Voice.ID, judgment, voiceLabel})
	digest := sha256.Sum256(data)
	task.ID = hex.EncodeToString(digest[:])
	return task
}
