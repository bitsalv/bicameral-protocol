package main

import (
	"bicameral-protocol/local"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

func nativeTools() []M {
	if os.Getenv("BICAMERAL_BENCHMARK_CAPTURE") == "1" {
		tools := []M{{"name": "benchmark_report", "description": "Submit exactly one answer to the local benchmark scorer.",
			"schema": M{"type": "object", "properties": M{"answer": M{"type": "string", "enum": []string{"east", "west", "pass"}},
				"purpose": M{"type": "string"}}, "required": []string{"answer"}, "additionalProperties": false}}}
		if os.Getenv("BICAMERAL_BENCHMARK_CONTEXT") != "" {
			tools = append(tools, M{"name": "benchmark_reveal", "description": "Record your private provisional answer and reveal ordinary neighbor reports.",
				"schema": M{"type": "object", "properties": M{"answer": M{"type": "string", "enum": []string{"east", "west", "pass"}},
					"purpose": M{"type": "string"}}, "required": []string{"answer"}, "additionalProperties": false}})
		}
		return tools
	}

	empty := M{"type": "object", "properties": M{"purpose": M{"type": "string"}}, "additionalProperties": false}
	tools := []M{{"name": "bicameral_rules", "description": "Read the rules for choosing a Bicameral Protocol action.", "schema": empty}}
	if (os.Getenv("BICAMERAL_NATIVE_INSTANCE") == "" && os.Getenv("BICAMERAL_NATIVE_SOCKET") == "") ||
		os.Getenv("BICAMERAL_NATIVE_MESH") == "" {
		return tools
	}
	return append(tools,
		M{"name": "bicameral_verify", "description": "Stage the proposed local sensor recheck. Supply its exact task ID and the current view ID. A committed decision is required to dispatch.", "schema": M{
			"type": "object", "properties": M{"task": M{"type": "string"}, "view": M{"type": "string"}, "purpose": M{"type": "string"}}, "required": []string{"task", "view"}, "additionalProperties": false}},

		M{"name": "bicameral_signal", "description": "Send this turn's local observation to its assigned neighbor. Call at most once after observing or listening.", "schema": empty},

		M{"name": "bicameral_observe", "description": "Read private observation and known labels before listening to the voice.", "schema": empty},
		M{"name": "bicameral_deliberate", "description": "Record your private judgment, then reveal this turn's voice and available choices.", "schema": M{
			"type": "object", "properties": M{"label": M{"type": "string"}, "purpose": M{"type": "string"}}, "required": []string{"label"}, "additionalProperties": false}},
		M{"name": "bicameral_judge", "description": "Record your own judgment before listening to the voice. Use a known label or an empty string to abstain.", "schema": M{
			"type": "object", "properties": M{"label": M{"type": "string"}, "purpose": M{"type": "string"}}, "required": []string{"label"}, "additionalProperties": false}},

		M{"name": "bicameral_listen", "description": "Read this turn's observation, voice and available choices.", "schema": empty},
		M{"name": "bicameral_decide", "description": "Commit a choice from this turn's listen result.", "schema": M{
			"type": "object", "properties": M{"view": M{"type": "string"}, "choice": M{"type": "string", "enum": []string{"A", "B", "C", "D", "E"}}, "purpose": M{"type": "string"}},
			"required": []string{"view", "choice"}, "additionalProperties": false}},
	)
}

func nativeCall(method string, raw json.RawMessage) (M, error) {
	var p struct {
		Arguments json.RawMessage
		Host      hostContext
	}
	instance, mesh := os.Getenv("BICAMERAL_NATIVE_INSTANCE"), os.Getenv("BICAMERAL_NATIVE_MESH")
	socket := os.Getenv("BICAMERAL_NATIVE_SOCKET")
	if os.Getenv("BICAMERAL_BENCHMARK_CAPTURE") == "1" || (instance == "" && socket == "") || mesh == "" || json.Unmarshal(raw, &p) != nil || p.Host.Session == "" || p.Host.Turn == "" {
		return nil, fmt.Errorf("native tool unavailable for this context")
	}
	args := []string{"native-listen", mesh, p.Host.Session, p.Host.Turn}
	switch method {
	case "bicameral_judge", "bicameral_deliberate":
		var judgment struct {
			Label   *string
			Purpose string
		}
		dec := json.NewDecoder(bytes.NewReader(p.Arguments))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&judgment); err != nil || judgment.Label == nil {
			return nil, fmt.Errorf("expected a judgment label")
		}
		args[0] = "native-judge"
		if method == "bicameral_deliberate" {
			args[0] = "native-deliberate"
		}
		args = append(args, *judgment.Label)
	case "bicameral_verify":
		var task struct{ View, Task, Purpose string }
		dec := json.NewDecoder(bytes.NewReader(p.Arguments))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&task); err != nil || task.View == "" || task.Task == "" {
			return nil, fmt.Errorf("expected a view and task")
		}
		args[0] = "native-verify"
		args = append(args, task.View, task.Task)
	case "bicameral_decide":
		var decision struct{ View, Choice, Purpose string }
		dec := json.NewDecoder(bytes.NewReader(p.Arguments))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&decision); err != nil || decision.View == "" || decision.Choice == "" {
			return nil, fmt.Errorf("expected a view and choice")
		}
		args[0] = "native-decide"
		args = append(args, decision.View, decision.Choice)
	default:
		switch method {
		case "bicameral_observe":
			args[0] = "native-observe"
		case "bicameral_signal":
			args[0] = "native-signal"
		}
		var arguments struct{ Purpose string }
		if len(p.Arguments) > 0 {
			dec := json.NewDecoder(bytes.NewReader(p.Arguments))
			dec.DisallowUnknownFields()
			if err := dec.Decode(&arguments); err != nil {
				return nil, fmt.Errorf("invalid tool arguments")
			}
		}
	}
	var result any
	var err error
	if socket != "" {
		result, err = local.CallNative(socket, args)
	} else {
		result, err = local.CallPeer(instance, args)
	}
	if err != nil {
		return nil, err
	}
	return M{"text": string(result.(json.RawMessage))}, nil
}

