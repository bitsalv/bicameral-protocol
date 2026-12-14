package main

import (
	"bicameral-protocol/local"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type M = map[string]any

func run(args []string) (any, error) {
	if len(args) == 0 || args[0] == "help" {
		return "bicameral mind create|hear|listen|say|signal|reflect|turn|pulse|beat|decide ... | mesh init|view|emit|apply|share|event|ids|inbox|state ... | run ID [flags] | status ID | stop ID | verify ID", nil
	}
	if args[0] == "mesh" {
		if len(args) >= 4 && args[1] == "at" {
			return local.CallPeer(args[2], args[3:])
		}
		return local.CallPeer(os.Getenv("BICAMERAL_INSTANCE"), args[1:])
	}
	return local.Call(args)
}
func serve(in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 4096), 1<<20)
	enc := json.NewEncoder(out)
	ready := false
	for sc.Scan() {
		var q struct {
			JSONRPC, Method string
			ID              json.RawMessage
			Params          json.RawMessage
		}
		var result any
		code, msg := 0, ""
		stop := false
		if !json.Valid(sc.Bytes()) {
			code, msg = -32700, "parse error"
		} else if json.Unmarshal(sc.Bytes(), &q) != nil || q.JSONRPC != "2.0" || q.Method == "" {
			code, msg = -32600, "invalid request"
		} else {
			switch q.Method {
			case "hello":
				ready = true
				result = M{"id": "bicameral", "version": "0.12.0", "protocol": M{"major": 0, "minor": 3}, "capabilities": []string{}, "commands": []M{{"name": "bicameral", "description": "Operate a bicameral swarm and run experiments.", "interactive": false}}}
			case "ping", "shutdown":
				result = M{"ok": true}
				stop = q.Method == "shutdown"
			case "command":
				var p struct {
					Name string
					Args []string
				}
				if !ready || json.Unmarshal(q.Params, &p) != nil || p.Name != "bicameral" {
					code, msg = -32602, "invalid command or missing hello"
					break
				}
				var err error
				result, err = run(p.Args)
				if err != nil {
					code, msg = -32602, err.Error()
				}
			default:
				code, msg = -32601, "method not found"
			}
			if q.ID == nil {
				if stop {
					return nil
				}
				continue
			}
		}
		reply := M{"jsonrpc": "2.0", "id": q.ID}
		if code != 0 {
			reply["error"] = M{"code": code, "message": msg}
		} else {
			reply["result"] = result
		}
		if err := enc.Encode(reply); err != nil {
			return err
		}
		if stop {
			return nil
		}
	}
	return sc.Err()
}
func main() {
	var err error
	if len(os.Args) == 1 {
		err = serve(os.Stdin, os.Stdout)
	} else {
		var result any
		result, err = run(os.Args[1:])
		if err == nil {
			err = json.NewEncoder(os.Stdout).Encode(result)
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
