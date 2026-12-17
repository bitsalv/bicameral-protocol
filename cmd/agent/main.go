package main

import (
	"bicameral-protocol/agents"
	"bicameral-protocol/local"
	"bicameral-protocol/protocol"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)

type Config struct {
	Actor, Target, Mesh, Instance string
	StartBeat                     int64
	Observations                  []agents.Observation
	Model                         *agents.ModelConfig
}
type record struct {
	Actor                       string
	Beat                        int64
	Observation, Output, Reason string
	Event                       string
}

func call(c Config, into any, args ...string) error {
	result, err := local.CallPeer(c.Instance, args)
	if err != nil {
		return err
	}
	return json.Unmarshal(result.(json.RawMessage), into)
}
func read(path string) (Config, error) {
	var c Config
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	d := json.NewDecoder(io.LimitReader(f, 65536))
	d.DisallowUnknownFields()
	if err = d.Decode(&c); err != nil {
		return c, err
	}
	if err = d.Decode(new(json.RawMessage)); err != io.EOF {
		return c, fmt.Errorf("expected exactly one agent configuration")
	}
	if c.Actor == "" || c.Target == "" || c.Mesh == "" || c.StartBeat < 0 ||
		len(c.Observations) < 1 || len(c.Observations) > 32 {
		return c, fmt.Errorf("invalid bounded agent configuration")
	}
	return c, nil
}
func run(ctx context.Context, c Config) error {
	output := json.NewEncoder(os.Stdout)
	idx := 0
	for idx < len(c.Observations) {
		if err := ctx.Err(); err != nil {
			return err
		}
		var v protocol.AgentView
		if err := call(c, &v, "agent-view", c.Mesh, c.Actor); err != nil {
			return err
		}
		target := c.StartBeat + int64(idx)
		r := record{Actor: c.Actor, Beat: target, Observation: c.Observations[idx].Label}
		switch {
		case v.Beat < target:
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(150 * time.Millisecond):
			}
			continue
		case v.Beat > target:
			r.Reason = "missed-beat"
		case v.Decided:
			r.Reason = "slot-already-used"
		default:
			contextView := agents.Context{Actor: c.Actor, Target: c.Target, Observation: c.Observations[idx], View: v}
			var choice agents.Choice
			var err error
			if c.Model == nil {
				choice, err = agents.Choose(contextView)
			} else {
				model := *c.Model
				model.TimeoutMS = min(model.TimeoutMS, int(v.ClosesUnixMS-time.Now().UnixMilli())-200)
				choice, err = agents.ChooseWithKrabb(ctx, contextView, model)
				if err != nil && ctx.Err() == nil {
					choice, err = agents.Choose(contextView)
					choice.Intent.To, choice.Intent.Label, choice.Intent.Learned = "", "", ""
					choice.Intent.Meta.Proposal = ""
					choice.Output, choice.Reason = "", "llm-fallback-pass"
				}
			}
			if err != nil {
				return err
			}
			raw, err := json.Marshal(choice.Intent)
			if err != nil {
				return err
			}
			var event protocol.Event
			err = call(c, &event, "emit", c.Mesh, string(raw))
			if err != nil {
				if strings.Contains(err.Error(), "beat closed or already decided") {
					r.Reason = "slot-closed"
				} else {
					return err
				}
			} else {
				r.Output, r.Reason, r.Event = choice.Output, choice.Reason, event.ID
			}
		}
		if err := output.Encode(r); err != nil {
			return err
		}
		idx++
	}
	return nil
}
func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: bicameral-agent CONFIG.json")
		os.Exit(1)
	}
	c, err := read(os.Args[1])
	if err == nil {
		base, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		ctx, cancel := context.WithTimeout(base, 4*time.Minute)
		defer cancel()
		err = run(ctx, c)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
