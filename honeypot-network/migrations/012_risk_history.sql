-- ©AngelaMos | 2026
-- 012_risk_history.sql

-- +goose Up
ALTER TABLE events
    ADD COLUMN risk_score INTEGER NOT NULL DEFAULT 0 CHECK (risk_score BETWEEN 0 AND 100),
    ADD COLUMN severity TEXT NOT NULL DEFAULT 'low' CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    ADD COLUMN risk_reasons TEXT[] NOT NULL DEFAULT '{}';

CREATE TABLE attacker_risk_history (
    id              BIGSERIAL PRIMARY KEY,
    event_id        TEXT NOT NULL,
    session_id      TEXT NOT NULL,
    source_ip       TEXT NOT NULL,
    event_timestamp TIMESTAMPTZ NOT NULL,
    score           INTEGER NOT NULL CHECK (score BETWEEN 0 AND 100),
    severity        TEXT NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    reasons         TEXT[] NOT NULL DEFAULT '{}'
);

CREATE INDEX idx_risk_history_source_time ON attacker_risk_history (source_ip, event_timestamp DESC);
CREATE INDEX idx_risk_history_severity_time ON attacker_risk_history (severity, event_timestamp DESC);

-- +goose Down
DROP TABLE IF EXISTS attacker_risk_history;
ALTER TABLE events
    DROP COLUMN IF EXISTS risk_reasons,
    DROP COLUMN IF EXISTS severity,
    DROP COLUMN IF EXISTS risk_score;
