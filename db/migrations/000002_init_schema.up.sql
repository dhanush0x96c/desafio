CREATE TYPE desafio.commit_status AS ENUM (
    'draft',
    'active',
    'awaiting_resolution',
    'delivered',
    'missed',
    'ghosted'
    );

CREATE TABLE desafio.profiles
(
    id           UUID PRIMARY KEY,
    username     TEXT        NOT NULL UNIQUE,
    display_name TEXT,
    bio          TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE desafio.commits
(
    id                         UUID PRIMARY KEY               DEFAULT gen_random_uuid(),
    user_id                    UUID                  NOT NULL REFERENCES desafio.profiles (id),
    title                      TEXT                  NOT NULL CHECK (char_length(title) BETWEEN 10 AND 280),
    description                TEXT CHECK (char_length(description) <= 4000),
    status                     desafio.commit_status NOT NULL DEFAULT 'draft',
    deadline                   TIMESTAMPTZ,
    success_condition          TEXT CHECK (char_length(success_condition) <= 1000),
    original_deadline          TIMESTAMPTZ,
    original_success_condition TEXT,
    activated_at               TIMESTAMPTZ,
    resolved_at                TIMESTAMPTZ,
    created_at                 TIMESTAMPTZ           NOT NULL DEFAULT now(),
    updated_at                 TIMESTAMPTZ           NOT NULL DEFAULT now()
);

CREATE TABLE desafio.amendments
(
    id                    UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    commit_id             UUID        NOT NULL REFERENCES desafio.commits (id) ON DELETE CASCADE,
    reason                TEXT        NOT NULL CHECK (char_length(reason) BETWEEN 10 AND 1000),
    new_deadline          TIMESTAMPTZ,
    new_success_condition TEXT CHECK (char_length(new_success_condition) <= 1000),
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE desafio.reflections
(
    commit_id  UUID PRIMARY KEY REFERENCES desafio.commits (id) ON DELETE CASCADE,
    body       TEXT        NOT NULL CHECK (char_length(body) BETWEEN 50 AND 10000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_commits_user_id ON desafio.commits (user_id);
CREATE INDEX idx_commits_status ON desafio.commits (status);
CREATE INDEX idx_amendments_commit_id ON desafio.amendments (commit_id);
