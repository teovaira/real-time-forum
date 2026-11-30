-- The whole forum schema. Every statement is idempotent, because it is run on
-- each start against a database that may already exist.

CREATE TABLE IF NOT EXISTS users (
    id            INTEGER PRIMARY KEY,
    nickname      TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    email         TEXT    NOT NULL UNIQUE COLLATE NOCASE,
    password_hash TEXT    NOT NULL,
    first_name    TEXT    NOT NULL,
    last_name     TEXT    NOT NULL,
    age           INTEGER NOT NULL CHECK (age BETWEEN 13 AND 120),
    gender        TEXT    NOT NULL CHECK (gender IN ('male', 'female', 'other')),
    created_at    TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
    token      TEXT    PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id) UNIQUE,
    created_at TEXT    NOT NULL,
    expires_at TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS posts (
    id         INTEGER PRIMARY KEY,
    user_id    INTEGER NOT NULL REFERENCES users(id),
    title      TEXT    NOT NULL,
    body       TEXT    NOT NULL,
    created_at TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS comments (
    id         INTEGER PRIMARY KEY,
    post_id    INTEGER NOT NULL REFERENCES posts(id),
    user_id    INTEGER NOT NULL REFERENCES users(id),
    body       TEXT    NOT NULL,
    created_at TEXT    NOT NULL
);

CREATE TABLE IF NOT EXISTS categories (
    id   INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    kind TEXT NOT NULL CHECK (kind IN ('demographic', 'genre', 'theme', 'discussion'))
);

CREATE TABLE IF NOT EXISTS post_categories (
    post_id     INTEGER NOT NULL REFERENCES posts(id),
    category_id INTEGER NOT NULL REFERENCES categories(id),
    PRIMARY KEY (post_id, category_id)
);

CREATE TABLE IF NOT EXISTS reactions (
    id          INTEGER PRIMARY KEY,
    user_id     INTEGER NOT NULL REFERENCES users(id),
    target_id   INTEGER NOT NULL,
    target_type TEXT    NOT NULL CHECK (target_type IN ('post', 'comment')),
    value       INTEGER NOT NULL CHECK (value = 1 OR value = -1),
    created_at  TEXT    NOT NULL,
    UNIQUE (user_id, target_id, target_type)
);

-- AUTOINCREMENT keeps ids from ever being reused: messages are ordered and
-- paged by id.
CREATE TABLE IF NOT EXISTS messages (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    sender_id   INTEGER NOT NULL REFERENCES users(id),
    receiver_id INTEGER NOT NULL REFERENCES users(id),
    body        TEXT    NOT NULL,
    image_path  TEXT,
    created_at  TEXT    NOT NULL,
    read_at     TEXT,
    CHECK (sender_id <> receiver_id)
);

CREATE INDEX IF NOT EXISTS idx_posts_created ON posts (created_at, id);
CREATE INDEX IF NOT EXISTS idx_comments_post ON comments (post_id, id);
CREATE INDEX IF NOT EXISTS idx_post_categories_category ON post_categories (category_id);
CREATE INDEX IF NOT EXISTS idx_reactions_target ON reactions (target_type, target_id, value);
-- A conversation is read in both directions, so each direction has its own
-- index ending in id, which pages history by id. The last one finds a
-- reader's unread messages.
CREATE INDEX IF NOT EXISTS idx_messages_pair ON messages (sender_id, receiver_id, id);
CREATE INDEX IF NOT EXISTS idx_messages_pair_rev ON messages (receiver_id, sender_id, id);
CREATE INDEX IF NOT EXISTS idx_messages_unread ON messages (receiver_id, read_at);

INSERT OR IGNORE INTO categories (name, kind) VALUES
    ('Shonen',           'demographic'),
    ('Shoujo',           'demographic'),
    ('Seinen',           'demographic'),
    ('Josei',            'demographic'),
    ('Action',           'genre'),
    ('Fantasy',          'genre'),
    ('Romance',          'genre'),
    ('Isekai',           'genre'),
    ('Mecha',            'genre'),
    ('Slice of Life',    'genre'),
    ('Horror',           'genre'),
    ('Comedy',           'genre'),
    ('Sports',           'genre'),
    ('School',           'theme'),
    ('Music',            'theme'),
    ('Military',         'theme'),
    ('Supernatural',     'theme'),
    ('Historical',       'theme'),
    ('Anime Discussion', 'discussion'),
    ('Manga',            'discussion'),
    ('Recommendations',  'discussion'),
    ('News',             'discussion'),
    ('Fan Creations',    'discussion'),
    ('General',          'discussion');
