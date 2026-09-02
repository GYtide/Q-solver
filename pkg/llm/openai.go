package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"Q-Solver/pkg/config"
	"Q-Solver/pkg/logger"

	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

type OpenAIAdapter struct {
	client *openai.Client
	config *config.Config
}

func NewOpenAIAdapter(cfg *config.Config) *OpenAIAdapter {
	model := cfg.Model
	if model == "" {
		model = openai.ChatModelGPT4o
	}

	baseURL := strings.TrimSpace(cfg.BaseURL)
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}

	opts := []option.RequestOption{
		option.WithAPIKey(cfg.APIKey),
		option.WithBaseURL(baseURL),
	}

	client := openai.NewClient(opts...)

	return &OpenAIAdapter{
		client: &client,
		config: cfg,
	}
}

func (a *OpenAIAdapter) toOpenAIMessages(messages []Message) []openai.ChatCompletionMessageParamUnion {
	result := make([]openai.ChatCompletionMessageParamUnion, 0, len(messages))

	for _, msg := range messages {
		switch msg.Role {
		case RoleSystem:
			result = append(result, openai.SystemMessage(msg.Content))

		case RoleUser:
			if len(msg.Parts) > 0 {
				result = append(result, openai.UserMessage(a.toOpenAIParts(msg.Parts)))
			} else {
				result = append(result, openai.UserMessage(msg.Content))
			}

		case RoleAssistant:
			result = append(result, openai.AssistantMessage(msg.Content))
		}
	}

	return result
}

func (a *OpenAIAdapter) toOpenAIParts(parts []ContentPart) []openai.ChatCompletionContentPartUnionParam {
	result := make([]openai.ChatCompletionContentPartUnionParam, 0, len(parts))

	for _, part := range parts {
		switch part.Type {
		case ContentText:
			result = append(result, openai.TextContentPart(part.Text))
		case ContentImage, ContentPDF:
			result = append(result, openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{
				URL: part.Base64,
			}))
		}
	}

	return result
}

func (a *OpenAIAdapter) GenerateContentStream(ctx context.Context, messages []Message, onChunk StreamCallback) (Message, error) {
	openaiMessages := a.toOpenAIMessages(messages)

	stream := a.client.Chat.Completions.NewStreaming(ctx, openai.ChatCompletionNewParams{
		Model:    a.config.Model,
		Messages: openaiMessages,
	})

	defer stream.Close()

	var fullContent strings.Builder
	var fullThinking strings.Builder

	for stream.Next() {
		evt := stream.Current()

		if len(evt.Choices) > 0 {
			if thinkingRaw, ok := evt.Choices[0].Delta.JSON.ExtraFields["reasoning"]; ok {
				a.handleThinkingChunk(thinkingRaw.Raw(), &fullThinking, onChunk)
			} else if thinkingRaw, ok := evt.Choices[0].Delta.JSON.ExtraFields["reasoning_content"]; ok {
				a.handleThinkingChunk(thinkingRaw.Raw(), &fullThinking, onChunk)
			}

			content := evt.Choices[0].Delta.Content
			if content != "" {
				fullContent.WriteString(content)
				if onChunk != nil {
					onChunk(StreamChunk{Type: ChunkContent, Content: content})
				}
			}
		}
	}

	if err := stream.Err(); err != nil {
		if isStreamProtocolError(err) {
			return Message{}, fmt.Errorf("流式响应格式异常，请检查 API 服务端或中转服务的 SSE 兼容性")
		}
		return Message{}, a.parseError(err)
	}

	return Message{
		Role:     RoleAssistant,
		Content:  fullContent.String(),
		Thinking: fullThinking.String(),
	}, nil
}

func (a *OpenAIAdapter) handleThinkingChunk(rawJSON string, builder *strings.Builder, onChunk StreamCallback) {
	var decoded string
	if err := json.Unmarshal([]byte(rawJSON), &decoded); err != nil {
		logger.Printf("解析思考过程失败: %v", err)
		return
	}
	builder.WriteString(decoded)
	if onChunk != nil {
		onChunk(StreamChunk{Type: ChunkThinking, Content: decoded})
	}
}

func (a *OpenAIAdapter) parseError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("请求已取消")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("请求超时")
	}

	var apiErr *openai.Error
	if errors.As(err, &apiErr) && apiErr.Message != "" {
		return fmt.Errorf("%s", apiErr.Message)
	}

	errStr := err.Error()

	startIndex := strings.Index(errStr, "{")
	if startIndex == -1 {
		return fmt.Errorf("请求失败，请稍后重试")
	}

	jsonPart := errStr[startIndex:]
	var response struct {
		StatusCode int    `json:"statusCode"`
		Code       string `json:"code"`
		Message    string `json:"message"`
		Type       string `json:"type"`
	}

	if parseErr := json.Unmarshal([]byte(jsonPart), &response); parseErr != nil {
		return fmt.Errorf("请求失败，请稍后重试")
	}

	if response.Message != "" {
		return fmt.Errorf("%s", response.Message)
	}

	return fmt.Errorf("请求失败，请稍后重试")
}

func isStreamProtocolError(err error) bool {
	if err == nil {
		return false
	}

	errStr := err.Error()
	return strings.Contains(errStr, "unexpected end of JSON input") ||
		strings.Contains(errStr, "invalid character") ||
		strings.Contains(errStr, "cannot unmarshal")
}

func (a *OpenAIAdapter) TestChat(ctx context.Context) error {
	_, err := a.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model: a.config.Model,
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage("hi"),
		},
		MaxTokens: openai.Int(17),
	})
	if err != nil {
		return a.parseError(err)
	}
	return nil
}

func (a *OpenAIAdapter) GenerateContent(ctx context.Context, model string, messages []Message) (Message, error) {
	if model == "" {
		model = a.config.Model
	}

	openaiMessages := a.toOpenAIMessages(messages)

	resp, err := a.client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
		Model:    model,
		Messages: openaiMessages,
	})

	if err != nil {
		return Message{}, a.parseError(err)
	}

	content := ""
	if len(resp.Choices) > 0 {
		content = resp.Choices[0].Message.Content
	}

	return Message{
		Role:    RoleAssistant,
		Content: content,
	}, nil
}

func (a *OpenAIAdapter) GetModels(ctx context.Context) ([]string, error) {
	resp, err := a.client.Models.List(ctx)
	if err != nil {
		logger.Println("获取模型失败:", err.Error())
		return nil, a.parseError(err)
	}

	var models []string
	for _, m := range resp.Data {
		models = append(models, m.ID)
	}
	return models, nil
}
