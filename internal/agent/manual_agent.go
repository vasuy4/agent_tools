package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"ai_agent_tools_mcp/internal/llm"
	projecttools "ai_agent_tools_mcp/internal/tools"
)

// ErrManualLoopExceeded возвращается, когда ручной JSON-loop не смог завершиться.
var ErrManualLoopExceeded = errors.New("manual agent exceeded max steps")

// ManualAgent — это минимальный учебный пример.
// Он не использует встроенный tool-calling и явно показывает базовый JSON loop.
type ManualAgent struct {
	Client       *llm.NativeClient
	Registry     *projecttools.Registry
	SystemPrompt string
	MaxSteps     int
}

// ManualDecision описывает JSON-контракт, который ручной пример ожидает от модели.
type ManualDecision struct {
	Type      string          `json:"type"`
	Name      string          `json:"name,omitempty"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
	Answer    string          `json:"answer,omitempty"`
}

// NewManualAgent создаёт агента с ручным JSON-loop.
func NewManualAgent(
	client *llm.NativeClient,
	registry *projecttools.Registry,
	systemPrompt string,
	maxSteps int,
) *ManualAgent {
	if maxSteps <= 0 {
		maxSteps = 8
	}

	return &ManualAgent{
		Client:       client,
		Registry:     registry,
		SystemPrompt: systemPrompt,
		MaxSteps:     maxSteps,
	}
}

// Run проводит один пользовательский запрос через ручной цикл.
func (a *ManualAgent) Run(ctx context.Context, userText string) (string, error) {
	messages := []llm.NativeChatMessage{
		{Role: "system", Content: a.SystemPrompt},
		{Role: "user", Content: userText},
	}

	for step := 0; step < a.MaxSteps; step++ {
		response, err := a.Client.Chat(ctx, messages, nil, "json")
		if err != nil {
			return "", err
		}

		messages = append(messages, response)

		decision, err := decodeManualDecision(response)
		if err != nil {
			return "", err
		}

		switch decision.Type {
		case "tool_call":
			toolResult := a.Registry.ExecuteJSON(ctx, decision.Name, decision.Arguments)

			// Возвращаем результат инструмента как обычное пользовательское сообщение,
			// чтобы цикл оставался прозрачным и понятным без скрытой логики фреймворка.
			messages = append(messages, llm.NativeChatMessage{
				Role: "user",
				Content: fmt.Sprintf(
					"Результат инструмента %q: %s\nПродолжай и снова ответь ровно одним JSON-объектом.",
					decision.Name,
					toolResult,
				),
			})
		case "final":
			return decision.Answer, nil
		default:
			return "", fmt.Errorf("unexpected decision type: %s", decision.Type)
		}
	}

	return "", ErrManualLoopExceeded
}

func decodeManualDecision(response llm.NativeChatMessage) (ManualDecision, error) {
	rawContent := strings.TrimSpace(response.Content)
	if rawContent != "" {
		decision, ok, err := normalizeManualDecision([]byte(rawContent), "")
		if err != nil {
			return ManualDecision{}, fmt.Errorf("model returned invalid JSON: %w; raw: %s", err, rawContent)
		}
		if ok {
			return decision, nil
		}

		return ManualDecision{}, fmt.Errorf("cannot normalize manual decision from content: %s", rawContent)
	}

	// Ollama может самостоятельно распарсить JSON-ответ ассистента в native tool_calls.
	// В этом случае мы восстанавливаем исходное решение из аргументов первого вызова.
	if len(response.ToolCalls) > 0 {
		toolCall := response.ToolCalls[0]
		payload, err := json.Marshal(toolCall.Function.Arguments)
		if err != nil {
			return ManualDecision{}, fmt.Errorf("cannot decode Ollama tool call payload: %w", err)
		}

		decision, ok, err := normalizeManualDecision(payload, toolCall.Function.Name)
		if err != nil {
			return ManualDecision{}, fmt.Errorf("cannot decode decision from Ollama tool call: %w; raw: %s", err, string(payload))
		}
		if ok {
			return decision, nil
		}

		return ManualDecision{}, fmt.Errorf("ollama tool call payload does not contain decision type: %s", string(payload))
	}

	return ManualDecision{}, errors.New("model returned neither JSON content nor tool call payload")
}

func normalizeManualDecision(payload []byte, toolName string) (ManualDecision, bool, error) {
	var decision ManualDecision
	if err := json.Unmarshal(payload, &decision); err != nil {
		return ManualDecision{}, false, err
	}
	if decision.Type != "" {
		return decision, true, nil
	}

	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return ManualDecision{}, false, err
	}

	if answerRaw, ok := envelope["answer"]; ok {
		var answer string
		if err := json.Unmarshal(answerRaw, &answer); err != nil {
			return ManualDecision{}, false, err
		}

		return ManualDecision{
			Type:   "final",
			Answer: answer,
		}, true, nil
	}

	if nameRaw, ok := envelope["name"]; ok {
		argumentsRaw, hasArguments := envelope["arguments"]
		if hasArguments {
			var name string
			if err := json.Unmarshal(nameRaw, &name); err != nil {
				return ManualDecision{}, false, err
			}

			return ManualDecision{
				Type:      "tool_call",
				Name:      name,
				Arguments: argumentsRaw,
			}, true, nil
		}
	}

	// Некоторые ответы Ollama уже содержат имя native function call
	// и передают в payload только сырые аргументы.
	// Здесь мы приводим такую форму к формату ручного решения, который ожидает этот пример.
	if toolName != "" && toolName != "tool_call" {
		return ManualDecision{
			Type:      "tool_call",
			Name:      toolName,
			Arguments: json.RawMessage(payload),
		}, true, nil
	}

	return ManualDecision{}, false, nil
}
