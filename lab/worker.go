package main

import (
	"bicameral-protocol/wire"
	"bufio"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
	"os"
	"os/exec"
	"time"
)

//go:embed worker.wasm
var guest []byte

func sandbox() error {
	ctx := context.Background()
	rt := wazero.NewRuntimeWithConfig(ctx, wazero.NewRuntimeConfig().WithMemoryLimitPages(2048))
	defer rt.Close(ctx)
	wasi_snapshot_preview1.MustInstantiate(ctx, rt)
	_, err := rt.InstantiateWithConfig(ctx, guest, wazero.NewModuleConfig().WithStdin(os.Stdin).WithStdout(os.Stdout).WithStderr(os.Stderr))
	return err
}
func execute(ctx context.Context, c wire.Config, s *summary, j *journal) error {
	if c.Calls > 0 {
		if err := identify(ctx, j); err != nil {
			return err
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, exe, "worker")
	cmd.Env = []string{}
	cmd.Dir = "/"
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer out.Close()
	if err = cmd.Start(); err != nil {
		return err
	}
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	send := json.NewEncoder(in)
	if err = send.Encode(c); err != nil {
		return err
	}
	sc := bufio.NewScanner(out)
	sc.Buffer(make([]byte, 4096), 1<<20)
	pending := 0
	final := false
	for sc.Scan() {
		if err = ctx.Err(); err != nil {
			return err
		}
		if stopped() {
			return fmt.Errorf("global STOP")
		}
		var frame map[string]json.RawMessage
		if final || json.Unmarshal(sc.Bytes(), &frame) != nil || len(frame) != 1 {
			return fmt.Errorf("bad frame")
		}
		for k, b := range frame {
			switch k {
			case "choice":
				var q wire.Choice
				if pending != 0 || s.Steps >= c.Steps || json.Unmarshal(b, &q) != nil || q.T != s.Steps+1 || q.A < 1 || q.B < 1 || q.A >= q.T || q.B >= q.T || q.A == q.B || q.ScoreA < 0 || q.ScoreB < 0 || q.ScoreA > 1 || q.ScoreB > 1 {
					return fmt.Errorf("invalid choice")
				}
				pending, err = decide(ctx, c, q, s, j)
				if err != nil {
					return err
				}
				if err = send.Encode(pending); err != nil {
					return err
				}
			case "event":
				var e struct {
					T, Symbol int
					Model     bool
				}
				if s.Steps >= c.Steps || json.Unmarshal(b, &e) != nil || e.T != s.Steps+1 || e.Model != (pending != 0) || pending != 0 && e.Symbol != pending {
					return fmt.Errorf("event outside grant")
				}
				if err = j.add(k, b); err != nil {
					return err
				}
				s.Steps++
				pending = 0
				if err = send.Encode(true); err != nil {
					return err
				}
			case "graph":
				if s.Steps != c.Steps || pending != 0 {
					return fmt.Errorf("incomplete graph")
				}
				if err = j.add(k, b); err != nil {
					return err
				}
				final = true
			default:
				return fmt.Errorf("unknown frame")
			}
		}
	}
	if sc.Err() != nil {
		return sc.Err()
	}
	if !final {
		return fmt.Errorf("missing graph")
	}
	if s.Calls != c.Calls {
		return fmt.Errorf("insufficient eligible decisions")
	}
	return cmd.Wait()
}
func stopped() bool { _, err := os.Lstat("../control/STOP"); return !os.IsNotExist(err) }
func experiment(ctx context.Context, c wire.Config, f *os.File, id string) summary {
	ctx, cancel := context.WithTimeout(ctx, time.Duration(c.Seconds)*time.Second)
	defer cancel()
	go func() {
		t := time.NewTicker(50 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if stopped() {
					cancel()
					return
				}
			}
		}
	}()
	s := summary{Status: "completed"}
	j := &journal{f: f}
	err := j.add("config", map[string]any{"id": id, "config": c, "worker_sha256": hash(guest), "version": "0.13.0"})
	if err == nil {
		err = execute(ctx, c, &s, j)
	}
	if err != nil {
		s.Status = "error"
		s.Reason = err.Error()
	}
	if ctx.Err() != nil || stopped() {
		s.Status = "stopped"
		s.Reason = "operator or global stop"
	}
	if ctx.Err() == context.DeadlineExceeded {
		s.Status = "timeout"
		s.Reason = "wall budget exceeded"
	}
	for _, e := range []error{j.add("end", s), f.Sync(), f.Chmod(0400), f.Close()} {
		if e != nil {
			s.Status = "storage_error"
			s.Reason = e.Error()
		}
	}
	s.Head = j.head
	return s
}
