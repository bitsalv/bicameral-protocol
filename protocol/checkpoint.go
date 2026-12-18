package protocol

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

// BackupCheckpoint anchors a stopped peer's complete journal and native
// grant records. It contains fingerprints rather than private grant bodies.
type BackupCheckpoint struct {
	Version      string
	Mind         string
	Events       int
	Heads        map[string]string
	Projection   string
	GrantCount   int
	GrantRecords string
}

// CreateBackupCheckpoint verifies the snapshot and all signed dependencies.
// The operator must stop the peer before creating or verifying a checkpoint.
func CreateBackupCheckpoint(path string) (BackupCheckpoint, error) {
	bundle, state, err := loadBundle(path)
	if err != nil {
		return BackupCheckpoint{}, err
	}
	mesh := strings.TrimSuffix(filepath.Base(path), ".json")
	grants, err := backupGrants(filepath.Join(filepath.Dir(path), "native"), mesh)
	if err != nil {
		return BackupCheckpoint{}, err
	}
	heads := make(map[string]string, len(bundle.Manifest.Members))
	for _, member := range bundle.Manifest.Members {
		heads[member.ID] = ""
	}
	seq := make(map[string]int64, len(bundle.Manifest.Members))
	for _, event := range bundle.Events {
		if event.Seq > seq[event.Actor] {
			heads[event.Actor], seq[event.Actor] = event.ID, event.Seq
		}
	}
	return BackupCheckpoint{
		Version: "peer-backup/0.1", Mind: state.Mind, Events: len(bundle.Events),
		Heads: heads, Projection: digest(canonical(state)),
		GrantCount: len(grants), GrantRecords: digest(canonical(grants)),
	}, nil
}

// VerifyBackupCheckpoint checks a backup against a separately retained record.
func VerifyBackupCheckpoint(path, checkpointPath string) error {
	file, err := os.Open(checkpointPath)
	if err != nil {
		return err
	}
	defer file.Close()
	const limit = 1 << 20
	data, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return fmt.Errorf("backup checkpoint exceeds size limit")
	}
	var expected BackupCheckpoint
	if err := decode(data, &expected); err != nil {
		return err
	}
	actual, err := CreateBackupCheckpoint(path)
	if err != nil {
		return err
	}
	if !reflect.DeepEqual(expected, actual) {
		return fmt.Errorf("backup checkpoint mismatch")
	}
	return nil
}

func backupGrants(path, mesh string) ([][2]string, error) {
	dir, err := os.Open(path)
	if os.IsNotExist(err) {
		return [][2]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	const maxRecords = 32768
	entries, err := dir.ReadDir(maxRecords + 1)
	if err != nil && err != io.EOF {
		return nil, err
	}
	if len(entries) > maxRecords {
		return nil, fmt.Errorf("native grant directory exceeds backup file limit")
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	grants := make([][2]string, 0)
	for _, entry := range entries {
		name, found := strings.CutSuffix(entry.Name(), ".json")
		if !found || !validHex(name, 32) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() || info.Size() > 256<<10 {
			return nil, fmt.Errorf("unsafe native grant file in backup")
		}
		raw, err := os.ReadFile(filepath.Join(path, entry.Name()))
		if err != nil {
			return nil, err
		}
		var grant struct{ Mesh string }
		if err := json.Unmarshal(raw, &grant); err != nil {
			return nil, fmt.Errorf("invalid native grant: %w", err)
		}
		if grant.Mesh == mesh {
			grants = append(grants, [2]string{name, digest(raw)})
		}
	}
	return grants, nil
}
