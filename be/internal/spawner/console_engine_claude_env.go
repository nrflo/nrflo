package spawner

// consoleClaudeAutoBackgroundMs caps how long a console chat's foreground
// Bash call blocks before the CLI moves it to the background; completion then
// arrives as a <task-notification> turn (adopted by NotifyUserPrompt).
const consoleClaudeAutoBackgroundMs = "30000"

func consoleClaudeEnv(base []string) []string {
	env := make([]string, 0, len(base)+1)
	env = append(env, base...)
	return append(env, "CLAUDE_CODE_AUTO_BACKGROUND_TIMEOUT_MS="+consoleClaudeAutoBackgroundMs)
}
