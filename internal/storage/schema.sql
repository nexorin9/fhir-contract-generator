-- FHIR Contract Generator — SQLite Schema
-- 契约版本历史表

CREATE TABLE IF NOT EXISTS contract_versions (
    id          TEXT PRIMARY KEY,
    input_hash  TEXT NOT NULL,
    output_hash TEXT NOT NULL,
    summary     TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE INDEX IF NOT EXISTS idx_contract_created_at ON contract_versions(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_contract_input_hash  ON contract_versions(input_hash);