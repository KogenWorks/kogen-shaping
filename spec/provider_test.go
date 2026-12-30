//go:build spec

package spec

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"
)

type turn struct {
	items      []map[string]any
	stall      time.Duration
	fail       bool
	failStatus int
	failBody   map[string]any
	before     func()
	drop       bool
}

type scripted struct {
	clock *clock

	mu           sync.Mutex
	script       []turn
	next         int
	count        int
	shaper       int
	bodies       []string
	failChecker  string
	failWith     turn
	qClasses     []string
	qRounds      [][]string
	refreshOK    bool
	refreshCalls int
}

func newScripted(clock *clock, script ...turn) *scripted {
	return &scripted{clock: clock, script: script}
}

type clock struct {
	mu  sync.Mutex
	now time.Time
}

func newClock() *clock { return &clock{now: time.Now()} }

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *clock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

func call(id, name string, args any) map[string]any {
	b, _ := json.Marshal(args)
	return map[string]any{"type": "function_call", "call_id": id, "name": name, "arguments": string(b)}
}

func answer(items ...map[string]any) turn { return turn{items: items} }

func textAnswer(text string) turn {
	return turn{items: []map[string]any{{"type": "message", "role": "assistant", "content": []any{map[string]any{"type": "output_text", "text": text}}}}}
}

func stalled() turn { return turn{stall: 30*time.Minute + time.Second} }

func stalledFor(d time.Duration) turn { return turn{stall: d} }

func failTurn() turn { return turn{fail: true} }

func failLogin() turn {
	return turn{fail: true, failStatus: 401, failBody: map[string]any{"error": map[string]any{"code": "unauthorized"}}}
}

func failUsageLimit() turn {
	return turn{fail: true, failStatus: 429, failBody: map[string]any{"error": map[string]any{"code": "subscription_sharing_usage_limit_exceeded", "resets_at": 1893456000}}}
}

func failTransient() turn {
	return turn{fail: true, failStatus: 500, failBody: map[string]any{"error": map[string]any{"code": "server_error", "message": "temporary"}}}
}

func submit(id string, args map[string]any) turn {
	if _, files := args["files"]; files {
		return answer(call(id+"-inspect", "read_file", map[string]any{"path": "README.md"}), call(id, "submit", args))
	}
	return answer(call(id, "submit", args))
}

func ack(id string) turn {
	return submit(id, map[string]any{"files": []any{
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": feature},
	}})
}

func ackFor(id, feat string) turn {
	return submit(id, map[string]any{"files": []any{
		map[string]any{"path": ".kogen/intents/is-even/acceptance.feature", "content": feat},
	}})
}

func refinement(id, path, content string) turn {
	return answer(call(id, "submit_refinement", map[string]any{"files": []any{
		map[string]any{"path": path, "content": content},
	}}))
}

func toolNamed(req map[string]any, name string) bool {
	list, _ := req["tools"].([]any)
	for _, t := range list {
		m, _ := t.(map[string]any)
		if fn, ok := m["function"].(map[string]any); ok {
			m = fn
		}
		if m["name"] == name {
			return true
		}
	}
	return false
}

func (p *scripted) questionCheckItems() []any {
	classes := p.qClasses
	if len(p.qRounds) > 0 {
		classes, p.qRounds = p.qRounds[0], p.qRounds[1:]
	}
	if len(classes) == 0 {
		classes = []string{"ui_ux"}
	}
	items := make([]any, len(classes))
	for i, c := range classes {
		items[i] = map[string]any{"number": i + 1, "class": c, "why": "the owner decides", "decision": ""}
	}
	return items
}

