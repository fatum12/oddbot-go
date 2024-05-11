package youtube

type ResourceType string

const (
	ResourceTypeVideo ResourceType = "video"
)

type VideoDimension string

const (
	VideoDimension2D VideoDimension = "2d"
)

type SearchRequest struct {
	Parts          []string       `url:"part,comma"`           // Список одного или нескольких свойств search ресурса, которые будут включены в ответ API
	MaxResults     int            `url:"maxResults,omitempty"` // Максимальное количество элементов, которые должны быть возвращены в наборе результатов
	Query          string         `url:"q,omitempty"`          // Запрос для поиска
	RegionCode     string         `url:"regionCode,omitempty"` // Возвращать результаты поиска видео, которые можно просмотреть в указанной стране (код страны iso 3166-1 alpha-2)
	Types          []ResourceType `url:"type,comma,omitempty"`
	VideoDimension VideoDimension `url:"videoDimension,omitempty"`
}

type SearchResponse struct {
	Items []SearchResult `json:"items"`
}

type SearchResult struct {
	ID struct {
		VideoID string `json:"videoId"`
	}
	Snippet Snippet `json:"snippet"`
}

type Snippet struct {
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	Thumbnails   Thumbnails `json:"thumbnails"`
	ChannelTitle string     `json:"channelTitle"`
}

type Thumbnails struct {
	Default Thumbnail `json:"default"`
	Medium  Thumbnail `json:"medium"`
	High    Thumbnail `json:"high"`
}

type Thumbnail struct {
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}
