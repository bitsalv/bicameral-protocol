package protocol

import (
	"encoding/json"
	"fmt"
)

type Share struct {
	Events    []Event
	Remaining int
}

// share selects roots relevant to the receiving agents and sends their causal
// prerequisites first. The receivers' ID list is a transmission hint only.
func groupEvents(b Bundle, actors, have []string) ([]Event, []int, error) {
	if len(actors) < 1 || len(actors) > len(b.Manifest.Members) || len(have) > eventLimit(b.Manifest) {
		return nil, nil, fmt.Errorf("invalid agent selection or inventory size")
	}
	members := map[string]bool{}
	for _, member := range b.Manifest.Members {
		members[member.ID] = true
	}
	selected := map[string]bool{}
	for _, actor := range actors {
		if !members[actor] || selected[actor] {
			return nil, nil, fmt.Errorf("unknown or duplicate agent")
		}
		selected[actor] = true
	}
	neighbors := map[string]bool{}
	for _, edge := range b.Manifest.Edges {
		if selected[edge[0]] {
			neighbors[edge[1]] = true
		}
		if selected[edge[1]] {
			neighbors[edge[0]] = true
		}
	}
	existing := map[string]bool{}
	for _, id := range have {
		if !validHex(id, 32) {
			return nil, nil, fmt.Errorf("invalid inventory ID")
		}
		existing[id] = true
	}
	index := map[string]Event{}
	for _, e := range b.Events {
		index[e.ID] = e
	}
	ordered := []Event{}
	ends := []int{}
	var include func(string)
	include = func(id string) {
		if id == "" || existing[id] {
			return
		}
		existing[id] = true
		// The persisted bundle has already been checked by Replay.
		e := index[id]
		include(e.Prev)
		include(e.Learned)
		if e.Outcome != nil {
			include(e.Outcome.Decision)
		}
		if e.Meta != nil {
			for _, dep := range e.Meta.Inventory {
				include(dep)
			}
			include(e.Meta.Proposal)
		}
		for _, dep := range e.Cut {
			include(dep)
		}
		ordered = append(ordered, e)
	}
	for _, e := range b.Events {
		if selected[e.Actor] || selected[e.To] || (e.Kind == "decision" && e.To != "" && neighbors[e.Actor]) {
			old := len(ordered)
			include(e.ID)
			if len(ordered) > old {
				ends = append(ends, len(ordered))
			}
		}
	}
	return ordered, ends, nil
}

func selectEvents(b Bundle, actors, have []string) ([]Event, error) {
	ordered, _, err := groupEvents(b, actors, have)
	return ordered, err
}

func share(b Bundle, actors, have []string) (Share, error) {
	result := Share{Events: []Event{}}
	ordered, err := selectEvents(b, actors, have)
	if err != nil {
		return result, err
	}

	// Leave headroom for the JSON argument on the local Krabb command path.
	const maxBatchBytes = 64 << 10
	size := 2
	for _, e := range ordered {
		raw, err := json.Marshal(e)
		if err != nil {
			return result, err
		}
		if len(result.Events) == 64 || size+len(raw)+1 > maxBatchBytes {
			break
		}
		result.Events = append(result.Events, e)
		size += len(raw) + 1
	}
	result.Remaining = len(ordered) - len(result.Events)
	return result, nil
}

// shareAtomic keeps each selected event together with all prerequisites still
// missing at the collaborator. Network batches can then reject unrelated
// payloads without staging unverified or apparently unrelated events.
func shareAtomic(b Bundle, actors, have []string) (Share, error) {
	return shareAtomicBudget(b, actors, have, false)
}

// WideProofResponseBytes bounds the authenticated opt-in response.
const WideProofResponseBytes = segmentedBytes + 64<<10

func shareAtomicBudget(b Bundle, actors, have []string, wide bool) (Share, error) {
	maxCount, maxBytes := 64, 64<<10
	if wide && b.Manifest.Version == SegmentedVersion {
		maxCount, maxBytes = segmentedEvents, segmentedBytes
	}

	result := Share{Events: []Event{}}
	ordered, ends, err := groupEvents(b, actors, have)
	if err != nil {
		return result, err
	}
	bytes, end, size := 2, 0, 0
	for i, e := range ordered {
		raw, err := json.Marshal(e)
		if err != nil {
			return result, err
		}
		bytes += len(raw) + 1
		if i >= maxCount || bytes > maxBytes {
			break
		}
		if i+1 == ends[end] {
			size = i + 1
			end++
		}
	}
	if size == 0 && len(ordered) > 0 {
		return result, fmt.Errorf("causal proof exceeds one network batch")
	}
	result.Events = ordered[:size]
	result.Remaining = len(ordered) - size
	return result, nil
}
