-- Split the worktree workspace injectable by who commits. Delegate workers get
-- workspace-delegate-worktree (server-owned commits via CommitAndCollect);
-- ticket-workflow worktrees keep workspace-worktree, where the agent commits
-- per its own prompt and nrflo merges the branch after the workflow succeeds.
-- The shared no-commit rule made ticket verify agents refuse to commit and
-- fail their clean-tree validation.
INSERT INTO default_templates (id, name, template, default_template, readonly, type, created_at, updated_at)
SELECT 'workspace-delegate-worktree', 'Workspace Context (Delegate Worktree)',
       template, default_template, 1, 'injectable', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
FROM default_templates WHERE id = 'workspace-worktree';

UPDATE default_templates
SET template = REPLACE(template,
	'- Never run `git commit` — nrflo commits your work onto its branch when the delegation ends; leave your changes uncommitted in the tree.',
	'- Commit on the current branch when your instructions say to; nrflo merges that branch after the workflow succeeds.'),
    default_template = REPLACE(default_template,
	'- Never run `git commit` — nrflo commits your work onto its branch when the delegation ends; leave your changes uncommitted in the tree.',
	'- Commit on the current branch when your instructions say to; nrflo merges that branch after the workflow succeeds.'),
    updated_at = CURRENT_TIMESTAMP
WHERE id = 'workspace-worktree';
