-- ©AngelaMos | 2026
-- 013_correlations.sql

-- +goose Up
CREATE TABLE correlation_groups (
    id          BIGSERIAL PRIMARY KEY,
    source_ip   TEXT NOT NULL,
    window_start TIMESTAMPTZ NOT NULL,
    window_seconds BIGINT NOT NULL CHECK (window_seconds > 0),
    first_seen  TIMESTAMPTZ NOT NULL,
    last_seen   TIMESTAMPTZ NOT NULL,
    event_count BIGINT NOT NULL DEFAULT 1,
    services    TEXT[] NOT NULL DEFAULT '{}',
    UNIQUE (source_ip, window_start, window_seconds)
);

CREATE INDEX idx_correlation_groups_last_seen ON correlation_groups (last_seen DESC);

-- +goose Down
DROP TABLE IF EXISTS correlation_groups;
