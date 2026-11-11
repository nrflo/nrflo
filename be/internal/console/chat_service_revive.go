package console

import (
	"fmt"
	"strings"

	"be/internal/id"
	"be/internal/repo"
)

// revive restarts a closed console_chat under its original session id:
// same engine/model/effort/profile, a fresh bearer, and the chat's latest refinery
// digest seeded into the first turn (the new engine has no transcript of
// its own). Stored history stays on the row, so a reattaching client shows
// it as before. Returns the new bearer.
func (s *ChatService) revive(sid, projectID string) (string, error) {
	sessionRepo := repo.NewAgentSessionRepo(s.deps.Pool, s.deps.Clock)
	row, err := sessionRepo.GetConsoleChat(sid)
	if err != nil {
		return "", fmt.Errorf("load console chat: %w", err)
	}
	if row == nil {
		return "", ErrChatSessionNotFound
	}
	if !strings.EqualFold(row.ProjectID, projectID) {
		return "", ErrChatProjectMismatch
	}
	profile, err := ProfileByName(row.ConsoleProfile)
	if err != nil {
		return "", err
	}
	engine := row.ConsoleEngine.String
	if engine == "" {
		engine = profile.DefaultEngine
	}
	extras, err := sessionRepo.ConsoleChatExtrasByIDs([]string{sid})
	if err != nil {
		return "", fmt.Errorf("load console chat start metadata: %w", err)
	}
	token := id.MintToken()
	err = s.launch(chatLaunch{
		sessionID: sid, projectID: row.ProjectID, engine: engine,
		modelID: row.ModelID.String, effectiveModelID: row.ModelID.String, effort: extras[sid].Effort,
		systemTemplateID: profile.SystemTemplateID, token: token,
		profile: profile, profileName: row.ConsoleProfile,
		yolo:     s.resolveSessionYolo(sid),
		refinery: s.refineryEffective(false, profile.RefineryDefault),
		seed:     s.originDigest(sid),
		persist: func() error {
			ok, err := sessionRepo.ReopenConsoleChat(sid, token)
			if err != nil {
				return fmt.Errorf("reopen console chat: %w", err)
			}
			if !ok {
				return ErrChatSessionNotFound
			}
			return nil
		},
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// Revive restarts sid's engine when it is not live (no-op when it is). The
// caller has already authorized access to the row; HTTP clients keep their
// own bearer, so the minted session token is not returned.
func (s *ChatService) Revive(sid string) error {
	if s.Live(sid) {
		return nil
	}
	row, err := repo.NewAgentSessionRepo(s.deps.Pool, s.deps.Clock).GetConsoleChat(sid)
	if err != nil {
		return fmt.Errorf("load console chat: %w", err)
	}
	if row == nil {
		return ErrChatSessionNotFound
	}
	_, err = s.revive(sid, row.ProjectID)
	return err
}
