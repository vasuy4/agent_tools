package agent

import (
	"context"
	"errors"
	"fmt"

	projecttools "ai_agent_tools_mcp/internal/tools"
	"github.com/tmc/langchaingo/llms"
)

// ErrToolLoopExceeded возвращается, когда библиотечный цикл инструментов не успевает завершиться.
var ErrToolLoopExceeded = errors.New("tool loop exceeded max steps")

// ChatSession хранит историю сообщений для основного stateful airline-демо.
type ChatSession struct {
	Model    llms.Model
	Registry *projecttools.Registry
	Messages []llms.MessageContent
	MaxSteps int
}

// NewChatSession создаёт новую stateful-сессию чата.
func NewChatSession(
	model llms.Model,
	systemPrompt string,
	registry *projecttools.Registry,
	maxSteps int,
) *ChatSession {
	if maxSteps <= 0 {
		maxSteps = 8
	}

	return &ChatSession{
		Model:    model,
		Registry: registry,
		Messages: []llms.MessageContent{
			llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt),
		},
		MaxSteps: maxSteps,
	}
}

// Ask добавляет сообщение пользователя, запускает цикл инструментов и возвращает финальный ответ ассистента.
func (c *ChatSession) Ask(ctx context.Context, userText string) (string, error) {
	c.Messages = append(c.Messages, llms.TextParts(llms.ChatMessageTypeHuman, userText))

	for step := 0; step < c.MaxSteps; step++ {
		response, err := c.Model.GenerateContent(
			ctx,
			c.Messages,
			llms.WithTools(c.Registry.LangChainSpecs()),
			llms.WithToolChoice("auto"),
			llms.WithTemperature(0),
		)
		if err != nil {
			return "", err
		}

		if len(response.Choices) == 0 {
			return "", errors.New("model returned no choices")
		}

		choice := response.Choices[0]
		c.Messages = append(c.Messages, assistantMessageFromChoice(choice))

		if len(choice.ToolCalls) == 0 {
			return choice.Content, nil
		}

		for _, call := range choice.ToolCalls {
			if call.FunctionCall == nil {
				return "", fmt.Errorf("tool call %q has no function payload", call.ID)
			}

			toolResult := c.Registry.ExecuteJSON(
				ctx,
				call.FunctionCall.Name,
				[]byte(call.FunctionCall.Arguments),
			)

			c.Messages = append(c.Messages, llms.MessageContent{
				Role: llms.ChatMessageTypeTool,
				Parts: []llms.ContentPart{
					llms.ToolCallResponse{
						ToolCallID: call.ID,
						Name:       call.FunctionCall.Name,
						Content:    toolResult,
					},
				},
			})
		}
	}

	return "", ErrToolLoopExceeded
}

func assistantMessageFromChoice(choice *llms.ContentChoice) llms.MessageContent {
	parts := make([]llms.ContentPart, 0, 1+len(choice.ToolCalls))

	if choice.Content != "" {
		parts = append(parts, llms.TextPart(choice.Content))
	}

	// Важно сохранить исходные объекты tool call в истории.
	// Следующий запрос использует их, чтобы модель связала ответ инструмента с нужным call ID.
	for _, call := range choice.ToolCalls {
		parts = append(parts, call)
	}

	return llms.MessageContent{
		Role:  llms.ChatMessageTypeAI,
		Parts: parts,
	}
}
