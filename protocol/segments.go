package protocol

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const segmentSize = 256
const segmentedBytes = 32 << 20
const segmentStorageVersion = "segments/0.1"

type segmentIndex struct {
	StorageVersion string
	Manifest       Manifest
	Segments       []string
	Tail           []Event
}

// ReplaySnapshot verifies a local legacy or segmented peer snapshot.
func ReplaySnapshot(path string) (Result, error) {
	_, state, err := loadBundle(path)
	return state, err
}

func loadSegments(path string, raw []byte) (Bundle, error) {
	var index segmentIndex
	if err := decode(raw, &index); err != nil {
		return Bundle{}, err
	}
	if index.StorageVersion != segmentStorageVersion || index.Manifest.Version != SegmentedVersion ||
		len(index.Tail) >= segmentSize || len(index.Segments)*segmentSize+len(index.Tail) > segmentedEvents {
		return Bundle{}, fmt.Errorf("invalid segment index")
	}
	b := Bundle{Manifest: index.Manifest, Events: make([]Event, 0, len(index.Segments)*segmentSize+len(index.Tail))}
	size := len(raw)
	seen := map[string]bool{}
	for _, id := range index.Segments {
		if !validHex(id, 32) || seen[id] {
			return Bundle{}, fmt.Errorf("invalid or duplicate segment identifier")
		}
		seen[id] = true
		f, err := os.Open(filepath.Join(path+".segments", id+".json"))
		if err != nil {
			return Bundle{}, err
		}
		payload, err := io.ReadAll(io.LimitReader(f, int64(segmentedBytes-size+1)))
		closeErr := f.Close()
		if err != nil {
			return Bundle{}, err
		}
		if closeErr != nil {
			return Bundle{}, closeErr
		}
		size += len(payload)
		if size > segmentedBytes || digest(payload) != id {
			return Bundle{}, fmt.Errorf("invalid segment size or digest")
		}
		var events []Event
		if err := decode(payload, &events); err != nil {
			return Bundle{}, err
		}
		if len(events) != segmentSize {
			return Bundle{}, fmt.Errorf("invalid segment event count")
		}
		b.Events = append(b.Events, events...)
	}
	b.Events = append(b.Events, index.Tail...)
	return b, nil
}

func saveSegments(path string, b Bundle) error {
	if len(b.Events) > segmentedEvents {
		return fmt.Errorf("segmented event limit reached")
	}
	index := segmentIndex{StorageVersion: segmentStorageVersion, Manifest: b.Manifest}
	payloads := make([][]byte, 0, len(b.Events)/segmentSize)
	var size int
	for len(b.Events) >= segmentSize {
		payload := canonical(b.Events[:segmentSize])
		payloads = append(payloads, payload)
		index.Segments = append(index.Segments, digest(payload))
		size += len(payload)
		b.Events = b.Events[segmentSize:]
	}
	index.Tail = b.Events
	raw, err := json.Marshal(index)
	if err != nil {
		return err
	}
	if size+len(raw) > segmentedBytes || len(raw) > storeLimit {
		return fmt.Errorf("segmented snapshot too large")
	}
	dir := path + ".segments"
	changed := false
	for i, id := range index.Segments {
		target := filepath.Join(dir, id+".json")
		info, err := os.Stat(target)
		if os.IsNotExist(err) {
			if err := saveSnapshot(target, payloads[i]); err != nil {
				return err
			}
			changed = true
		} else if err != nil {
			return err
		} else {
			if info.Size() != int64(len(payloads[i])) {
				return fmt.Errorf("segment path contains unexpected bytes")
			}
			existing, err := os.ReadFile(target)
			if err != nil {
				return err
			}
			if digest(existing) != id {
				return fmt.Errorf("segment path contains unexpected bytes")
			}
		}
	}
	if changed {
		if err := syncSegmentDirectory(dir); err != nil {
			return err
		}
	}
	if err := saveSnapshot(path, raw); err != nil {
		return err
	}
	return syncSegmentDirectory(filepath.Dir(path))
}

func syncSegmentDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
