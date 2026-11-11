-- Start-time metadata of a console_chat, shown in the native console's Last
-- sessions list and reused when a closed chat is revived: the workdir's git
-- branch ('' = not a git repo) and the caller's reasoning-effort override
-- ('' = model/profile default).
ALTER TABLE agent_sessions ADD COLUMN console_branch TEXT NOT NULL DEFAULT '';
ALTER TABLE agent_sessions ADD COLUMN console_effort TEXT NOT NULL DEFAULT '';
