package telegram

import (
	"context"

	"github.com/go-telegram/bot"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/logger"
)

type Client struct {
	bot *bot.Bot
}

func NewClient(telegramToken string) (*Client, error) {
	if telegramToken == "" {
		return nil, logger.Error("Telegram token is required")
	}

	b, err := bot.New(telegramToken)
	if err != nil {
		return nil, logger.Error("Telegram token is required")
	}

	return &Client{
		bot: b,
	}, nil
}

func (c *Client) SendToTelegramBot(channelID, message string) error {
	_, err := c.bot.SendMessage(context.Background(), &bot.SendMessageParams{
		ChatID: channelID,
		Text:   message,
	})
	if err != nil {
		return logger.Error("Telegram send message error: " + err.Error())
	}

	return nil
}

func (c *Client) Close() error {
	if c.bot != nil {
		c.bot.Close(context.Background())
	}
	return nil
}
