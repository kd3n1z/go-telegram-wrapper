package telegram

import (
	"fmt"
	"net/http"
	"strings"
)

type Bot struct {
	httpClient *http.Client
	apiBaseUrl string

	offset int64
}

const DefaultApiBaseUrl = "https://api.telegram.org"

func NewBot(token string, apiBaseUrl string, httpClient *http.Client) *Bot {
	if strings.HasSuffix(apiBaseUrl, "/") {
		apiBaseUrl = apiBaseUrl[:len(apiBaseUrl)-1]
	}

	return &Bot{
		httpClient: httpClient,
		apiBaseUrl: apiBaseUrl + "/bot" + token,
	}
}

func (b *Bot) GetUpdates(timeout uint) ([]Update, error) {
	updates, err := getAndDecode[[]Update](b.httpClient, fmt.Sprintf("%s/getUpdates?timeout=%d&offset=%d", b.apiBaseUrl, timeout, b.offset))
	if err != nil {
		return nil, err
	}

	for _, update := range updates {
		if update.UpdateId >= b.offset {
			b.offset = update.UpdateId + 1
		}
	}

	return updates, nil
}

func (b *Bot) SendMessage(params SendMessageParams) (Message, error) {
	return postAndDecode[Message](b.httpClient, b.apiBaseUrl + "/sendMessage", params)
}
