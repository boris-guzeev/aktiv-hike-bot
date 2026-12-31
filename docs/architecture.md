# Architecture

AktivHike runs two independent Go programs against one PostgreSQL database. Each entry point wires its own Telegram client, repositories, services, handlers, and router.

| Program | Entry point | Update routing |
| --- | --- | --- |
| [Client bot](client-bot.md) | [main.go](../cmd/client-bot/main.go) | [Client router](../internal/clientbot/router.go) |
| [Admin bot](admin-bot.md) | [main.go](../cmd/admin-bot/main.go) | [Admin router](../internal/adminbot/router.go) |

## Following an update

The router dispatches Telegram messages and callbacks. A domain handler interprets the input and calls a service for business rules. The repository translates between domain values and database queries. Each bot keeps its message builders and keyboards under `ui/`. Domains used only by other services or handlers may omit a handler of their own.

For example, a booking starts in the client bot. An admin claims it through a button sent by that same bot. The admin bot reads the assigned booking from PostgreSQL and manages subsequent status changes. The client bot's notification worker delivers status updates.

## Shared code and data

- [Configuration](../internal/config/config.go) reads application settings. See [.env.example](../.env.example) for environment variables.
- [Logger](../internal/logger/) provides structured logging.
- [Database](../internal/db/) contains shared migrations and separate query packages for each bot.

For schema changes, add a migration under [migrations](../internal/db/migrations/) and check both sets of [queries](../internal/db/queries/). Edit SQL in `queries/admin/` or `queries/client/`, then run `sqlc generate` from the project root. [sqlc.yaml](../sqlc.yaml) maps these inputs to generated Go packages under `internal/db/sqlc/`. Update affected repositories and test both consumers.

See the [README](../README.md#database-backup-and-restore) before restoring data. A restore replaces the database. Database dumps exclude the separate `hike_storage` volume.