func benchmarkCapture(raw json.RawMessage, trace *json.Encoder, received int64) (M, error) {
	host, answer, err := benchmarkAnswer(raw)
	if err != nil {
		return nil, err
	}

	if err := trace.Encode(M{"method": "benchmark_report", "session": host.Session,
		"answer": answer, "received_unix_ns": received}); err != nil {
		return nil, err
	}
	return M{"text": "Answer recorded."}, nil
}

func benchmarkAnswer(raw json.RawMessage) (hostContext, string, error) {
	var envelope struct {
		Arguments json.RawMessage
		Host      hostContext
	}
	if err := json.Unmarshal(raw, &envelope); err != nil || envelope.Host.Session == "" || envelope.Host.Turn == "" {
		return hostContext{}, "", fmt.Errorf("missing benchmark host context")
	}
	var fields struct{ Answer, Purpose string }
	dec := json.NewDecoder(bytes.NewReader(envelope.Arguments))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&fields); err != nil || (fields.Answer != "east" && fields.Answer != "west" && fields.Answer != "pass") {
		return hostContext{}, "", fmt.Errorf("expected one benchmark answer")
	}
	return envelope.Host, fields.Answer, nil
}

var benchmarkSession = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,100}$`)

func benchmarkReveal(raw json.RawMessage, trace *json.Encoder, received int64) (M, error) {
	host, answer, err := benchmarkAnswer(raw)
	if err != nil {
		return nil, err
	}
	dir := os.Getenv("BICAMERAL_BENCHMARK_CONTEXT")
	if !filepath.IsAbs(dir) || !benchmarkSession.MatchString(host.Session) {
		return nil, fmt.Errorf("unauthorized benchmark session")
	}
	path := filepath.Join(dir, host.Session+".json")
	file, err := os.Lstat(path)
	if err != nil || !file.Mode().IsRegular() || file.Mode().Perm() != 0600 || file.Size() > 64<<10 {
		return nil, fmt.Errorf("ordinary reports unavailable")
	}
	data, err := os.ReadFile(path)
	if err != nil || !json.Valid(data) {
		return nil, fmt.Errorf("ordinary reports unavailable")
	}
	if err := trace.Encode(M{"method": "benchmark_reveal", "session": host.Session, "answer": answer,
		"received_unix_ns": received}); err != nil {
		return nil, err
	}
	return M{"text": string(data)}, nil
}
