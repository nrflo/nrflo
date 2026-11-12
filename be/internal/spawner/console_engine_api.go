package spawner

import (
	"context"
	"fmt"
	"sync"
	"time"

	"be/internal/service"
	"be/internal/spawner/apirun"
	"be/internal/spawner/apirun/provider"
)

// consoleAPISystem is the system prompt for the api console engine: an
// nrflo-control + web-research assistant with no native file/edit/bash tools
// — its only capabilities are the console tool profile (workflow control,
// findings, project/ticket, web_search/web_fetch).
const consoleAPISystem = `You are nrflo's console assistant, reached over a direct API connection with no local CLI. You help the user drive nrflo workflows, inspect projects/tickets, and research topics via web_search/web_fetch. You have NO file, edit, or shell/bash tools: you cannot read or write files on the user's machine and cannot execute commands. Use the tools available to you to answer the user's requests.`

// costOnlyObserver feeds a console api session's running cost from turn
// usage without touching the context ledger — a console chat has no context
// watcher-driven GC to reconcile against, so only OnUsage does anything.
type costOnlyObserver struct{ sessionID string }

func (o costOnlyObserver) OnMessage(role string, blocks []provider.ContentBlock) {}

func (o costOnlyObserver) OnUsage(u provider.Usage) {
	AddSessionCostUsage(o.sessionID, u.InputTokens, u.OutputTokens, u.CacheReadTokens, u.CacheCreationTokens)
}

// newConsoleAPIProvider is a test seam (the same package-level factory idiom as
// lookPath/dialAppServer) so tests can inject a fake provider without a
// network call or real credentials.
var newConsoleAPIProvider = service.BuildAPIProvider

// apiConsoleEngine drives an in-process apirun.Conversation for a human
// console chat session: no CLI process, no PTY. Approvals exist only for the
// gated native fs tools (console_engine_api_approval.go); every other
// console-profile tool dispatches unprompted. Like codexEngine/claudeEngine it
// holds no processInfo, so it is structurally exempt from the autonomous
// nudge/stall/restart-cap policies — that requirement is structural, not a
// flag, the same as the other two engines.
type apiConsoleEngine struct {
	sink Sink
	api  APIEngineDeps

	mu                sync.Mutex
	spec              EngineSpec
	conv              *apirun.Conversation
	cancel            context.CancelFunc
	runCtx            context.Context
	turnActive        bool
	turnCancel        context.CancelFunc
	steered           []string // mid-turn user input awaiting delivery (console_engine_api_steer.go)
	stopped           bool
	seedConsumed      bool
	lastTurnStatus    string
	lastCallbackLevel int
	turnWG            sync.WaitGroup

	events       chan EngineEvent
	stopping     chan struct{}
	stopOnce     sync.Once
	stoppingOnce sync.Once

	// rateLimitBackoff drives the bounded in-turn retry after a RATE_LIMITED
	// turn (one entry per retry). Injectable so tests use tiny delays.
	rateLimitBackoff []time.Duration

	// approvals gates the mutating native fs tools (edit_file/write_file/bash)
	// behind a human decision; approvalTimeout is injectable for tests.
	approvals       *apiEngineApprovals
	approvalTimeout time.Duration
}

func newAPIConsoleEngine(deps EngineDeps) *apiConsoleEngine {
	return &apiConsoleEngine{
		sink:             deps.Sink,
		api:              deps.API,
		events:           make(chan EngineEvent, 256),
		stopping:         make(chan struct{}),
		rateLimitBackoff: []time.Duration{30 * time.Second, 60 * time.Second},
		approvals:        newAPIEngineApprovals(),
		approvalTimeout:  consoleApprovalTimeout,
	}
}

func (e *apiConsoleEngine) Name() string { return "api" }

// UsesToolBridge is false: EngineDeps.API injects the console registry
// in-process, so there is no bridge that can fail to come up.
func (e *apiConsoleEngine) UsesToolBridge() bool { return false }

// BackgroundTasks: the console api ToolEnv wires no FSSession, so bash
// run_in_background is unavailable here.
func (e *apiConsoleEngine) BackgroundTasks() int { return 0 }

