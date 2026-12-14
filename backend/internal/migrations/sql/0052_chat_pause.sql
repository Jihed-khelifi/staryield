-- Preserve the contract of readings already in progress when V3 rolls out.
ALTER TABLE chat_sessions ADD COLUMN pause_on_hold boolean NOT NULL DEFAULT false;
