# Weather Notification Bot & API

A simple Go application that sends weather updates. Originally designed to send weather reports to a Discord channel, the application is currently being expanded to support Telegram as well.

This app is designed to be run as a cron job, but it also exposes an HTTP API for triggering updates.

## Features

- **Discord Integration**: Sends weather reports and mentions target users in a Discord channel.
- **Telegram Integration** (In Development 🚧): Currently being developed to support sending weather updates directly to Telegram.
- **HTTP API**: Trigger updates on-demand.

## Running Locally

To run the application locally, make sure you have Go installed, then execute:

```bash
go run cmd/main.go
```

## Environment Variables

The application is configured using environment variables. You can provide these by creating a `.env` file in the root directory (you can use `.env.example` as a template).

| Variable | Required | Description |
| :--- | :---: | :--- |
| `DISCORD_ENABLED` | No | Set to `true` to enable Discord notification integration. |
| `DISCORD_TOKEN` | Yes (for Discord) | Your Discord Bot Token used to authenticate the bot. |
| `LOCATION` | Yes | The location code for administration level IV used to fetch weather data. |
| `CHANNEL_ID` | Yes (for Discord) | The ID of the Discord channel where the weather messages will be sent. |
| `TARGET_USER_ID` | Yes (for Discord) | The Discord account ID of the person to mention in the messages. |
| `PORT` | No | The port the HTTP server will listen on. Defaults to `8080`. |
