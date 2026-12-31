# Admin bot

[Startup](../cmd/admin-bot/main.go) wires the components under [internal/adminbot](../internal/adminbot/). The [router](../internal/adminbot/router.go) checks membership in the configured admin chat for both messages and callbacks. It rejects failed lookups and the Telegram statuses `left` and `kicked`. Keep new routes behind this check.

## Hikes and users

- Follow hike creation and editing through the [message and callback handlers](../internal/adminbot/hike/handler/). The [finite-state machine](../internal/adminbot/hike/fsm/) tracks the conversation step. The [date parser](../internal/adminbot/hike/parser/) interprets date input.
- When changing hike actions, check the [keyboards and messages](../internal/adminbot/ui/hike/) alongside the `hike:` callback handler. For publishing changes, also check which hikes the client bot lists.
- The [user handler](../internal/adminbot/user/handler/) handles user management, including achievements. Check the client profile when changing how achievements are stored or displayed.

## Booking statuses

The [client bot](client-bot.md#booking-a-hike) handles the initial claim from `new` to `in_progress`. The admin bot routes `booking:` callbacks to the [booking handler](../internal/adminbot/booking/handler/). The [booking service](../internal/adminbot/booking/service/service.go) checks assignment and validates transitions before saving.

| Current status | Allowed next statuses |
| --- | --- |
| `in_progress` | `confirmed`, `canceled` |
| `confirmed` | `completed`, `canceled` |
| `completed`, `canceled` | None |

When changing transitions, review `canTransition`, the [booking buttons](../internal/adminbot/ui/booking/), and client notifications together. Test an unassigned admin's attempt as well as valid and invalid transitions.

Run `go test ./internal/adminbot/...` for the admin suite.
