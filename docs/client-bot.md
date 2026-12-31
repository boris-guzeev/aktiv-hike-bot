# Client bot

[Startup](../cmd/client-bot/main.go) wires the components under [internal/clientbot](../internal/clientbot/). Start with the [router](../internal/clientbot/router.go) to see which messages and callbacks reach each handler.

## Browsing and messaging

- The current hikes menu opens the hike list. The [hike handler](../internal/clientbot/hike/handler/) uses [conversation state](../internal/clientbot/hike/fsm/) to interpret numbered selections. The router also checks remembered hike numbers before forwarding free text.
- The profile menu loads user data and renders it through [ui/profile](../internal/clientbot/ui/profile/).
- The [relay](../internal/clientbot/relay/) forwards client messages and handles admin replies. When adding a menu action, check that the router consumes its input before it reaches the relay.

## Booking a hike

1. [Hike buttons](../internal/clientbot/ui/hike/) use `details_hike:` for details and `book_hike:` for booking.
2. The [booking handler](../internal/clientbot/booking/handler/) creates a `new` booking through the service and notifies the admin chat.
3. The client bot routes the admin's `booking_take:` callback. The [admin service](../internal/clientbot/admin/service/) resolves the admin record and the [booking service](../internal/clientbot/booking/service/) assigns the booking and moves it to `in_progress`.
4. The [admin bot](admin-bot.md#booking-statuses) handles later transitions. The [notification worker](../internal/clientbot/notification/worker/) polls for pending notifications, formats `booking_status_changed` events, and records delivery, retry, or failure.

Run `go test ./internal/clientbot/...` for the client suite. For routing changes, check both menu selections and ordinary messages intended for the relay.
