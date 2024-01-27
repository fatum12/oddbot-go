package bot

import (
	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
	"github.com/pkg/errors"
	"strconv"
	"strings"
)

const callbackDataDelimiter = ":"

// Slider создает inline кнопки вида "<предыдущая страница> <количество страниц> <следующая страница>"
type Slider struct {
	prefix string
}

func NewSlider(callbackDataPrefix string) *Slider {
	return &Slider{
		prefix: callbackDataPrefix + callbackDataDelimiter,
	}
}

func (s *Slider) Prefix() string {
	return s.prefix
}

func (s *Slider) BuildButtons(currentPage, totalPages int, additionalData string) []telego.InlineKeyboardButton {
	if additionalData != "" {
		additionalData += callbackDataDelimiter
	}
	prevPage := currentPage - 1
	if prevPage < 1 {
		prevPage = totalPages
	}
	nextPage := currentPage + 1
	if nextPage > totalPages {
		nextPage = 1
	}
	return []telego.InlineKeyboardButton{
		tu.InlineKeyboardButton("\u00AB").WithCallbackData(s.prefix + additionalData + strconv.Itoa(prevPage)),
		tu.InlineKeyboardButton(strconv.Itoa(currentPage) + "/" + strconv.Itoa(totalPages)).
			WithCallbackData(s.prefix + additionalData + "1"),
		tu.InlineKeyboardButton("\u00BB").WithCallbackData(s.prefix + additionalData + strconv.Itoa(nextPage)),
	}
}

func (s *Slider) ParseCallbackData(callbackData string) (page int, additionalData string, err error) {
	if !strings.HasPrefix(callbackData, s.prefix) {
		err = errors.Errorf("slider: prefix '%s' not found", s.prefix)
		return
	}
	callbackData = strings.TrimPrefix(callbackData, s.prefix)
	pos := strings.LastIndex(callbackData, callbackDataDelimiter)
	if pos >= 0 {
		additionalData = callbackData[:pos]
		page, err = strconv.Atoi(callbackData[pos+len(callbackDataDelimiter):])
	} else {
		page, err = strconv.Atoi(callbackData)
	}
	return
}
