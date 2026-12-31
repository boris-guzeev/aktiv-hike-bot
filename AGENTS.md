# Working on AktivHike

Start with [README.md](README.md) for the project overview and instructions for database backups, restores, and statistics imports. Use the guides in [docs/](docs/) for implementation details.

- [Architecture](docs/architecture.md) covers shared infrastructure, domain boundaries, and SQL generation.
- [Client bot](docs/client-bot.md) covers hike selection, booking requests, admin claims, replies, and notifications.
- [Admin bot](docs/admin-bot.md) covers access checks, hike management, and booking transitions.
- [Git rules](docs/git-rules.md) defines branch names and commit messages.

## Making changes

- Trace the update from the relevant router to the domain handler, service, and repository. Keep message formatting and keyboards in the bot's UI packages.
- When changing a button or callback, check both its builder and its handler. For booking changes, review both bots and the shared database.
- Format changed Go files with `gofmt` and run `go test ./...` from the repository root. Add regression tests near the affected code.
- Keep the relevant guide current when changing a workflow. Check relative links after documentation edits.
