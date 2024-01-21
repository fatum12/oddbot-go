package google

type SearchType string

const (
	SearchTypeImage SearchType = "image" // пользовательский поиск изображений
)

type SearchRequest struct {
	Num        int        `url:"num,omitempty"`        // Количество возвращаемых результатов поиска
	Query      string     `url:"q,omitempty"`          // Поисковый запрос
	SearchType SearchType `url:"searchType,omitempty"` // Указывает тип поиска. Если не указано, результаты ограничиваются веб-страницами.
}

type SearchResponse struct {
	Items []SearchResult `json:"items"` // Текущий набор результатов пользовательского поиска
}

type SearchResult struct {
	Title       string `json:"title"` // Название результата поиска в виде обычного текста
	Link        string `json:"link"`  // Полный URL-адрес, на который указывает результат поиска
	DisplayLink string `json:"displayLink"`
	Snippet     string `json:"snippet,omitempty"` // Фрагмент результата поиска в виде обычного текста
	Image       *Image `json:"image,omitempty"`   // Инкапсулирует всю информацию об изображении, возвращаемую в результатах поиска
}

type Image struct {
	ContextLink string `json:"contextLink"` // URL-адрес, указывающий на веб-страницу, на которой размещено изображение
}