// Start gates api_mode_enabled (mirrors spawner_prepare.go's autonomous
// api_mode_disabled gate — a runtime toggle read fresh here, not at server
// boot), resolves the provider, and builds the Conversation. No process, no
// PTY, no profile dir to write — turns run as goroutines on runCtx.
func (e *apiConsoleEngine) Start(ctx context.Context, spec EngineSpec) error {
	settingsSvc := service.NewGlobalSettingsService(e.api.Pool, e.api.Clock)
	enabled, _ := settingsSvc.Get("api_mode_enabled")
	if enabled != "true" {
		return service.ErrAPIModeDisabled
	}

	prov, err := newConsoleAPIProvider(ctx, e.api.Pool, e.api.Clock, spec.APIProvider, spec.ProjectID)
	if err != nil {
		return fmt.Errorf("api console engine: %w", err)
	}
	captureThinking, _ := settingsSvc.GetCaptureThinkingEnabled(spec.ProjectID)

	runCtx, cancel := context.WithCancel(ctx)

	e.mu.Lock()
	e.spec = spec
	e.runCtx = runCtx
	e.cancel = cancel
	e.mu.Unlock()

	// Native fs tools (read_file/edit_file/write_file/glob/grep/bash/
	// bash_output/kill_shell) join the console profile when the chat has a
	// workdir and the effective policy allows it: a profile's
	// NativeToolPolicy="none" (e.g. t0-decider) always refuses them —
	// bypassing api_native_tools_enabled would defeat the profile's no-fs/
	// bash invariant — "full" always allows them, and "" (no profile) keeps
	// today's api_native_tools_enabled global gate. The mutating ones
	// (edit_file/write_file/bash) are approval-gated
	// (console_engine_api_approval.go). The system prompt fallback swaps to
	// the variant that stops claiming "no local tools".
	tools, handlers, env := e.api.Tools, e.api.Handlers, e.api.ToolEnv
	fallback := consoleAPISystem
	fsAllowed := spec.NativeToolPolicy == NativeToolPolicyFull ||
		(spec.NativeToolPolicy == "" && apiNativeToolsEnabled(e.api.Pool, e.api.Clock))
	if spec.WorkDir != "" && fsAllowed {
		tools, handlers = e.withFSTools(tools, handlers)
		env.WorkDir = spec.WorkDir
		fallback = consoleAPIFSSystem
	}
	system := spec.SystemPrompt
	if system == "" {
		sysVars := map[string]string{"PROJECT_ID": spec.ProjectID, "MODEL": spec.Model, "NODE_ID": spec.SessionID}
		system = renderAPISystemPrompt(runCtx, e.api.Pool, "api-console-system-prompt", sysVars, fallback)
	}

	e.conv = apirun.NewConversation(apirun.Config{
		Provider: prov,
		Sink:     &apiEngineSink{sessionID: spec.SessionID, sink: e.sink, pool: e.api.Pool, clock: e.api.Clock},
		AgentSvc: e.sink,
		System:   system,
		Tools:    tools,
		Handlers: handlers,
		Env:      env,
		// Prompt caching mirrors the autonomous api backend (backend.go): one
		// marker on the system block (also caches tool definitions) plus a
		// sliding marker on the conversation tail each turn.
		CacheBreakpoints: []provider.CacheBreakpoint{
			{Target: provider.CacheTargetSystem},
			{Target: provider.CacheTargetMessage},
		},
		Model:           spec.Model,
		MaxContext:      spec.MaxContext,
		ReasoningEffort: spec.ReasoningEffort,
		CaptureThinking: captureThinking,
		Stream:          &apiEngineStream{e: e},
		Observer:        costOnlyObserver{sessionID: spec.SessionID},
		// A profile's ContextBudgetTokens wins when set (e.g. t0-decider's
		// 30k); otherwise the derived per-model default (context_budget_fraction
		// * MaxContext, or the context_budget_default absolute override), same
		// as a console chat with no profile always got. Idle-gap GC is still
		// driven by cache_ttl_sec.
		Watcher: newAPIContextWatcher(e.api.Pool, e.api.Clock, spec.SessionID, spec.Model, watcherBudget(e.api.Pool, spec.ContextBudgetTokens, spec.MaxContext)),
		Steer:   apiEngineSteerSource{e: e},
	})

	return nil
}

