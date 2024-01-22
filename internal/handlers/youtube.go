package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/services/youtube"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

type YouTube struct {
	client *youtube.Client
}

func NewYouTube(client *youtube.Client) *YouTube {
	return &YouTube{
		client: client,
	}
}

func (h *YouTube) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "youtube",
		Aliases:     []string{"yt"},
		Usage:       "[запрос]",
		Description: "Поиск видео в YouTube",
		Handler:     h.handle,
	})
}

func (h *YouTube) handle(b *bot.Bot, update telego.Update) (err error) {
	query := update.Message.Text
	if query == "" {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Укажите поисковый запрос"))
		return
	}

	resp, err := h.client.Search(update.Context(), &youtube.SearchRequest{
		Parts:          []string{"id", "snippet"},
		MaxResults:     1,
		Query:          query,
		RegionCode:     "RU",
		Types:          []youtube.ResourceType{youtube.ResourceTypeVideo},
		VideoDimension: youtube.VideoDimension2D,
	})
	if err != nil {
		return
	}
	if len(resp.Items) == 0 {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Ничего не найдено"))
		return
	}

	result := resp.Items[0]
	_, err = b.SendMessage(tu.MessageWithEntities(
		update.Message.Chat.ChatID(),
		tu.Entity(result.Snippet.Title+"\n").Bold(),
		tu.Entity(result.Snippet.ChannelTitle).Italic(),
		tu.Entity("\nhttps://www.youtube.com/watch?v="+result.ID.VideoID),
	))
	return
}
