package tools

import "context"

type multiplyInput struct {
	A int `json:"a"`
	B int `json:"b"`
}

// NewMultiplyTool возвращает небольшой арифметический инструмент для ручного примера.
func NewMultiplyTool() Tool {
	return NewTypedTool(
		"multiply",
		"Умножает два целых числа.",
		ObjectSchema(
			map[string]any{
				"a": IntegerField("Первое целое число."),
				"b": IntegerField("Второе целое число."),
			},
			"a",
			"b",
		),
		func(_ context.Context, input multiplyInput) (any, error) {
			return map[string]int{"result": input.A * input.B}, nil
		},
	)
}
