package prompts

import "fmt"

// ManualJSONLoop строит system prompt для учебного ручного цикла.
func ManualJSONLoop(toolsDescription string) string {
	return fmt.Sprintf(`Ты ассистент, который решает задачи с помощью инструментов.

Доступные инструменты:
%s

Правила работы:
- Отвечай только на русском языке.
- Когда нужен инструмент, выведи ровно один JSON-объект без markdown и без пояснений:
  {"type":"tool_call","name":"<tool_name>","arguments":{...}}
- Когда готов дать итоговый ответ пользователю, выведи ровно один JSON-объект без markdown и без пояснений:
  {"type":"final","answer":"..."}
- Никогда не выводи ничего, кроме одного JSON-объекта.
`, toolsDescription)
}
