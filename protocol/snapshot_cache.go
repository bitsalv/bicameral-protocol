package protocol

import (
	"os"
	"path/filepath"
)

// A peer owns its snapshot paths. The index is replaced atomically and the
// segment files are immutable. Recheck file identity before reusing a replay.
type snapshotCache struct {
	path   string
	files  map[string]os.FileInfo
	bundle Bundle
	state  Result
}

func (s Store) load(path string) (Bundle, Result, error) {
	if s.cache == nil {
		return loadBundle(path)
	}
	if s.cache.path == path && filesFresh(s.cache.files) {
		return s.cache.bundle, s.cache.state, nil
	}
	files := snapshotFiles(path)
	bundle, state, err := loadBundle(path)
	if err != nil {
		return Bundle{}, Result{}, err
	}
	if filesFresh(files) {
		*s.cache = snapshotCache{path: path, files: files, bundle: bundle, state: state}
	}
	return bundle, state, nil
}

func snapshotFiles(path string) map[string]os.FileInfo {
	info, err := os.Stat(path)
	if err != nil {
		return nil
	}
	files := map[string]os.FileInfo{path: info}
	directory := path + ".segments"
	entries, err := os.ReadDir(directory)
	if os.IsNotExist(err) {
		return files
	}
	if err != nil || len(entries) > segmentedEvents/segmentSize {
		return nil
	}
	for _, entry := range entries {
		if entry.IsDir() {
			return nil
		}
		file := filepath.Join(directory, entry.Name())
		info, err := os.Stat(file)
		if err != nil {
			return nil
		}
		files[file] = info
	}
	return files
}

func filesFresh(files map[string]os.FileInfo) bool {
	for path, previous := range files {
		current, err := os.Stat(path)
		if err != nil || !os.SameFile(previous, current) || previous.Size() != current.Size() ||
			!previous.ModTime().Equal(current.ModTime()) {
			return false
		}
	}
	return len(files) > 0
}
