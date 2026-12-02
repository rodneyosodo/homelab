# Telegram Notifications

Telegram is used for Grafana alerts and homelab restore-drill notifications.

## 1. Create a bot and get credentials

1. In Telegram, open [@BotFather](https://t.me/BotFather) and create a bot with `/newbot`.
2. Copy the bot token BotFather returns.
3. Start a chat with your bot (or add it to a group/channel where you want alerts).
4. Get the chat ID:
   - For a direct chat/group, send a message then open `https://api.telegram.org/bot<YOUR_BOT_TOKEN>/getUpdates` and read `chat.id`.
   - For groups/supergroups, make sure the bot can receive messages.

Keep the bot token private; treat it like a password.

## 2. Configure homelab env vars

Add these to `docker-compose/.env` on the Docker host (do not commit real values):

```env
TELEGRAM_BOT_TOKEN=<your-bot-token>
TELEGRAM_CHAT_ID=<your-chat-id>
```

`docker-compose/default.env` contains empty placeholders only.

## 3. Grafana alerts

Grafana provisioning loads Telegram config from:

- `docker-compose/grafana/provisioning/alerting/contact-points.yaml`
- `docker-compose/grafana/provisioning/alerting/policies.yaml`
- `docker-compose/grafana/provisioning/alerting/rules.yaml`

The Grafana container receives `TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` via `docker-compose/grafana/docker-compose.yaml`.

After updating env vars, recreate Grafana:

```bash
cd ~/homelab/docker-compose
docker compose up -d grafana
```

To test, use Grafana: **Alerting -> Contact points -> telegram -> Test**.
