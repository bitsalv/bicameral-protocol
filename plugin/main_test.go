package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestHandshake(t *testing.T) {
	var buf bytes.Buffer
	err := serve(strings.NewReader(`{"jsonrpc":"2.0","id":0,"method":"command","params":{"name":"bicameral"}}
{"jsonrpc":"2.0","id":1,"method":"hello"}
{"jsonrpc":"2.0","id":2,"method":"command","params":{"name":"bicameral","args":["help"]}}
{"jsonrpc":"2.0","id":3,"method":"shutdown"}`), &buf)
	if err != nil || !strings.Contains(buf.String(), "missing hello") || !strings.Contains(buf.String(), "verify ID") || strings.Count(buf.String(), "\n") != 4 {
		t.Fatal(buf.String(), err)
	}
}
