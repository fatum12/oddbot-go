package google

type SearchType string

const (
	SearchTypeImage SearchType = "image" // Пользовательский поиск изображений
)

type SearchRequest struct {
	// Количество возвращаемых результатов поиска
	Num int `url:"num,omitempty"`
	// Поисковый запрос
	Query string `url:"q,omitempty"`
	// Указывает тип поиска. Если не указано, результаты ограничиваются веб-страницами.
	SearchType SearchType `url:"searchType,omitempty"`
	// Ограничивает результаты файлами указанного расширения
	// https://developers.google.com/search/docs/crawling-indexing/indexable-file-types?hl=ru&visit_id=638426361272270131-3265555804&rd=1
	FileType string `url:"fileType,omitempty"`
}

type SearchResponse struct {
	// Текущий набор результатов пользовательского поиска
	Items []SearchResult `json:"items"`
}

type SearchResult struct {
	Title       string `json:"title"` // Название результата поиска в виде обычного текста
	Link        string `json:"link"`  // Полный URL-адрес, на который указывает результат поиска
	DisplayLink string `json:"displayLink"`
	Snippet     string `json:"snippet,omitempty"` // Фрагмент результата поиска в виде обычного текста
	Image       *Image `json:"image,omitempty"`   // Инкапсулирует всю информацию об изображении, возвращаемую в результатах поиска
}

type Image struct {
	ContextLink   string `json:"contextLink"` // URL-адрес, указывающий на веб-страницу, на которой размещено изображение
	Height        int    `json:"height"`
	Width         int    `json:"width"`
	ThumbnailLink string `json:"thumbnailLink"`
}
