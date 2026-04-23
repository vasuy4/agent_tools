package llm

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"ai_agent_tools_mcp/internal/config"
	langchainopenai "github.com/tmc/langchaingo/llms/openai"
)

// NativeChatMessage описывает низкоуровневое сообщение чата Ollama для ручного примера.
type NativeChatMessage struct {
	Role      string           `json:"role"`
	Content   string           `json:"content,omitempty"`
	ToolCalls []NativeToolCall `json:"tool_calls,omitempty"`
	ToolName  string           `json:"tool_name,omitempty"`
}

// NativeToolCall описывает вызов инструмента в native-формате ответа Ollama.
type NativeToolCall struct {
	Type     string             `json:"type,omitempty"`
	Function NativeToolFunction `json:"function"`
}

// NativeToolFunction хранит метаданные инструмента и его аргументы для native-вызовов Ollama.
type NativeToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Arguments   map[string]any `json:"arguments,omitempty"`
	Parameters  any            `json:"parameters,omitempty"`
}

// NativeToolSpec описывает схему инструмента, которая отправляется в native API Ollama.
type NativeToolSpec struct {
	Type     string             `json:"type"`
	Function NativeToolFunction `json:"function"`
}

type nativeChatRequest struct {
	Model    string              `json:"model"`
	Messages []NativeChatMessage `json:"messages"`
	Stream   bool                `json:"stream"`
	Tools    []NativeToolSpec    `json:"tools,omitempty"`
	Format   string              `json:"format,omitempty"`
}

type nativeChatResponse struct {
	Message NativeChatMessage `json:"message"`
	Done    bool              `json:"done"`
}

// NativeClient работает напрямую с native endpoint Ollama `/api/chat`.
// Он остаётся в проекте, потому что ручной JSON-loop проще изучать,
// когда каждый запрос и ответ виден явно.
type NativeClient struct {
	BaseURL    string
	Model      string
	HTTPClient *http.Client
}

// NewNativeClient создаёт native-клиент Ollama для учебного примера.
func NewNativeClient(cfg config.Config) *NativeClient {
	return &NativeClient{
		BaseURL: cfg.OllamaBaseURL,
		Model:   cfg.Model,
		HTTPClient: &http.Client{
			Timeout: cfg.RequestTimeout,
		},
	}
}

// Chat отправляет chat-запрос в native API Ollama.
func (c *NativeClient) Chat(
	ctx context.Context,
	messages []NativeChatMessage,
	tools []NativeToolSpec,
	format string,
) (NativeChatMessage, error) {
	requestBody := nativeChatRequest{
		Model:    c.Model,
		Messages: messages,
		Stream:   false,
		Tools:    tools,
		Format:   format,
	}

	payload, err := json.Marshal(requestBody)
	if err != nil {
		return NativeChatMessage{}, err
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.BaseURL+"/api/chat",
		bytes.NewReader(payload),
	)
	if err != nil {
		return NativeChatMessage{}, err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := c.HTTPClient.Do(request)
	if err != nil {
		return NativeChatMessage{}, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return NativeChatMessage{}, err
	}

	if response.StatusCode >= http.StatusMultipleChoices {
		return NativeChatMessage{}, fmt.Errorf("ollama returned %s: %s", response.Status, string(body))
	}

	var decoded nativeChatResponse
	if err := json.Unmarshal(body, &decoded); err != nil {
		return NativeChatMessage{}, fmt.Errorf("cannot decode Ollama response: %w; raw: %s", err, string(body))
	}

	return decoded.Message, nil
}

// NewLangChainClient создаёт основной LLM-клиент проекта.
// Здесь намеренно используется OpenAI-совместимый transport из langchaingo
// поверх endpoint Ollama `/v1`, потому что текущий адаптер langchaingo для Ollama
// не поддерживает tool-calling.
func NewLangChainClient(cfg config.Config) (*langchainopenai.LLM, error) {
	httpClient := &http.Client{
		Timeout: cfg.RequestTimeout,
	}

	return langchainopenai.New(
		langchainopenai.WithBaseURL(cfg.OllamaOpenAIBaseURL),
		langchainopenai.WithModel(cfg.Model),
		langchainopenai.WithToken(cfg.OpenAIToken),
		langchainopenai.WithHTTPClient(httpClient),
	)
}
