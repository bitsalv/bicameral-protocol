package main

import (
	"bicameral-protocol/agents"
	"bicameral-protocol/local"
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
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

type hostContext struct {
	Session string
	Turn    string
}

func serve(in io.Reader, out io.Writer) error {
	return serveWithTrace(in, out, nil)
}

func serveWithTrace(in io.Reader, out io.Writer, trace *json.Encoder) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 4096), 1<<20)
	enc := json.NewEncoder(out)
	ready := false
	for sc.Scan() {
		received := time.Now().UnixNano()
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
				result = M{"id": "bicameral", "version": "0.14.0", "protocol": M{"major": 0, "minor": 3}, "capabilities": []string{"tool"}, "commands": []M{{"name": "bicameral", "description": "Operate a bicameral swarm and run experiments.", "interactive": false}}}
			case "ping", "shutdown":
				result = M{"ok": true}
				stop = q.Method == "shutdown"
			case "tools/list":
				if !ready {
					code, msg = -32600, "missing hello"
					break
				}
				result = M{"tools": nativeTools()}
			case "benchmark_reveal":
				var err error
				if !ready || os.Getenv("BICAMERAL_BENCHMARK_CAPTURE") != "1" || trace == nil {
					code, msg = -32600, "benchmark context unavailable"
					break
				}
				result, err = benchmarkReveal(q.Params, trace, received)
				if err != nil {
					code, msg = -32602, err.Error()
				}
			case "benchmark_report":
				var err error
				if !ready || os.Getenv("BICAMERAL_BENCHMARK_CAPTURE") != "1" || trace == nil {
					code, msg = -32600, "benchmark capture unavailable"
					break
				}
				result, err = benchmarkCapture(q.Params, trace, received)
				if err != nil {
					code, msg = -32602, err.Error()
				}
			case "bicameral_observe", "bicameral_judge", "bicameral_deliberate", "bicameral_signal", "bicameral_verify", "bicameral_listen", "bicameral_decide":
				var err error
				if !ready {
					code, msg = -32600, "missing hello"
					break
				}
				result, err = nativeCall(q.Method, q.Params)
				if trace != nil {
					if traceErr := trace.Encode(M{"method": q.Method, "accepted": err == nil, "received_unix_ns": received,
						"result_ready_unix_ns": time.Now().UnixNano()}); traceErr != nil {
						return fmt.Errorf("record diagnostic tool trace: %w", traceErr)
					}
				}
				if err != nil {
					code, msg = -32602, err.Error()
				}
			case "bicameral_rules":
				var p struct {
					Host hostContext
				}
				if !ready || json.Unmarshal(q.Params, &p) != nil || p.Host.Session == "" || p.Host.Turn == "" {
					code, msg = -32602, "missing trusted Krabb context"
					break
				}
				result = M{"text": strings.Join(agents.Rules(), " ")}
				if trace != nil {
					if err := trace.Encode(M{
						"session": p.Host.Session, "turn": p.Host.Turn,
						"received_unix_ns": received, "result_ready_unix_ns": time.Now().UnixNano(),
					}); err != nil {
						return fmt.Errorf("record diagnostic tool trace: %w", err)
					}
				}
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

// The isolated diagnostic launcher supplies an append-only file descriptor.
func serveFromStdio() error {
	if os.Getenv("BICAMERAL_TRACE_FD3") != "1" {
		return serve(os.Stdin, os.Stdout)
	}
	file := os.NewFile(3, "diagnostic trace")
	if file == nil {
		return fmt.Errorf("missing diagnostic trace descriptor")
	}
	defer file.Close()
	return serveWithTrace(os.Stdin, os.Stdout, json.NewEncoder(file))
}

func main() {
	var err error
	if len(os.Args) == 1 {
		err = serveFromStdio()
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
