package google

type SearchRequest struct {
	Num   int    // Количество возвращаемых результатов поиска
	Query string // Поисковый запрос
}

type SearchResponse struct {
	Items []SearchResult `json:"items"` // Текущий набор результатов пользовательского поиска
}

type SearchResult struct {
	Title   string `json:"title"`   // Название результата поиска в виде обычного текста
	Link    string `json:"link"`    // Полный URL-адрес, на который указывает результат поиска
	Snippet string `json:"snippet"` // Фрагмент результата поиска в виде обычного текста
}
