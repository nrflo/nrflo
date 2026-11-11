package console

import (
	"github.com/google/uuid"

	"context"
	"fmt"

	"be/internal/model"
	"be/internal/repo"
	"be/internal/spawner"
	"be/internal/ws"
)

// chatLaunch is everything needed to start an engine for a console_chat row:
// create mints a new row (persist inserts it), revive reopens an existing one.
type chatLaunch struct {
	sessionID, projectID, engine, modelID, effectiveModelID string
	effort, systemTemplateID, token, profileName            string
	profile                                                 Profile
	yolo, refinery                                          bool
	// persist writes the row once the engine is built, before Start.
	persist func() error
	// seed, when non-empty, is prepended to the first user turn.
	seed string
	// fresh marks a new chat: its start branch/effort are recorded (a revive
	// keeps the originals).
	fresh bool
}

// launch builds the engine spec/registry/engine, persists the row, starts
// the engine, and registers the live session with its cost tracking,
// refinery sidecar, event pump, and tool-surface watchdog.
func (s *ChatService) launch(l chatLaunch) error {
	spec, err := buildChatEngineSpec(s.deps.Pool, s.deps.Clock, chatSpecParams{
		SessionID:           l.sessionID,
		ProjectID:           l.projectID,
		Engine:              l.engine,
		ModelID:             l.modelID,
		ReasoningEffort:     l.effort,
		SpawnToken:          l.token,
		ServerURL:           s.deps.ServerURL,
		SystemTemplateID:    l.systemTemplateID,
		Catalogue:           l.profile.Catalogue,
		NativeToolPolicy:    l.profile.NativeToolPolicy,
		ContextBudgetTokens: l.profile.ContextBudgetTokens,
		DefaultModelID:      l.profile.DefaultModelID,
		DefaultEffort:       l.profile.DefaultEffort,
		Yolo:                l.yolo,
	})
	if err != nil {
		return err
	}
	// A revived chat's id already owns a CLI transcript; claude rejects a
	// reused --session-id, so the new engine gets its own (as rotation does).
	if !l.fresh {
		spec.CLISessionID = uuid.New().String()
	}

	// Built unconditionally (no engine name-check) — a chat engine gets the
	// same tool profile the mcp-external bridge serves; claude/codex simply
	// ignore EngineDeps.API. Catalogue (nil for no profile) restricts it to
	// the profile's allowlist.
	reg, err := BuildRegistry(s.deps.Tools, l.profile.Catalogue)
	if err != nil {
		return fmt.Errorf("build console tool registry: %w", err)
	}
	eng, err := s.engineFactory(l.engine, spawner.EngineDeps{
		Sink: &chatSink{
			pool: s.deps.Pool, clock: s.deps.Clock, wsHub: s.deps.WSHub, errorSvc: s.deps.ErrorSvc,
			sessionID: l.sessionID, projectID: l.projectID, refinery: s.deps.RefineryMgr,
		},
		PTY:       s.deps.PTY,
		Hub:       s.deps.Hub,
		NrfloPath: resolveNrfloPath(),
		API: spawner.APIEngineDeps{
			Pool:     s.deps.Pool,
			Clock:    s.deps.Clock,
			Tools:    Specs(reg),
			Handlers: reg,
			ToolEnv:  NewToolEnv(s.deps.Tools, l.sessionID, l.projectID, model.AgentSessionKindConsoleChat),
		},
	})
	if err != nil {
		return fmt.Errorf("build console engine: %w", err)
	}

	if err := l.persist(); err != nil {
		return err
	}
	sessionRepo := repo.NewAgentSessionRepo(s.deps.Pool, s.deps.Clock)
	if l.fresh {
		branch, _, _, _ := gitWorkdirStatus(spec.WorkDir)
		_ = sessionRepo.SetConsoleStart(l.sessionID, branch, l.effort)
	}

	if err := eng.Start(context.Background(), spec); err != nil {
		eng.Stop()
		_, _ = sessionRepo.CloseConsoleChat(l.sessionID)
		return fmt.Errorf("start console engine: %w", err)
	}

	// effectiveModelID is the registry slug chatModelResolver priced under.
	spawner.RegisterSessionCost(l.sessionID, l.effectiveModelID, s.deps.Pool, s.deps.Clock, func(snap spawner.CostSnapshot) {
		pushSessionEvent(s.deps.WSHub, l.sessionID, l.projectID, ws.EventSessionCostUpdated, map[string]interface{}{
			"session_id":    l.sessionID,
			"cost_estimate": snap.CostUSD,
			"pricing_known": snap.PricingKnown,
		})
	})
	if s.deps.RefineryMgr != nil && l.refinery {
		s.deps.RefineryMgr.Start(l.sessionID, l.projectID)
	}

	sess := newChatSession(l.sessionID, l.projectID, l.engine, l.effectiveModelID, l.effort, l.systemTemplateID, spec.WorkDir, l.profileName, spec.MaxContext, eng)
	if l.seed != "" {
		sess.setSeedContext(l.seed)
	}
	s.mu.Lock()
	s.sessions[l.sessionID] = sess
	s.mu.Unlock()

	go pumpChatEvents(s.deps.Pool, s.deps.Clock, s.deps.WSHub, sess, func() { s.engineExited(sess) }, s.maybeRotate, s.flushQueuedPrompts)
	go s.watchToolSurface(sess, toolSurfaceGrace)
	return nil
}
