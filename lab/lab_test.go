package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestBudgets(t *testing.T) {
	for _, args := range [][]string{{"-rate=NaN"}, {"-alpha=Inf"}, {"-steps=241"}, {"-steps=0"}, {"-calls=1", "-tokens=512"}, {"-calls=17"}, {"-seconds=121"}} {
		if _, err := parse(args); err == nil {
			t.Fatal(args)
		}
	}
}
func TestTamper(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	j := journal{f: file}
	for _, k := range []string{"config", "event", "end"} {
		if e := j.add(k, summary{Status: "completed"}); e != nil {
			t.Fatal(e)
		}
	}
	file.Close()
	p := file.Name()
	if r, e := verify(p); e != nil || r.Head != j.head {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(p)
	for _, bad := range [][]byte{bytes.Replace(b, []byte("completed"), []byte("altered"), 1), b[:bytes.IndexByte(b, '\n')+1], append(b, b...)} {
		if e := os.WriteFile(p, bad, 0600); e != nil {
			t.Fatal(e)
		}
		if _, e := verify(p); e == nil {
			t.Fatal("accepted corrupt log")
		}
	}
}
func TestExpired(t *testing.T) {
	c, _ := parse(nil)
	f, e := os.CreateTemp(t.TempDir(), "log")
	if e != nil {
		t.Fatal(e)
	}
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	r := experiment(ctx, c, f, "expired")
	if r.Status != "timeout" || r.Steps != 0 {
		t.Fatal(r)
	}
}
func TestGlobalLatch(t *testing.T) {
	d := t.TempDir()
	for _, name := range []string{"control", "project"} {
		if err := os.Mkdir(filepath.Join(d, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(filepath.Join(d, "project"))
	if e := os.WriteFile("../control/STOP", nil, 0600); e != nil {
		t.Fatal(e)
	}
	s := server{ctx: context.Background()}
	if _, e := s.command([]string{"run", "test"}); e == nil || e.Error() != "stopped or busy" {
		t.Fatal(e)
	}
}
