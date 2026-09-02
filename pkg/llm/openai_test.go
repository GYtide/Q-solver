package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"Q-Solver/pkg/config"
)

func TestGenerateContentStreamSkipsSSEKeepAliveEvents(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher := w.(http.Flusher)

		_, _ = fmt.Fprint(w, ": keep-alive\n\n")
		flusher.Flush()
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chatcmpl-test\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"test-model\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"hello\"},\"finish_reason\":null}]}\n\n")
		flusher.Flush()
		_, _ = fmt.Fprint(w, ": keep-alive\n\n")
		flusher.Flush()
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chatcmpl-test\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"test-model\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\" world\"},\"finish_reason\":null}]}\n\n")
		flusher.Flush()
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	adapter := NewOpenAIAdapter(&config.Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
		Model:   "test-model",
	})

	message, err := adapter.GenerateContentStream(
		context.Background(),
		[]Message{{Role: RoleUser, Content: "hello"}},
		nil,
	)
	if err != nil {
		t.Fatalf("GenerateContentStream() error = %v", err)
	}
	if message.Content != "hello world" {
		t.Fatalf("GenerateContentStream() content = %q, want %q", message.Content, "hello world")
	}
}

func TestGenerateContentStreamSendsImageDataURL(t *testing.T) {
	const imageURL = "data:image/png;base64,AA=="

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Messages []struct {
				Content json.RawMessage `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Errorf("decode request: %v", err)
			return
		}

		if len(request.Messages) != 1 {
			t.Errorf("request messages = %d, want 1", len(request.Messages))
			return
		}

		var parts []struct {
			Type     string `json:"type"`
			Text     string `json:"text"`
			ImageURL struct {
				URL string `json:"url"`
			} `json:"image_url"`
		}
		if err := json.Unmarshal(request.Messages[0].Content, &parts); err != nil {
			t.Errorf("decode message parts: %v", err)
			return
		}
		if len(parts) != 2 {
			t.Errorf("message parts = %d, want 2", len(parts))
			return
		}
		if parts[0].Type != "text" || parts[0].Text != "describe this image" {
			t.Errorf("text part = %#v, want describe this image", parts[0])
		}
		if parts[1].Type != "image_url" || parts[1].ImageURL.URL != imageURL {
			t.Errorf("image part = %#v, want data URL %q", parts[1], imageURL)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, ": keep-alive\n\n")
		_, _ = fmt.Fprint(w, "data: {\"id\":\"chatcmpl-test\",\"object\":\"chat.completion.chunk\",\"created\":1,\"model\":\"test-model\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"ok\"},\"finish_reason\":null}]}\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	adapter := NewOpenAIAdapter(&config.Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
		Model:   "test-model",
	})

	message, err := adapter.GenerateContentStream(
		context.Background(),
		[]Message{{
			Role: RoleUser,
			Parts: []ContentPart{
				TextPart("describe this image"),
				ImagePart(imageURL),
			},
		}},
		nil,
	)
	if err != nil {
		t.Fatalf("GenerateContentStream() error = %v", err)
	}
	if message.Content != "ok" {
		t.Fatalf("GenerateContentStream() content = %q, want %q", message.Content, "ok")
	}
}

func TestTestChatReturnsUpstreamErrorMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, `{"error":{"message":"image format unsupported","type":"invalid_request_error","code":"invalid_image"}}`)
	}))
	defer server.Close()

	adapter := NewOpenAIAdapter(&config.Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
		Model:   "test-model",
	})

	err := adapter.TestChat(context.Background())
	if err == nil {
		t.Fatal("TestChat() error = nil, want upstream error")
	}
	if err.Error() != "image format unsupported" {
		t.Fatalf("TestChat() error = %q, want %q", err.Error(), "image format unsupported")
	}
}

func TestGenerateContentStreamReportsMalformedSSE(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = fmt.Fprint(w, "data: {not-json}\n\n")
	}))
	defer server.Close()

	adapter := NewOpenAIAdapter(&config.Config{
		APIKey:  "test-key",
		BaseURL: server.URL,
		Model:   "test-model",
	})

	_, err := adapter.GenerateContentStream(
		context.Background(),
		[]Message{{Role: RoleUser, Content: "hello"}},
		nil,
	)
	if err == nil {
		t.Fatal("GenerateContentStream() error = nil, want malformed SSE error")
	}
	if err.Error() != "流式响应格式异常，请检查 API 服务端或中转服务的 SSE 兼容性" {
		t.Fatalf("GenerateContentStream() error = %q, want stream protocol diagnostic", err.Error())
	}
}

func TestTestChatReportsCancellation(t *testing.T) {
	adapter := NewOpenAIAdapter(&config.Config{
		APIKey:  "test-key",
		BaseURL: "http://127.0.0.1:1",
		Model:   "test-model",
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := adapter.TestChat(ctx)
	if err == nil {
		t.Fatal("TestChat() error = nil, want cancellation error")
	}
	if err.Error() != "请求已取消" {
		t.Fatalf("TestChat() error = %q, want %q", err.Error(), "请求已取消")
	}
}
