# Hooks

Custom React hooks for data fetching, WebSocket communication, and shared UI logic.

## State Management

- **Server state**: TanStack Query (`useQuery`, `useMutation`) for all API data.
- **Client state**: Zustand (`src/stores/projectStore.ts`) for project selection only.
- Query keys are defined in `src/hooks/useTickets.ts` — invalidate appropriately on mutations.
- Projects are loaded from API on startup (see `projectStore.ts`).

TanStack Query hooks export a `*Keys` factory + one hook per query/mutation. WS-driven invalidations live in `useWSReducer.ts` (definition/registry events split into `useWSReducerDefs.ts`).

Telemetry events (`agent.context_updated`, `findings.updated`; `useWSReducerTelemetry.ts`) patch caches or invalidate only instance-findings keys, never workflow keys; ticket workflow/agents keys are not nested under `detail`.

Client defaults live in `queryClient.ts`: `staleTime: Infinity` and no focus/reconnect refetch, since the WS reducer and the `onopen` `invalidateAllQueries` own freshness. Prefixes with no WS coverage are listed there with `NON_WS_STALE_TIME` so they still refetch on mount.

`useModels` owns the unified global model query/mutations; `useModelOptions(mode)` filters enabled rows by non-empty `cli_model`/`api_model`, and model effort selectors read the corresponding row effort list instead of applying client-side name gates.

Hooks live under `ui/src/hooks/`. Run `ls ui/src/hooks/` for the full list.

## WebSocket Protocol v2

Plain subscribe/event stream: no seq, cursor, snapshot, replay, or client heartbeat. Every `onopen` (first connect, reconnect, connection switch) calls `invalidateAllQueries`, an unfiltered `qc.invalidateQueries()` that refetches active queries.

### Files

- `useWebSocket.ts` — connection and reconnect; `useWSEventHandler.ts` owns message routing, `useWebSocketTypes.ts` owns event types
- `useWSProtocol.ts` — `WSEventV2` envelope and `WSSubscribeMessage`
- `useWSReducer.ts:1` — `dispatchV2Event`: event → cache invalidation/patch
- `useWSBootstrap.ts` — WS URL and `invalidateAllQueries`
- `useWSInvalidate.ts` — `throttledInvalidate`: leading+trailing per-query-key throttle (~1s) all reducer invalidations route through, so event bursts refetch heavy endpoints at most ~1/s
- `useWSReconnect.ts` — `computeReconnectDelay` (capped exponential backoff) + `useConnectionRecovery` (online/visibilitychange recovery)
- `useWebSocketSubscription.ts` — consumer hook for ticket-level subscriptions

### Connection

- Connects to `ws://host/api/v1/ws`
- Auto-reconnect with capped exponential backoff (`min(3s × 2^n, 30s)` + jitter), no attempt limit; revives immediately on `window.online` or tab becoming visible
- The server may close a slow client; `onclose` reconnects as usual
- Events are dispatched straight through `dispatchV2Event()` with no buffering or dedupe

### Subscribe Protocol

```json
{"action": "subscribe", "project_id": "myproject", "ticket_id": "TICKET-123"}
```

### Subscription Patterns

**Ticket-scoped:** Components use `useWebSocketSubscription(ticketId)`.

**Project-wide:** `WebSocketProvider` auto-subscribes with empty ticketId.

**Important:** Subscriptions must be gated on `projectsLoaded`. Project ID resolved fresh via `useConnectionsStore.getState().active().activeProject` each time.

## Event Types

Representative sample — canonical list in [be/internal/api/CLAUDE.md](../../../be/internal/api/CLAUDE.md); dispatcher: `useWSReducer.ts:1`.

| Event | Description |
|-------|-------------|
| `agent.started` | Agent spawned |
| `agent.completed` | Agent finished |
| `messages.updated` | Agent messages changed (~2s during execution) |
| `workflow.updated` | Workflow state changed |
| `global.running_agents` | Global broadcast; no project_id/ticket_id |

All events include: `type`, `project_id`, `ticket_id`, `workflow`, `timestamp`.

`global.running_agents` and `global.notifications` are routed before the reducer in `useWSEventHandler.ts`; the latter invalidates the connection/scope-keyed inbox queries from `useNotificationInbox.ts`, which also refresh on reconnect.

### Session channel

`subscribeSession(sessionId)`/`unsubscribeSession(sessionId)` (`useWebSocket.ts`, bookkeeping split into `useWSSessionChannel.ts`) join/leave a console-chat session's WS channel — authorized server-side per subscribe (a denied subscribe surfaces via `onSessionSubscriptionDenied`), ephemeral (no replay), and early-returned in `handleEvent` before the reducer via envelope `session_id`. Re-subscription on reconnect happens inside `useWebSocket`'s `onopen`; consumers (`useConsoleChatStream.ts`) must not re-send on their own reconnect detection. Exposed on `WebSocketContext`; delivery is the existing `addEventListener` path (`WebSocketProvider.tsx`), no second socket.

## Testing

Tests co-located with hook files using `.test.ts` suffix. Run: `make test-ui ARGS="src/hooks/"`
