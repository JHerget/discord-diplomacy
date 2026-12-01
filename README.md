# Discord Diplomacy Bot

Play Diplomacy in Discord with slash commands. The bot posts turn results and a board image to the game's updates channel.

## Prerequisites

- Go 1.26 or newer and Make
- The Diplomacy API running at `http://localhost:8080`
- An SQS queue for turn notifications and AWS credentials with `sqs:ReceiveMessage` and `sqs:DeleteMessage` access to it

## Discord setup

1. Create an application and copy its token from the **Bot** page in the [Discord Developer Portal](https://discord.com/developers/applications).
2. Install it on your server with the `bot` and `applications.commands` scopes. Give the bot **View Channel**, **Send Messages**, and **Attach Files** in the updates channel.
3. In Discord, enable **User Settings > Advanced > Developer Mode**, then right-click the server and copy its ID.

## Run locally

Copy `.env.example` to `.env.local` and fill in the Discord and AWS settings. Use the same queue as the Diplomacy API. For local runs, export the settings and create `~/.diplomacy` for saved game state.

```sh
make run
```

On startup the bot registers its slash commands in the configured server. On graceful shutdown it saves the active game ID in `~/.diplomacy/discord-diplomacy.json`.

## Discord commands

| Command | What it does |
| --- | --- |
| `/game create` | Set the start time, turn length, and updates channel. |
| `/game join` · `/game leave` | Join or leave the active game. |
| `/game status` | View the current turn and board. |
| `/orders submit` | Select a Great Power and enter one order per line. |
| `/orders view` | Privately review your orders for the current turn. |

## SQS turn notifications

Each SQS message body is a JSON object. The bot uses `gameId` and `turnID` to look up the turn and posts its summary to the Discord channel identified by `channelId`. All three IDs are required, nonblank strings.

```json
{
    "channelId": "123456789012345678",
    "gameId": "example-game-id",
    "turnID": "example-turn-id",
    "previousTurnOrders": [
        {
            "playerName": "France",
            "value": "A par - bur",
            "valid": true,
            "error": ""
        }
    ]
}
```

`previousTurnOrders` contains one validation result per order from the previous turn. When there are no order results, the consumer accepts an empty array, `null`, or an omitted field.

## Run as a systemd service

The service runs as `jherget` from `/home/jherget/code/discord-diplomacy` and reads `.env.local` there. Run setup from that checkout with permission to install and manage system units.

```sh
make setup
```

Check status with `systemctl status discord-diplomacy` and follow logs with `sudo journalctl -u discord-diplomacy -f`.

## Add a command

Follow the [orders module](internal/commands/orders/orders.go) under `internal/commands`. Implement `Register` and `Handle`, use `AddCommand` and `AddModal` as needed, and pass the module to `bot.New` in [main.go](cmd/bot/main.go).
