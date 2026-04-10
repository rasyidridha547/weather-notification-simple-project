package config

import "os"

type DiscordConfig struct {
	DiscordToken string
	ChannelID    string
	TargetUserID string
}

func LoadDiscordConfig() (*DiscordConfig, error) {
	return &DiscordConfig{
		DiscordToken: os.Getenv("DISCORD_TOKEN"),
		ChannelID:    os.Getenv("CHANNEL_ID"),
		TargetUserID: os.Getenv("TARGET_USER_ID"),
	}, nil
}
