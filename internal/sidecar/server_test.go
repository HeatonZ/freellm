package sidecar

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/zhuweiyou/freellm/internal/model"
)

type fakeInstance struct {
	shutdown bool
	err      error
}

func (i *fakeInstance) Shutdown()    { i.shutdown = true }
func (i *fakeInstance) Error() error { return i.err }

type fakeFactory struct {
	started []Spec
	last    *fakeInstance
	models  []model.ModelInfo
	channel string
}

func (f *fakeFactory) Start(_ context.Context, spec Spec) (Instance, error) {
	f.started = append(f.started, spec)
	f.last = &fakeInstance{}
	return f.last, nil
}

func (f *fakeFactory) Models(channel string) ([]model.ModelInfo, error) {
	f.channel = channel
	return f.models, nil
}

func TestServerHealthIsPublicAndInstancesRequireKey(t *testing.T) {
	server := NewServer(context.Background(), "control-key", &fakeFactory{})
	handler := server.Handler()

	health := httptest.NewRecorder()
	handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d", health.Code)
	}

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/instances", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d", unauthorized.Code)
	}
}

func TestServerCreateListRemove(t *testing.T) {
	factory := &fakeFactory{}
	server := NewServer(context.Background(), "control-key", factory)
	handler := server.Handler()

	body := `{"channel":"kilo","subscription":"https://example.com/sub.yaml","strategy":"round-robin"}`
	create := httptest.NewRequest(http.MethodPost, "/instances", strings.NewReader(body))
	create.Header.Set("x-magpie-key", "control-key")
	createRecorder := httptest.NewRecorder()
	handler.ServeHTTP(createRecorder, create)
	if createRecorder.Code != http.StatusOK {
		t.Fatalf("create status = %d body=%s", createRecorder.Code, createRecorder.Body.String())
	}
	var created InstanceResponse
	if err := json.Unmarshal(createRecorder.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created.Channel != "kilo" || created.Strategy != model.StrategyRoundRobin || created.ID == "" || created.Port == 0 {
		t.Fatalf("created response = %+v", created)
	}
	if len(factory.started) != 1 || factory.started[0].Strategy != model.StrategyRoundRobin {
		t.Fatalf("factory specs = %+v", factory.started)
	}

	list := httptest.NewRequest(http.MethodGet, "/instances", nil)
	list.Header.Set("x-magpie-key", "control-key")
	listRecorder := httptest.NewRecorder()
	handler.ServeHTTP(listRecorder, list)
	if listRecorder.Code != http.StatusOK || !strings.Contains(listRecorder.Body.String(), created.ID) {
		t.Fatalf("list status = %d body=%s", listRecorder.Code, listRecorder.Body.String())
	}

	remove := httptest.NewRequest(http.MethodDelete, "/instances/"+created.ID, nil)
	remove.Header.Set("x-magpie-key", "control-key")
	removeRecorder := httptest.NewRecorder()
	handler.ServeHTTP(removeRecorder, remove)
	if removeRecorder.Code != http.StatusOK {
		t.Fatalf("remove status = %d", removeRecorder.Code)
	}
	if !factory.last.shutdown {
		t.Fatal("instance was not shut down")
	}
}

func TestServerRejectsUnknownChannel(t *testing.T) {
	server := NewServer(context.Background(), "control-key", &fakeFactory{})
	req := httptest.NewRequest(http.MethodPost, "/instances", strings.NewReader(`{"channel":"unknown","subscription":"x","strategy":"fill-first"}`))
	req.Header.Set("x-magpie-key", "control-key")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestServerModelsDoNotNeedAnInstance(t *testing.T) {
	factory := &fakeFactory{models: []model.ModelInfo{{ID: "big-pickle", Name: "big-pickle"}}}
	server := NewServer(context.Background(), "control-key", factory)
	handler := server.Handler()

	unauthorized := httptest.NewRecorder()
	handler.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/models?channel=opencode", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want 401", unauthorized.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/models?channel=opencode", nil)
	req.Header.Set("x-magpie-key", "control-key")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if factory.channel != "opencode" || !strings.Contains(rec.Body.String(), `"big-pickle"`) {
		t.Fatalf("channel = %q body = %s", factory.channel, rec.Body.String())
	}
	if len(factory.started) != 0 {
		t.Fatalf("models endpoint started %d instances", len(factory.started))
	}

	bad := httptest.NewRequest(http.MethodGet, "/models?channel=unknown", nil)
	bad.Header.Set("x-magpie-key", "control-key")
	badRec := httptest.NewRecorder()
	handler.ServeHTTP(badRec, bad)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("bad channel status = %d, want 400", badRec.Code)
	}
}
