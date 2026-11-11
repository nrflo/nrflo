package refinery

import "context"

type forceFoldKey struct{}

// withForcedFold marks ctx so consoleFoldGateOpen admits the fold regardless
// of the context threshold or tier gate (manual rotation needs a digest now).
func withForcedFold(ctx context.Context) context.Context {
	return context.WithValue(ctx, forceFoldKey{}, true)
}

func foldForced(ctx context.Context) bool {
	forced, _ := ctx.Value(forceFoldKey{}).(bool)
	return forced
}

// ForceConsoleFold synchronously folds sessionID's conversation into its digest,
// bypassing the fold-start gate. A live sidecar folds its pending delta; a
// chat without one (refinery off) gets a one-off fold of its whole history.
func (m *Manager) ForceConsoleFold(ctx context.Context, sessionID, projectID string) {
	ctx = withForcedFold(ctx)
	m.mu.Lock()
	sc, ok := m.sidecars[sessionID]
	m.mu.Unlock()
	if ok {
		sc.flush(ctx)
		return
	}
	m.foldConsole(ctx, &consoleSession{}, sessionID, projectID, nil)
}
