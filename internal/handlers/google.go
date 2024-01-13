package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"bitbucket.org/fatum12/oddbot-go/internal/services/google"
	"fmt"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

type Google struct {
	client *google.Client
}

func NewGoogle(client *google.Client) *Google {
	return &Google{
		client: client,
	}
}

func (h *Google) Register(b *bot.Bot) {
	b.AddCommand(bot.Command{
		Name:        "google",
		Usage:       "[запрос]",
		Description: "Поиск в Google",
		Handler:     h.handle,
	})
}

func (h *Google) handle(b *bot.Bot, update telego.Update) (err error) {
	query := update.Message.Text
	fmt.Println("query", query)
	if query == "" {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Укажите поисковый запрос"))
		return
	}

	resp, err := h.client.Search(update.Context(), google.SearchRequest{
		Query: query,
	})
	if err != nil {
		return
	}
	if len(resp.Items) == 0 {
		_, err = b.SendMessage(tu.Message(update.Message.Chat.ChatID(), "Ничего не найдено"))
		return
	}

	result := resp.Items[0]
	_, err = b.SendMessage(tu.MessageWithEntities(update.Message.Chat.ChatID(),
		tu.Entity(result.Title).Bold().TextLink(result.Link),
		tu.Entity("\n"+result.Snippet),
	))
	return
}
