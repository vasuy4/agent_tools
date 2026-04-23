package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
)

// Executor выполняет инструмент, получая сырые JSON-аргументы.
type Executor func(ctx context.Context, arguments json.RawMessage) (any, error)

// Tool описывает один вызываемый инструмент и его JSON schema.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
	Execute     Executor
}

// LangChainSpec преобразует инструмент проекта в схему инструмента для langchaingo.
func (t Tool) LangChainSpec() llms.Tool {
	return llms.Tool{
		Type: "function",
		Function: &llms.FunctionDefinition{
			Name:        t.Name,
			Description: t.Description,
			Parameters:  t.InputSchema,
		},
	}
}

// PromptDescription возвращает читаемое описание инструмента для ручного prompt.
func (t Tool) PromptDescription() string {
	schemaBytes, _ := json.MarshalIndent(t.InputSchema, "", "  ")
	return fmt.Sprintf(
		"Инструмент: %s\nОписание: %s\nJSON schema аргументов:\n%s",
		t.Name,
		t.Description,
		indent(string(schemaBytes), "  "),
	)
}

// Registry хранит инструменты по имени и сохраняет порядок их объявления для prompt.
type Registry struct {
	ordered []Tool
	byName  map[string]Tool
}

// NewRegistry создаёт новый реестр инструментов.
func NewRegistry(tools ...Tool) *Registry {
	registry := &Registry{
		ordered: make([]Tool, 0, len(tools)),
		byName:  make(map[string]Tool, len(tools)),
	}

	for _, tool := range tools {
		registry.Add(tool)
	}

	return registry
}

// Add регистрирует ещё один инструмент.
func (r *Registry) Add(tool Tool) {
	r.ordered = append(r.ordered, tool)
	r.byName[tool.Name] = tool
}

// LangChainSpecs возвращает все инструменты в формате langchaingo.
func (r *Registry) LangChainSpecs() []llms.Tool {
	specs := make([]llms.Tool, 0, len(r.ordered))
	for _, tool := range r.ordered {
		specs = append(specs, tool.LangChainSpec())
	}

	return specs
}

// ManualDescription собирает все инструменты в человекочитаемое описание для ручного prompt.
func (r *Registry) ManualDescription() string {
	parts := make([]string, 0, len(r.ordered))
	for _, tool := range r.ordered {
		parts = append(parts, tool.PromptDescription())
	}

	return strings.Join(parts, "\n\n")
}

// Execute запускает инструмент и возвращает сырой Go-результат.
func (r *Registry) Execute(ctx context.Context, name string, arguments json.RawMessage) (any, error) {
	tool, ok := r.byName[name]
	if !ok {
		return nil, fmt.Errorf("unknown tool: %s", name)
	}

	if len(arguments) == 0 {
		arguments = json.RawMessage(`{}`)
	}

	return tool.Execute(ctx, arguments)
}

// ExecuteJSON запускает инструмент и всегда возвращает модели JSON.
func (r *Registry) ExecuteJSON(ctx context.Context, name string, arguments json.RawMessage) string {
	result, err := r.Execute(ctx, name, arguments)
	return MarshalResult(result, err)
}

// MarshalResult преобразует в JSON либо успешный результат, либо ошибку.
func MarshalResult(result any, err error) string {
	if err != nil {
		result = map[string]any{"error": err.Error()}
	}

	payload, marshalErr := json.Marshal(result)
	if marshalErr != nil {
		fallback, _ := json.Marshal(map[string]any{"error": marshalErr.Error()})
		return string(fallback)
	}

	return string(payload)
}

// NewTypedTool создаёт инструмент с типизированным декодированием входных данных.
func NewTypedTool[T any](
	name string,
	description string,
	schema map[string]any,
	handler func(ctx context.Context, input T) (any, error),
) Tool {
	return Tool{
		Name:        name,
		Description: description,
		InputSchema: schema,
		Execute: func(ctx context.Context, arguments json.RawMessage) (any, error) {
			var input T
			if len(arguments) == 0 {
				arguments = json.RawMessage(`{}`)
			}

			if err := json.Unmarshal(arguments, &input); err != nil {
				return nil, fmt.Errorf("cannot decode arguments for %s: %w", name, err)
			}

			return handler(ctx, input)
		},
	}
}

// ObjectSchema собирает небольшую JSON schema для аргументов функции.
func ObjectSchema(properties map[string]any, required ...string) map[string]any {
	schema := map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}

	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

// StringField описывает строковое поле в JSON schema.
func StringField(description string) map[string]any {
	return field("string", description)
}

// IntegerField описывает целочисленное поле в JSON schema.
func IntegerField(description string) map[string]any {
	return field("integer", description)
}

// BooleanField описывает булево поле в JSON schema.
func BooleanField(description string) map[string]any {
	return field("boolean", description)
}

func field(fieldType, description string) map[string]any {
	definition := map[string]any{
		"type": fieldType,
	}

	if description != "" {
		definition["description"] = description
	}

	return definition
}

func indent(value, prefix string) string {
	lines := strings.Split(value, "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}

	return strings.Join(lines, "\n")
}
