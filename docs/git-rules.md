# Git Naming and Commit Message Rules

## Branch Names

Format:

```text
<type>/<short-name>
```

Branch types:

- `feat` — new functionality
- `fix` — bug fixes
- `refactor` — refactoring
- `chore` — routine tasks, configuration and documentation
- `ci` — CI/CD changes
- `test` — tests

The short name must be concise, use lowercase Latin letters and separate words with hyphens. Do not use spaces or special characters other than hyphens.

Examples:

```text
feat/add-hike-reminders
fix/prevent-duplicate-bookings
refactor/simplify-hike-creation
chore/document-bot-configuration
ci/run-bot-tests
test/booking-status-transitions
```

## Commit Messages

Format:

```text
type(scope): short imperative action
```

Commit types:

- `feat` — new functionality
- `fix` — bug fixes
- `refactor` — refactoring
- `chore` — routine tasks, configuration and documentation
- `ci` — CI/CD changes
- `test` — tests
- `perf` — performance optimization

Scope:

- Identify a specific module or directory.
- Use Latin characters.
- Separate project path segments with slashes.

Example scopes:

```text
internal/clientbot/notification
internal/clientbot/booking
internal/adminbot/hike
docs
internal/clientbot
internal/db/queries/client
internal/adminbot/booking
```

Subject:

- Write in English.
- Use the imperative mood: `add`, `fix`, `update`, `refactor`, `improve`, `remove`.
- Keep it concise and specific.
- Limit the full subject line to 72 characters.

Structure:

```text
type(scope): imperative message

- optional change details
- concise bullet points
```

Commit examples:

```text
feat(internal/clientbot/notification): add hike reminders
```

```text
fix(internal/clientbot/booking): prevent duplicate bookings
```

```text
refactor(internal/adminbot/hike): simplify hike creation
```

```text
chore(docs): document bot configuration
```

```text
ci(internal/clientbot): run client bot tests on pull requests
```

```text
perf(internal/db/queries/client): speed up the upcoming hikes query
```

```text
test(internal/adminbot/booking): cover booking status transitions
```

## Large Commits

Use a short imperative subject followed by a bulleted list of changes.

Use this structure for:

- Changes across many locations
- A large feature
- A major refactor
- Multiple logical changes within a single context

Requirements:

- Keep the subject short.
- Include only facts in the list; avoid filler.
- Start each bullet with a verb, such as `add`, `update`, `refactor`, `remove`, `fix` or `improve`.

Structure:

```text
type(scope): imperative message

- change 1
- change 2
- change 3
- change 4
```

Examples of large commits:

```text
refactor(internal/adminbot/hike): simplify hike creation

- split message handling by conversation step
- move date validation into the hike parser
- reuse keyboards for date selection
- add tests for invalid dates and canceled drafts
```

```text
feat(internal/clientbot/notification): add hike reminders

- select confirmed bookings for upcoming hikes
- schedule reminders one day before departure
- include the meeting point in each Telegram message
- skip canceled bookings before delivery
```

```text
chore(docs): document bot configuration

- list the Telegram token variables for both bots
- explain how to configure the admin chat
- describe how to start both bots with Docker Compose
```
