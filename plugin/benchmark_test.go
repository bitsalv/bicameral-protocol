package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBenchmarkCaptureExposesOnlyControlTool(t *testing.T) {
	t.Setenv("BICAMERAL_BENCHMARK_CAPTURE", "1")
	t.Setenv("BICAMERAL_NATIVE_INSTANCE", "sandbox")
	t.Setenv("BICAMERAL_NATIVE_MESH", "demo")
	request := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"hello"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"benchmark_report","params":{"arguments":{"answer":"east","session":"foreign"},"host":{"session":"trusted","turn":"turn-1"}}}
{"jsonrpc":"2.0","id":4,"method":"benchmark_report","params":{"arguments":{"answer":"west","purpose":"record report"},"host":{"session":"trusted","turn":"turn-1"}}}
`)
	var responses, trace bytes.Buffer
	if err := serveWithTrace(request, &responses, json.NewEncoder(&trace)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(responses.String(), "benchmark_report") || strings.Contains(responses.String(), "bicameral_decide") {
		t.Fatal(responses.String())
	}
	var report struct{ Method, Session, Answer string }
	if err := json.Unmarshal(trace.Bytes(), &report); err != nil {
		t.Fatal(err, trace.String())
	}
	if report.Method != "benchmark_report" || report.Session != "trusted" || report.Answer != "west" {
		t.Fatal(report)
	}
}

func TestResourceControlRevealsOnlyItsConfiguredContext(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("BICAMERAL_BENCHMARK_CONTEXT", dir)
	if err := os.WriteFile(filepath.Join(dir, "local.json"), []byte(`{"neighbor_reports":[{"label":"west"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	var trace bytes.Buffer
	enc := json.NewEncoder(&trace)
	if _, err := benchmarkReveal(json.RawMessage(`{"arguments":{"answer":"east"},"host":{"session":"foreign","turn":"1"}}`), enc, 10); err == nil {
		t.Fatal("foreign control received local reports")
	}
	got, err := benchmarkReveal(json.RawMessage(`{"arguments":{"answer":"east"},"host":{"session":"local","turn":"1"}}`), enc, 20)
	if err != nil || !strings.Contains(got["text"].(string), "west") {
		t.Fatal(got, err)
	}
	if lines := strings.Count(trace.String(), "benchmark_reveal"); lines != 1 {
		t.Fatal(trace.String())
	}
}
