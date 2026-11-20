# WebSocket Package

Real-time event broadcasting via WebSocket.

## Protocol

### Event Envelope
Every WS event is a plain JSON envelope: `type`, `project_id`, `ticket_id`, `workflow`, `timestamp` (RFC3339 UTC, stamped at broadcast), `data`, and `session_id` (session-channel events only).

### Subscribe
`{ action: "subscribe", project_id: "...", ticket_id: "..." }` — no cursor; the server replies with an ack only. Events are not persisted or replayed: after a reconnect the client invalidates its active queries and refetches over REST.

## Files

| File | Purpose |
|------|---------|
| `hub.go` | Client management, in-memory broadcasting |
| `client.go` | WebSocket connection, read/write pumps, subscribe handling |
| `handler.go` | HTTP upgrade handler |
| `protocol.go` | Global and spec-import event constants |
| `backpressure.go` | Client queue depth monitoring |
| `testing.go` | Test helpers (NewTestClient) |

## Global Broadcast

`BroadcastGlobal(event)` sends an event to ALL connected clients regardless of subscription scope. Used for cross-project signal events like `global.running_agents`. These events are ephemeral.

`global.notifications` is an ephemeral inbox signal; payload and refetch semantics are owned by [service/REFERENCE.md](../service/REFERENCE.md#notification-inbox).

The spawner emits `global.running_agents` whenever an agent starts or completes. The frontend refetches running agents via `GET /api/v1/agents/running` on receipt.

## Architecture

Events flow: Producer → Hub.Broadcast → broadcastEvent → subscribed clients. Hub.Run does no I/O.
Global events flow: Producer → Hub.BroadcastGlobal → broadcastGlobalEvent → ALL clients.
A client whose send buffer is full is closed (its reconnect triggers the FE's full invalidation); a broadcast dropped because the hub channel is full is logged as a warning on the producer side.
Listener fan-out: broadcastEvent hands the event to a single goroutine that iterates all registered Listeners and calls OnEvent — never on the broadcast loop, so a slow listener cannot stall the WS pipeline.

## Listener Extension Point

`Hub.RegisterListener(l Listener)` registers an out-of-band receiver for every broadcast event. Must be called before `Hub.Run()`. Registered here: the `internal/notify` Dispatcher and the `internal/console` WaitBroker (`workflow_wait` long-poll wakes).

Fan-out is non-blocking: a goroutine is spawned per broadcast, iterating all listeners sequentially. Slow or blocking OnEvent implementations affect only each other, never the WS broadcast pipeline.

## Notification Event Constants

| Constant | Value | Description |
|----------|-------|-------------|
| `EventNotificationChannelCreated` | `notification_channel.created` | Channel created |
| `EventNotificationChannelUpdated` | `notification_channel.updated` | Channel updated |
| `EventNotificationChannelDeleted` | `notification_channel.deleted` | Channel deleted |
| `EventNotificationDelivered` | `notification.delivered` | Delivery sent successfully |
| `EventNotificationFailed` | `notification.failed` | Delivery giving up (3 attempts exhausted) |

## Tool Dispatch Event Constants

| Constant | Value | Data fields | Description |
|----------|-------|-------------|-------------|
| `EventToolDispatched` | `tool.dispatched` | `tool_name`, `status` (success\|error), `duration_ms`, `dispatch_id` | Emitted after every tool invocation (success or error) |
| `EventStepAdvanced` | `step.advanced` | `workflow_instance_id`, `node_id`, `step_id`, `step_index`, `total`, `rejected_count`, `rotated` | Emitted from `complete_step`'s advance/done/rotate/counting-rejection legs; `step_index` is the cursor's 0-based `current_index`, so done is `step_index==total` with `step_id=""` |

## Session Subscription Channel

`{action: "subscribe_session", session_id: "..."}` / `"unsubscribe_session"` join/leave a session-keyed channel, tracked separately from the project:ticket `subscriptions` map (`Client.sessionSubs`) so a session id is never parsed as one. Unlike project subscriptions, `subscribe_session` is **authorized**: `Handler.SetSessionAuthorizer` installs a per-connection `SessionAuthorizer` built from the authenticated upgrade request (the API wires it to the same admin/service-principal/own-bearer predicate the chat REST routes use), and a client that names a session it may not read — or any session at all when no authorizer is configured — gets a `session_subscription_denied` ack and joins nothing. `Hub.BroadcastSession(event)` (event.SessionID set) delivers only to that session's subscribers — ephemeral, like `BroadcastGlobal`: no listener fan-out. Used by console-chat sessions (`internal/console.ChatService`) for `console_chat.delta/turn/approval_request/approval_resolved/error/thinking/tool_started/tool_finished/sibling_opened/queued/git` and `messages.updated`.
