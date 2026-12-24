package opencode

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"testing"
)

var hexProjectID = regexp.MustCompile(`^[0-9a-f]{40}$`)

func TestActiveProbeRequestShape(t *testing.T) {
	probe := NewActiveProbe("https://opencode.ai/inference")
	req, err := probe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodPost {
		t.Errorf("method = %s, want POST", req.Method)
	}
	if got := req.URL.String(); got != "https://opencode.ai/inference/openai/v1/chat/completions" {
		t.Errorf("url = %s", got)
	}
	if got := req.Header.Get("Authorization"); got != "Bearer public" {
		t.Errorf("authorization = %q", got)
	}
	if got := req.Header.Get("User-Agent"); got != "opencode/latest/2.1.1/cli" {
		t.Errorf("user-agent = %q", got)
	}
	if got := req.Header.Get("x-opencode-client"); got != "cli" {
		t.Errorf("x-opencode-client = %q", got)
	}
	session := req.Header.Get("x-opencode-session")
	if session == "" {
		t.Error("x-opencode-session is empty")
	}
	for _, key := range []string{"x-opencode-session-id", "x-session-affinity", "X-Session-Id"} {
		if got := req.Header.Get(key); got != session {
			t.Errorf("%s = %q, want the session id %q", key, got, session)
		}
	}
	if got := req.Header.Get("x-opencode-project"); !hexProjectID.MatchString(got) {
		t.Errorf("x-opencode-project = %q, want 40 hex characters", got)
	}

	body, err := io.ReadAll(req.Body)
	if err != nil {
		t.Fatal(err)
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["model"] != "big-pickle" || ProbeModel != "big-pickle" {
		t.Errorf("model = %v (ProbeModel = %s), want big-pickle", payload["model"], ProbeModel)
	}
	if payload["stream"] != true {
		t.Errorf("stream = %v, want true", payload["stream"])
	}
	messages, _ := payload["messages"].([]any)
	if len(messages) != 1 {
		t.Fatalf("messages = %v, want one message", payload["messages"])
	}
	message, _ := messages[0].(map[string]any)
	if message["role"] != "user" || message["content"] != probePrompt {
		t.Errorf("message = %v", message)
	}
}

func TestActiveProbeUsesFlatRouteForOtherBases(t *testing.T) {
	probe := NewActiveProbe("http://127.0.0.1:9999/")
	req, err := probe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := req.URL.String(); got != "http://127.0.0.1:9999/v1/chat/completions" {
		t.Errorf("url = %s", got)
	}
}

func TestActiveProbeBuildsFreshSessionPerRequest(t *testing.T) {
	probe := NewActiveProbe("https://opencode.ai/inference")
	first, err := probe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, err := probe(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if first.Header.Get("x-opencode-session") == second.Header.Get("x-opencode-session") {
		t.Error("two probes reused the same session id")
	}
	if first.Header.Get("x-opencode-project") == second.Header.Get("x-opencode-project") {
		t.Error("two probes reused the same project id")
	}
}
