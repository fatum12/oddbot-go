package gigachat

type Model string

const (
	ModelGigaChatLatest Model = "GigaChat:latest"
)

type Role string

const (
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
)

type FunctionCall string

const (
	// FunctionCallAuto в зависимости от содержимого запроса, модель решает что нужно сделать:
	// вызывать встроенные функции, сгенерировать аргументы для исполнения пользовательской функции или просто сгенерировать сообщение
	FunctionCallAuto FunctionCall = "auto"
	// FunctionCallNone модель не будет вызывать функции (в том числе встроенные) (режим работы по умолчанию)
	FunctionCallNone FunctionCall = "none"
)

type ChatMessage struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

type Choice struct {
	Message ChatMessage `json:"message"`
}
