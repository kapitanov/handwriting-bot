# Handwriting Bot

This repository contains a Handwriting Telegram Bot that converts typed text into handwritten notes.
Just send your text to the bot, and it will reply with an image of the text written in a handwritten style.

This bot is non-public, so you'll need to set up your own instance of this bot to use it.

## How to build and run

1. Clone git repository to any appropriate directory:

   ```shell
   cd /opt
   git clone https://github.com/kapitanov/handwriting-bot.git
   cd handwriting-bot
   ```

2. Create a `.env` file (see [configuration](#configuration) section below):

   ```env
   TELEGRAM_BOT_TOKEN=<telegram access token>
   TELEGRAM_BOT_ACCESS=<list of comma-separated telegram user ids and names>
   ```

   You'll need to get a bot api token for Telegram [here](http://t.me/BotFather)

1. Build and run docker container:

   ```shell
   docker compose up -d --build
   ```

## Configuration

This bot is configured via env variables:

| Variable              | Default  | Description                                                      |
| --------------------- | -------- | ---------------------------------------------------------------- |
| `TELEGRAM_BOT_TOKEN`  | Required | Telegram bot API access token                                    |
| `TELEGRAM_BOT_ACCESS` | Optional | List of allowed Telegram usernames (or userIDs), comma separated |

## License

[MIT](LICENSE)
