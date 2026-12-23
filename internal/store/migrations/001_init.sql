CREATE TABLE users (
    id            TEXT PRIMARY KEY,
    username      TEXT NOT NULL UNIQUE COLLATE NOCASE,
    password_hash TEXT NOT NULL, -- empty for accounts that only use a social login
    admin         INTEGER NOT NULL DEFAULT 0,
    blocked       INTEGER NOT NULL DEFAULT 0,
    created_at    INTEGER NOT NULL
);

CREATE TABLE identities (
    provider TEXT NOT NULL,
    subject  TEXT NOT NULL,
    user_id  TEXT NOT NULL REFERENCES users(id),
    PRIMARY KEY (provider, subject)
);

CREATE TABLE sessions (
    token_hash TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users(id),
    expires_at INTEGER NOT NULL
);
CREATE INDEX sessions_user ON sessions(user_id);

CREATE TABLE sets (
    id              TEXT PRIMARY KEY,
    owner_id        TEXT NOT NULL REFERENCES users(id),
    created_at      INTEGER NOT NULL,
    current_version TEXT NOT NULL,
    review_version  TEXT,
    public_version  TEXT,
    reject_reason   TEXT -- not null after a rejection
);
CREATE INDEX sets_owner ON sets(owner_id);

CREATE TABLE versions (
    id          TEXT PRIMARY KEY,
    set_id      TEXT NOT NULL,
    title       TEXT NOT NULL,
    description TEXT NOT NULL,
    language    TEXT NOT NULL,
    card_count  INTEGER NOT NULL,
    cards       TEXT NOT NULL, -- JSON
    created_at  INTEGER NOT NULL
);
CREATE INDEX versions_set ON versions(set_id);
