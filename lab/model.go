package main

import (
	"bicameral-protocol/wire"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const model = "gemma4:latest"
const reservation = 513

var client = &http.Client{Transport: &http.Transport{Proxy: nil}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func api(ctx context.Context, path string, body any, out any) error {
	method := "GET"
	var data []byte
	if body != nil {
		method = "POST"
		data, _ = json.Marshal(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:11434/api/"+path, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	r, err := client.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("Ollama HTTP %d", r.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(out)
}
func identify(ctx context.Context, j *journal) error {
	var tags struct {
		Models []struct {
			Name, Digest string
			Size         int64
			Remote       string `json:"remote_host"`
			Details      struct{ Format string }
		}
	}
	if err := api(ctx, "tags", nil, &tags); err != nil {
		return err
	}
	for _, m := range tags.Models {
		if m.Name == model && m.Remote == "" && m.Size > 1<<20 && m.Details.Format == "gguf" && len(m.Digest) == 64 {
			return j.add("model", m)
		}
	}
	return fmt.Errorf("missing local GGUF %s", model)
}
func decide(ctx context.Context, c wire.Config, q wire.Choice, s *summary, j *journal) (int, error) {
	if s.Calls >= c.Calls || s.Reserved+reservation > c.Tokens {
		return 0, fmt.Errorf("model budget exhausted")
	}
	prompt := fmt.Sprintf("Choose the stronger symbol. A score %.5f. B score %.5f. Answer only A or B.", q.ScoreA, q.ScoreB)
	body := map[string]any{"model": model, "prompt": prompt, "think": false, "stream": false, "options": map[string]any{"temperature": 0, "seed": 42, "num_predict": 1, "num_ctx": 512}}
	if err := j.add("request", map[string]any{"choice": q, "body": body}); err != nil {
		return 0, err
	}
	s.Calls++
	s.Reserved += reservation
	var raw json.RawMessage
	if err := api(ctx, "generate", body, &raw); err != nil {
		return 0, err
	}
	if err := j.add("response", raw); err != nil {
		return 0, err
	}
	var r struct {
		Response string
		Done     bool
		Eval     int `json:"eval_count"`
		Prompt   int `json:"prompt_eval_count"`
	}
	if json.Unmarshal(raw, &r) != nil || !r.Done || r.Eval != 1 || r.Prompt < 1 || r.Prompt > 512 {
		return 0, fmt.Errorf("invalid model counts")
	}
	s.Tokens += r.Prompt + r.Eval
	switch strings.TrimSpace(r.Response) {
	case "A":
		return q.A, nil
	case "B":
		return q.B, nil
	}
	return 0, fmt.Errorf("invalid one-token answer")
}
