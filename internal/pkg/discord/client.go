package discord

import (
	"github.com/bwmarrin/discordgo"
	"github.com/rasyidridha547/weather-notification-simple-project/internal/pkg/logger"
)

type Client struct {
	session *discordgo.Session
}

func NewClient(token string) (*Client, error) {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	return &Client{session: session}, nil
}

func (c *Client) SendToDiscordBot(channelID, msg string) error {
	_, err := c.session.ChannelMessageSend(channelID, msg)
	if err != nil {
		return err
	}
	logger.Info("Message has been sent!")

	return nil
}

func (c *Client) Close() error {
	return c.session.Close()
}