// SendUserTurn persists the user_input row BEFORE starting the turn goroutine
// — same ordering rationale as codexEngine (console_engine_codex.go:156-160)
// — emits turn_started, runs the shared tool-use loop on e.runCtx, then emits
// turn_completed (PASS) or error (anything else). turn.Skill, when set,
// replaces the provider-visible base text with the skill's expanded body
// (expandSkillTurn) before the seed-context prepend — this engine's side of
// the Rule 6 seam; the persisted row still gets turn.Text unchanged.
func (e *apiConsoleEngine) SendUserTurn(ctx context.Context, turn UserTurn) error {
	text := turn.Text
	e.mu.Lock()
	// A turn must never start once Stop has begun: Stop closes e.events after
	// turnWG.Wait(), so a turnWG.Add racing that Wait is both WaitGroup misuse
	// and a send on a closed channel from the emit below.
	if e.stopped {
		e.mu.Unlock()
		return ErrEngineStopped
	}
	if e.turnActive {
		e.mu.Unlock()
		return ErrTurnActive
	}
	conv, runCtx, spec := e.conv, e.runCtx, e.spec
	if conv == nil || runCtx == nil {
		e.mu.Unlock()
		return fmt.Errorf("api console engine: not started")
	}
	e.turnActive = true
	turnCtx, turnCancel := context.WithCancel(runCtx)
	e.turnCancel = turnCancel
	e.turnWG.Add(1)
	base := text
	if turn.Skill != nil {
		base = expandSkillTurn(turn.Skill)
	}
	providerText := base
	if !e.seedConsumed && spec.SeededContext != "" {
		providerText = seededTurnText(spec.SeededContext, base)
	}
	e.seedConsumed = true
	e.mu.Unlock()

	// emitMessage persists the ORIGINAL user text (not providerText), so the
	// UI/DB row shows only what the user typed — the seeded digest is
	// model-visible context, not a persisted user message (matching codex's
	// original-text persistence and claude's hook additionalContext).
	emitMessage(spec.SessionID, text, turn.MessageCategory(), e.sink)
	e.emit(EngineEvent{Type: EventTurnStarted, SessionID: spec.SessionID})

	go func() {
		defer e.turnWG.Done()
		proc := &apiEngineProcState{e: e}
		status := conv.SendTurn(turnCtx, proc, providerText)

		// Bounded in-turn retry on rate limits: unlike autonomous api agents
		// (which relaunch via the spawner's backoff dance), a console chat
		// has no relauncher — without this a 429 just ends the turn with an
		// error. The user text is already in the history, so retries resume
		// rather than re-send.
		for i := 0; status == "RATE_LIMITED" && i < len(e.rateLimitBackoff); i++ {
			delay := e.rateLimitBackoff[i]
			emitMessage(spec.SessionID, fmt.Sprintf("provider rate-limited — retrying in %s (attempt %d/%d)", delay, i+1, len(e.rateLimitBackoff)), "system", e.sink)
			timer := time.NewTimer(delay)
			select {
			case <-timer.C:
				status = conv.ResumeTurn(turnCtx, proc)
			case <-turnCtx.Done():
				timer.Stop()
				status = "CANCELLED"
			case <-e.stopping:
				timer.Stop()
				status = "CANCELLED"
			}
		}

		// Steered input that arrived after the loop's last tool boundary would
		// be dropped if the turn went idle now — run it as a continuation
		// first. The empty-check and the idle flip share one critical section,
		// so a SteerUserTurn racing the flip either lands in a continuation or
		// is rejected with ErrNoActiveTurn (console_engine_api_steer.go).
		for {
			e.mu.Lock()
			if status != "PASS" || len(e.steered) == 0 {
				e.turnActive = false
				e.turnCancel = nil
				e.mu.Unlock()
				break
			}
			leftover := e.takeSteeredLocked()
			e.mu.Unlock()
			status = conv.SendTurn(turnCtx, proc, leftover)
		}

		if status == "PASS" {
			e.emit(EngineEvent{Type: EventTurnCompleted, SessionID: spec.SessionID})
			return
		}
		if status == "CANCELLED" {
			e.emit(EngineEvent{Type: EventTurnCompleted, SessionID: spec.SessionID})
			return
		}
		e.emit(EngineEvent{Type: EventError, SessionID: spec.SessionID, Text: fmt.Sprintf("turn ended: %s", status), IsError: true})
	}()

	return nil
}

// InterruptTurn cancels only the current Conversation.SendTurn call; the
// session-level context and accumulated conversation remain live.
func (e *apiConsoleEngine) InterruptTurn(_ context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.turnActive || e.turnCancel == nil {
		return ErrNoActiveTurn
	}
	e.turnCancel()
	return nil
}

// Events returns the normalized event channel, closed when Stop completes.
func (e *apiConsoleEngine) Events() <-chan EngineEvent { return e.events }
