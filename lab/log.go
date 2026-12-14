package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type record struct {
	Prev, Kind string
	Data       json.RawMessage
	Hash       string
}

func hash(b []byte) string   { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func (r record) sum() string { r.Hash = ""; b, _ := json.Marshal(r); return hash(b) }

type journal struct {
	f    *os.File
	head string
}

func (j *journal) add(kind string, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	r := record{j.head, kind, b, ""}
	r.Hash = r.sum()
	if e = json.NewEncoder(j.f).Encode(r); e != nil {
		return e
	}
	j.head = r.Hash
	return nil
}

type summary struct {
	Status, Reason, Head           string
	Steps, Calls, Tokens, Reserved int
}

func verify(path string) (summary, error) {
	var s summary
	f, e := os.Open(path)
	if e != nil {
		return s, e
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 4096), 1<<20)
	head := ""
	sealed := false
	for sc.Scan() {
		var r record
		if sealed || json.Unmarshal(sc.Bytes(), &r) != nil || r.Prev != head || r.Hash != r.sum() || (head == "") != (r.Kind == "config") {
			return s, errors.New("broken chain")
		}
		canonical, _ := json.Marshal(r)
		if string(canonical) != sc.Text() {
			return s, errors.New("noncanonical record")
		}
		head = r.Hash
		if r.Kind == "end" {
			sealed = true
			if e = json.Unmarshal(r.Data, &s); e != nil {
				return s, e
			}
		}
	}
	if sc.Err() != nil {
		return s, sc.Err()
	}
	if !sealed {
		return s, errors.New("unsealed log")
	}
	s.Head = head
	return s, nil
}
