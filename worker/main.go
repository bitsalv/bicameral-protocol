package main

import (
	"bicameral-protocol/engine"
	"bicameral-protocol/wire"
	"encoding/json"
	"os"
)

func main() {
	d, e := json.NewDecoder(os.Stdin), json.NewEncoder(os.Stdout)
	read := func(x any) {
		if d.Decode(x) != nil {
			panic("input closed")
		}
	}
	send := func(k string, v any) {
		if e.Encode(map[string]any{k: v}) != nil {
			panic("output closed")
		}
	}
	var cfg wire.Config
	read(&cfg)
	g := engine.Run(cfg, func(q wire.Choice) int {
		send("choice", q)
		var s int
		read(&s)
		return s
	}, func(ev engine.Event) {
		send("event", ev)
		var ack bool
		read(&ack)
		if !ack {
			panic("refused")
		}
	})
	g.Events = nil
	send("graph", g)
}
