package main

import (
	"bicameral-protocol/local"
	"bicameral-protocol/mind"
	"bicameral-protocol/protocol"
	"bicameral-protocol/wire"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"regexp"
	"sync"
	"syscall"
)

func parse(args []string) (wire.Config, error) {
	var c wire.Config
	f := flag.NewFlagSet("run", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	f.Int64Var(&c.Seed, "seed", 42, "")
	f.Float64Var(&c.Alpha, "alpha", 1, "")
	f.Float64Var(&c.Gamma, "gamma", 0, "")
	f.Float64Var(&c.Rate, "rate", 0.4, "")
	f.BoolVar(&c.Bridge, "bridge", true, "")
	f.IntVar(&c.Steps, "steps", 240, "")
	f.IntVar(&c.Seconds, "seconds", 90, "")
	f.IntVar(&c.Calls, "calls", 0, "")
	f.IntVar(&c.Tokens, "tokens", 0, "")
	if err := f.Parse(args); err != nil {
		return c, err
	}
	for _, p := range []float64{c.Alpha, c.Gamma, c.Rate} {
		if !(p >= 0 && p <= 1) {
			return c, fmt.Errorf("coefficient outside [0,1]")
		}
	}
	if f.NArg() != 0 || c.Steps < 1 || c.Steps > 240 || c.Seconds < 1 || c.Seconds > 120 || c.Calls < 0 || c.Calls > 16 || c.Calls > c.Steps || c.Tokens < c.Calls*reservation || c.Tokens > 16*reservation {
		return c, fmt.Errorf("invalid budget (513 tokens required per call)")
	}
	return c, nil
}

type server struct {
	sync.Mutex
	wg      sync.WaitGroup
	ctx     context.Context
	active  string
	cancel  context.CancelFunc
	results map[string]summary
}

var valid = regexp.MustCompile("^[a-z0-9][a-z0-9_-]{0,47}$")

func (s *server) command(args []string) (any, error) {
	s.Lock()
	defer s.Unlock()

	if len(args) > 0 && args[0] == "mind" {
		return mind.Dispatch("minds", args[1:], s.ctx.Err() != nil || stopped())
	}
	if len(args) < 2 || !valid.MatchString(args[1]) || args[0] != "run" && len(args) != 2 {
		return nil, fmt.Errorf("invalid command or ID")
	}
	id := args[1]
	path := "runs/" + id + ".jsonl"
	switch args[0] {
	case "status":
		if id == s.active {
			return summary{Status: "running"}, nil
		}
		if r, ok := s.results[id]; ok {
			return r, nil
		}
		return verify(path)
	case "verify":
		r, err := verify(path)
		if err == nil {
			if ref, ok := s.results[id]; ok && ref != r {
				return nil, fmt.Errorf("receipt mismatch")
			}
		}
		return r, err
	case "stop":
		if id != s.active {
			return nil, fmt.Errorf("not running")
		}
		s.cancel()
		return "stop requested", nil
	case "run":
		if s.ctx.Err() != nil || stopped() || s.active != "" {
			return nil, fmt.Errorf("stopped or busy")
		}
		c, err := parse(args[2:])
		if err != nil {
			return nil, err
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithCancel(s.ctx)
		s.active = id
		s.cancel = cancel
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			defer cancel()
			r := experiment(ctx, c, f, id)
			s.Lock()
			defer s.Unlock()
			s.results[id] = r
			s.active = ""
		}()
		return map[string]string{"accepted": id}, nil
	}
	return nil, fmt.Errorf("unknown operation")
}
func serve() error {
	if _, err := os.Stat("plugin/krabb-plugin.toml"); err != nil {
		return fmt.Errorf("start from project directory")
	}
	if err := os.MkdirAll("runs", 0700); err != nil {
		return err
	}
	path, err := local.Socket()
	if err != nil {
		return err
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	s := &server{ctx: ctx, results: map[string]summary{}}
	defer s.wg.Wait()
	defer cancel()
	return local.Serve(ctx, path, s.command)
}
func main() {
	var err error
	if len(os.Args) == 2 && os.Args[1] == "worker" {
		err = sandbox()
	} else if len(os.Args) == 2 && os.Args[1] == "serve" {
		err = serve()
	} else if len(os.Args) == 3 && os.Args[1] == "mesh-keygen" {
		var key string
		key, err = protocol.GenerateKey(os.Args[2])
		if err == nil {
			fmt.Println(key)
		}
	} else if len(os.Args) == 3 && os.Args[1] == "check" {
		var r summary
		r, err = verify(os.Args[2])
		if err == nil {
			err = json.NewEncoder(os.Stdout).Encode(r)
		}
	} else {
		err = fmt.Errorf("serve | check FILE | mesh-keygen FILE")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
