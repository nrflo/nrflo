-- History payloads over 64 KiB are not stored (a finding rewritten wholesale on
-- every run duplicated multi-MB values per write); payload_bytes keeps the size.
ALTER TABLE findings_history ADD COLUMN payload_bytes INTEGER;
UPDATE findings_history SET payload_bytes = length(payload) WHERE payload IS NOT NULL;
UPDATE findings_history SET payload = NULL WHERE payload_bytes > 65536;
