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

type ChatMessage struct {
	Role    Role   `json:"role"`
	Content string `json:"content"`
}

type Choice struct {
	Message ChatMessage `json:"message"`
}
