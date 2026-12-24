-- Model audit 2026-12-24. Anthropic rows from platform.claude.com
-- /docs/en/models/overview and .../pricing; OpenAI API rows and prices from
-- developers.openai.com/api/docs/{models,pricing}; codex contexts, efforts and
-- defaults from the codex 0.180.0 bundled catalog. Claude Code opens native-1M
-- models at 1M from the bare id, so opus-5-6 has no "[1m]" twin.
INSERT INTO models (
    id, provider, display_name, cli_model, api_model, cli_efforts, api_efforts,
    cli_context, api_context, fallback_models, default_effort, read_only,
    enabled, created_at, updated_at, release_date,
    price_in, price_out, price_cache_write, price_cache_read
) VALUES
('fable-5-2', 'anthropic', 'Claude Fable 5.2', 'claude-fable-5-2', 'claude-fable-5-2', '["low","medium","high","xhigh","max"]', '["low","medium","high","xhigh","max"]', 1000000, 1000000, 'claude-opus-5-6', '', 1, 1, '2026-12-24T00:00:00Z', '2026-12-24T00:00:00Z', '2026-11-09', 8, 40, 10, 0.2),
('opus-5-6', 'anthropic', 'Claude Opus 5.6', 'claude-opus-5-6', 'claude-opus-5-6', '["low","medium","high","xhigh","max"]', '["low","medium","high","xhigh","max"]', 1000000, 1000000, 'claude-opus-5-5', '', 1, 1, '2026-12-24T00:00:00Z', '2026-12-24T00:00:00Z', '2026-12-21', 4, 20, 5, 0.2),
('sonnet-5-6', 'anthropic', 'Claude Sonnet 5.6', 'claude-sonnet-5-6', 'claude-sonnet-5-6', '["low","medium","high","xhigh","max"]', '["low","medium","high","xhigh","max"]', 1000000, 1000000, '', '', 1, 1, '2026-12-24T00:00:00Z', '2026-12-24T00:00:00Z', '2026-12-21', 2, 10, 2.5, 0.1),
('gpt-6.3-astra', 'openai', 'GPT-6.3 Astra', 'gpt-6.3-astra', 'gpt-6.3-astra', '["low","medium","high","xhigh","max","ultra"]', '["low","medium","high","xhigh","max"]', 272000, 1050000, '', 'low', 1, 1, '2026-12-24T00:00:00Z', '2026-12-24T00:00:00Z', '2026-12-11', 8, 40, 10, 0.4),
('gpt-6.2-sol', 'openai', 'GPT-6.2 Sol', 'gpt-6.2-sol', 'gpt-6.2-sol', '["low","medium","high","xhigh","max","ultra"]', '["low","medium","high","xhigh","max"]', 500000, 1050000, '', 'low', 1, 1, '2026-12-24T00:00:00Z', '2026-12-24T00:00:00Z', '2026-11-17', 2, 10, 2.5, 0.1),
('gpt-6.1-terra', 'openai', 'GPT-6.1 Terra', 'gpt-6.1-terra', 'gpt-6.1-terra', '["low","medium","high","xhigh","max","ultra"]', '["low","medium","high","xhigh","max"]', 500000, 1050000, '', 'low', 1, 1, '2026-12-24T00:00:00Z', '2026-12-24T00:00:00Z', '2026-10-26', 1, 5, 1.25, 0.05);

UPDATE models SET fallback_models = 'claude-opus-5-6' WHERE id IN ('fable-5', 'fable-5-1');

-- Context drift: these open 1M from the bare CLI id; gpt-6.1-sol is 500k in codex.
UPDATE models SET cli_context = 1000000 WHERE id IN ('opus-4-7', 'opus-4-8', 'opus-5', 'opus-5-5');
UPDATE models SET cli_context = 500000, release_date = '2026-09-29' WHERE id = 'gpt-6.1-sol';
UPDATE models SET release_date = '2026-09-03' WHERE id = 'gpt-6-astra';

-- Pricing drift; cache write follows the 1.25x seed convention.
UPDATE models SET price_in = 5, price_out = 30, price_cache_write = 6.25, price_cache_read = 0.5 WHERE id = 'gpt-5.6-sol';
UPDATE models SET price_in = 0.75, price_out = 4.5, price_cache_write = 0.9375, price_cache_read = 0.075 WHERE id = 'gpt-5.4-mini';

