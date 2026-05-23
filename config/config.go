package config

import "os"

type DiscordConfig struct {
	DiscordToken string
	ChannelID    string
	TargetUserID string
}

type TelegramConfig struct {
	TelegramToken  string
	TelegramChatID string
}

func LoadDiscordConfig() (*DiscordConfig, error) {
	return &DiscordConfig{
		DiscordToken: os.Getenv("DISCORD_TOKEN"),
		ChannelID:    os.Getenv("CHANNEL_ID"),
		TargetUserID: os.Getenv("TARGET_USER_ID"),
	}, nil
}

func LoadTelegramConfig() (*TelegramConfig, error) {
	return &TelegramConfig{
		TelegramToken:  os.Getenv("TELEGRAM_TOKEN"),
		TelegramChatID: os.Getenv("TELEGRAM_CHAT_ID"),
	}, nil
}
