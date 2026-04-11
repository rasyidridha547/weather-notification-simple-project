# Weather Discord Bot & API

A simple Go application that sends weather updates to a Discord channel. This app is designed to be run as a cron job, but it also exposes an HTTP API for triggering updates.

## Running Locally

To run the application locally, make sure you have Go installed, then execute:

```bash
go run cmd/main.go
```

## Environment Variables

The application is configured using environment variables. You can provide these by creating a `.env` file in the root directory (you can use `.env.example` as a template).

| Variable | Required | Description |
| :--- | :---: | :--- |
| `DISCORD_TOKEN` | Yes | Your Discord Bot Token used to authenticate the bot. |
| `LOCATION` | Yes | The location code for administration level IV used to fetch weather data. |
| `CHANNEL_ID` | Yes | The ID of the Discord channel where the weather messages will be sent. |
| `TARGET_USER_ID` | Yes | The Discord account ID of the person to mention in the messages. |
| `PORT` | No | The port the HTTP server will listen on. Defaults to `8080`. |