func (p *scripted) RoundTrip(r *http.Request) (*http.Response, error) {
	body, _ := io.ReadAll(r.Body)
	r.Body.Close()

	if r.Header.Get("Content-Type") != "application/json" {
		p.mu.Lock()
		p.refreshCalls++
		ok := p.refreshOK
		p.mu.Unlock()
		header := http.Header{"Content-Type": []string{"application/json"}}
		resp := &http.Response{Header: header, Request: r, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1}
		if ok {
			resp.StatusCode = 200
			resp.Status = "200 OK"
			b, _ := json.Marshal(map[string]any{"access_token": "refreshed", "refresh_token": "refresh2", "expires_in": 3600})
			resp.Body = io.NopCloser(bytes.NewReader(b))
		} else {
			resp.StatusCode = 400
			resp.Status = "400 Bad Request"
			b, _ := json.Marshal(map[string]any{"error": "invalid_grant"})
			resp.Body = io.NopCloser(bytes.NewReader(b))
		}
		return resp, nil
	}

	var req map[string]any
	json.Unmarshal(body, &req)

	p.mu.Lock()
	n := p.count
	p.count++
	p.bodies = append(p.bodies, string(body))
	var t turn
	failed := false
	switch {
	case toolNamed(req, "submit_question_check"):
		if p.failChecker == "submit_question_check" {
			t, failed = p.failWith, true
		} else {
			t = answer(call("question-check", "submit_question_check", map[string]any{"items": p.questionCheckItems()}))
		}
	case toolNamed(req, "submit_decision_check"):
		if p.failChecker == "submit_decision_check" {
			t, failed = p.failWith, true
		} else {
			t = answer(call("decision-check", "submit_decision_check", map[string]any{"items": []any{}}))
		}
	case toolNamed(req, "submit_literal_check"):
		if p.failChecker == "submit_literal_check" {
			t, failed = p.failWith, true
		} else {
			t = answer(call("literal-check", "submit_literal_check", map[string]any{"items": []any{}}))
		}
	case toolNamed(req, "submit_example_check"):
		if p.failChecker == "submit_example_check" {
			t, failed = p.failWith, true
		} else {
			t = answer(call("example-check", "submit_example_check", map[string]any{"items": []any{}}))
		}
	case toolNamed(req, "submit_title_check"):
		if p.failChecker == "submit_title_check" {
			t, failed = p.failWith, true
		} else {
			t = answer(call("title-check", "submit_title_check", map[string]any{"imperative": true, "why": "starts with an imperative verb"}))
		}
	case toolNamed(req, "submit_contract_review"):
		if p.failChecker == "submit_contract_review" {
			t, failed = p.failWith, true
		} else {
			t = answer(call("contract-review", "submit_contract_review", map[string]any{"findings": []any{}, "environment": []any{}}))
		}
	case toolNamed(req, "submit_contract_confirmation"):
		if p.failChecker == "submit_contract_confirmation" {
			t, failed = p.failWith, true
		} else {
			t = answer(call("contract-confirmation", "submit_contract_confirmation", map[string]any{"verdicts": []any{}}))
		}
	default:
		p.shaper++
		if p.next < len(p.script) {
			t = p.script[p.next]
			p.next++
			if t.fail || t.drop {
				failed = true
			}
		} else {
			failed = true
		}
	}
	p.mu.Unlock()
	if t.before != nil {
		t.before()
	}

	if t.drop {
		return nil, errors.New("connection reset by peer")
	}

	header := http.Header{}
	resp := &http.Response{StatusCode: 200, Header: header, Request: r, Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1}
	switch {
	case failed:
		header.Set("Content-Type", "application/json")
		status := t.failStatus
		if status == 0 {
			status = 400
		}
		resp.StatusCode = status
		resp.Status = fmt.Sprintf("%d %s", status, http.StatusText(status))
		errBody := t.failBody
		if errBody == nil {
			errBody = map[string]any{"error": map[string]any{"code": "invalid_request_error", "message": "scripted failure", "type": "invalid_request_error"}}
		}
		b, _ := json.Marshal(errBody)
		resp.Body = io.NopCloser(bytes.NewReader(b))
	case t.stall > 0:
		header.Set("Content-Type", "text/event-stream")
		resp.Status = "200 OK"
		resp.Body = &stallBody{clock: p.clock, d: t.stall}
	default:
		header.Set("Content-Type", "text/event-stream")
		header.Set("X-Request-Id", "req-fixture")
		resp.Status = "200 OK"
		resp.Body = io.NopCloser(bytes.NewReader(wire(t, n)))
	}
	return resp, nil
}

type stallBody struct {
	clock *clock
	d     time.Duration
	once  sync.Once
}

func (b *stallBody) Read([]byte) (int, error) {
	b.once.Do(func() { b.clock.advance(b.d) })
	return 0, io.ErrUnexpectedEOF
}

func (b *stallBody) Close() error { return nil }

func wire(t turn, n int) []byte {
	var out bytes.Buffer
	frame := func(ev any) {
		b, _ := json.Marshal(ev)
		fmt.Fprintf(&out, "data: %s\n\n", b)
	}
	for i, it := range t.items {
		frame(map[string]any{"type": "response.output_item.done", "output_index": i, "item": it})
	}
	frame(map[string]any{"type": "response.completed", "response": map[string]any{
		"id": fmt.Sprintf("resp-%d", n+1), "model": "gpt-6.1-sol", "reasoning": map[string]any{"effort": "high"},
		"usage": map[string]any{
			"input_tokens": 100 + n, "input_tokens_details": map[string]any{"cached_tokens": 40, "cache_write_tokens": 0, "cache_write_tokens_details": map[string]any{"ttl_30m_tokens": 0, "ttl_12h_tokens": 0}},
			"output_tokens": 30, "output_tokens_details": map[string]any{"reasoning_tokens": 10},
		},
	}})
	return out.Bytes()
}

func (p *scripted) requests() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string(nil), p.bodies...)
}
