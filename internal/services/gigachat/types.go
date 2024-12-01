package gigachat

// MaxPhotoSize максимальный размер одного изображения в запросе.
const MaxPhotoSize = 15 * 1024 * 1024

// MaxDocumentSize максимальный размер одного текстового файла в запросе.
const MaxDocumentSize = 30 * 1024 * 1024

type Model string

const (
	ModelGigaChat    Model = "GigaChat"
	ModelGigaChatPro Model = "GigaChat-Pro"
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
	Role        Role     `json:"role"`
	Content     string   `json:"content"`
	Attachments []string `json:"attachments,omitempty"`
}

type Choice struct {
	Message ChatMessage `json:"message"`
}

// FilePurpose назначение загружаемого файла.
type FilePurpose string

const (
	// FilePurposeGeneral файл для генерации ответа модели.
	FilePurposeGeneral FilePurpose = "general"
)
