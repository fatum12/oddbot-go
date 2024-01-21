package handlers

import (
	"bitbucket.org/fatum12/oddbot-go/internal/bot"
	"encoding/json"
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
)

type UserInfo struct{}

func NewUserInfo() *UserInfo {
	return &UserInfo{}
}

func (h *UserInfo) Register(b *bot.Bot) {
	b.HandleCommand(bot.Command{
		Name:        "userinfo",
		Description: "Возвращает информацию об отправителе сообщения",
		Hidden:      true,
		Handler:     h.handle,
	})
}

func (h *UserInfo) handle(b *bot.Bot, update telego.Update) (err error) {
	msg := update.Message
	var entities []tu.MessageEntityCollection
	if msg.From != nil {
		var from tu.MessageEntityCollection
		from, err = h.serialize(msg.From)
		if err != nil {
			return
		}
		entities = append(entities, tu.Entity("User:\n"), from)
	}
	chat, err := h.serialize(msg.Chat)
	if err != nil {
		return
	}
	entities = append(entities, tu.Entity("Chat:\n"), chat)

	_, err = b.SendMessage(tu.MessageWithEntities(msg.Chat.ChatID(), entities...))
	return
}

func (*UserInfo) serialize(val any) (tu.MessageEntityCollection, error) {
	data, err := json.MarshalIndent(val, "", "  ")
	if err != nil {
		return tu.MessageEntityCollection{}, errors.WithStack(err)
	}
	return tu.Entity(string(data)).Pre("json"), nil
}