-- Migrate references. Superseded catalog rows stay enabled (still served), the
-- redundant "[1m]" twins are deleted below, and agent_sessions is never
-- rewritten (000170/000210).
WITH gen_map(old_id, new_id) AS (VALUES ('opus-5-5', 'opus-5-6'), ('opus-5-5-1m', 'opus-5-6'), ('opus-5-1m', 'opus-5'), ('opus-4-8-1m', 'opus-4-8'), ('opus-4-7-1m', 'opus-4-7'),('sonnet-5-5', 'sonnet-5-6'), ('fable-5-1', 'fable-5-2'), ('gpt-6-sol', 'gpt-6.2-sol'), ('gpt-6.1-sol', 'gpt-6.2-sol'), ('gpt-6-astra', 'gpt-6.3-astra'))
UPDATE agent_definitions
SET model = (SELECT new_id FROM gen_map WHERE old_id = model)
WHERE model IN (SELECT old_id FROM gen_map);

WITH gen_map(old_id, new_id) AS (VALUES ('opus-5-5', 'opus-5-6'), ('opus-5-5-1m', 'opus-5-6'), ('opus-5-1m', 'opus-5'), ('opus-4-8-1m', 'opus-4-8'), ('opus-4-7-1m', 'opus-4-7'),('sonnet-5-5', 'sonnet-5-6'), ('fable-5-1', 'fable-5-2'), ('gpt-6-sol', 'gpt-6.2-sol'), ('gpt-6.1-sol', 'gpt-6.2-sol'), ('gpt-6-astra', 'gpt-6.3-astra'))
UPDATE agent_definitions
SET low_consumption_model = (SELECT new_id FROM gen_map WHERE old_id = low_consumption_model)
WHERE low_consumption_model IN (SELECT old_id FROM gen_map);

WITH gen_map(old_id, new_id) AS (VALUES ('opus-5-5', 'opus-5-6'), ('opus-5-5-1m', 'opus-5-6'), ('opus-5-1m', 'opus-5'), ('opus-4-8-1m', 'opus-4-8'), ('opus-4-7-1m', 'opus-4-7'),('sonnet-5-5', 'sonnet-5-6'), ('fable-5-1', 'fable-5-2'), ('gpt-6-sol', 'gpt-6.2-sol'), ('gpt-6.1-sol', 'gpt-6.2-sol'), ('gpt-6-astra', 'gpt-6.3-astra'))
UPDATE system_agent_definitions
SET model = (SELECT new_id FROM gen_map WHERE old_id = model)
WHERE model IN (SELECT old_id FROM gen_map);

WITH gen_map(old_id, new_id) AS (VALUES ('opus-5-5', 'opus-5-6'), ('opus-5-5-1m', 'opus-5-6'), ('opus-5-1m', 'opus-5'), ('opus-4-8-1m', 'opus-4-8'), ('opus-4-7-1m', 'opus-4-7'),('sonnet-5-5', 'sonnet-5-6'), ('fable-5-1', 'fable-5-2'), ('gpt-6-sol', 'gpt-6.2-sol'), ('gpt-6.1-sol', 'gpt-6.2-sol'), ('gpt-6-astra', 'gpt-6.3-astra'))
UPDATE workflows
SET observer_model = (SELECT new_id FROM gen_map WHERE old_id = observer_model)
WHERE observer_model IN (SELECT old_id FROM gen_map);

WITH gen_map(old_id, new_id) AS (VALUES ('opus-5-5', 'opus-5-6'), ('opus-5-5-1m', 'opus-5-6'), ('opus-5-1m', 'opus-5'), ('opus-4-8-1m', 'opus-4-8'), ('opus-4-7-1m', 'opus-4-7'),('sonnet-5-5', 'sonnet-5-6'), ('fable-5-1', 'fable-5-2'), ('gpt-6-sol', 'gpt-6.2-sol'), ('gpt-6.1-sol', 'gpt-6.2-sol'), ('gpt-6-astra', 'gpt-6.3-astra'))
UPDATE config
SET value = (SELECT new_id FROM gen_map WHERE old_id = value)
WHERE key = 'observer_model' AND value IN (SELECT old_id FROM gen_map);

WITH gen_map(old_id, new_id) AS (VALUES ('opus-5-5', 'opus-5-6'), ('opus-5-5-1m', 'opus-5-6'), ('opus-5-1m', 'opus-5'), ('opus-4-8-1m', 'opus-4-8'), ('opus-4-7-1m', 'opus-4-7'),('sonnet-5-5', 'sonnet-5-6'), ('fable-5-1', 'fable-5-2'), ('gpt-6-sol', 'gpt-6.2-sol'), ('gpt-6.1-sol', 'gpt-6.2-sol'), ('gpt-6-astra', 'gpt-6.3-astra'))
UPDATE tier_models
SET model_id = (SELECT new_id FROM gen_map WHERE old_id = model_id)
WHERE model_id IN (SELECT old_id FROM gen_map);

-- The bare ids open the same 1M window; opus-4-6-1m stays (4.6 needs the suffix).
DELETE FROM models WHERE id IN ('opus-4-7-1m', 'opus-4-8-1m', 'opus-5-1m', 'opus-5-5-1m');
