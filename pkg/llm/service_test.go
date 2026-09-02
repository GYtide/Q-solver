package llm

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"Q-Solver/pkg/config"
)

func TestServiceTestConnectionUsesProvidedBaseURL(t *testing.T) {
	savedURLServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer savedURLServer.Close()

	testURLServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"id":"chatcmpl-test","object":"chat.completion","created":1,"model":"test-model","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}]}`)
	}))
	defer testURLServer.Close()

	service := &Service{config: config.Config{BaseURL: savedURLServer.URL}}
	if message := service.TestConnection(context.Background(), "test-key", "test-model", testURLServer.URL); message != "" {
		t.Fatalf("TestConnection() = %q, want success using provided Base URL", message)
	}
}
