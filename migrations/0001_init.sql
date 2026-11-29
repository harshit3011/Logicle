-- Logicle initial schema.

CREATE TABLE topics (
    slug        text PRIMARY KEY CHECK (slug ~ '^[a-z0-9][a-z0-9-]*$'),
    name        text NOT NULL,
    emoji       text NOT NULL,
    color       text NOT NULL CHECK (color ~ '^#[0-9a-fA-F]{6}$'),
    sort_order  int  NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE challenges (
    id                 text PRIMARY KEY CHECK (id ~ '^[a-z0-9][a-z0-9-]*$'),
    slug               text NOT NULL UNIQUE,
    title              text NOT NULL,
    topic              text NOT NULL REFERENCES topics (slug),
    format             text NOT NULL CHECK (format IN ('design', 'quiz')),
    level              text NOT NULL CHECK (level IN ('junior', 'mid', 'senior')),
    tags               text[] NOT NULL DEFAULT '{}',
    estimated_minutes  int  NOT NULL CHECK (estimated_minutes > 0),
    prompt_md          text NOT NULL,
    reference_md       text NOT NULL DEFAULT '',          -- design only (spoiler)
    hints              jsonb NOT NULL DEFAULT '[]',        -- design only (spoiler)
    key_points         jsonb NOT NULL DEFAULT '[]',        -- design only (spoiler)
    questions          jsonb NOT NULL DEFAULT '[]',        -- quiz only (answers are spoilers)
    source_path        text NOT NULL,
    content_hash       text NOT NULL,
    active             boolean NOT NULL DEFAULT true,      -- false when the file is removed
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX challenges_practice_idx ON challenges (topic, format, level) WHERE active;

-- weekday uses Go's time.Weekday numbering: 0 = Sunday ... 6 = Saturday.
-- A weekday may map to several topics; the daily is picked from their union.
CREATE TABLE weekday_rotation (
    track    text     NOT NULL,
    weekday  smallint NOT NULL CHECK (weekday BETWEEN 0 AND 6),
    topic    text     NOT NULL REFERENCES topics (slug),
    PRIMARY KEY (track, weekday, topic)
);

-- One challenge per (date, track). 'manual' rows come from config/schedule.yaml;
-- 'auto' rows are written the first time a date is resolved from the rotation, which
-- freezes the pick even if new content is added later in the day.
CREATE TABLE daily_schedule (
    date          date NOT NULL,
    track         text NOT NULL,
    challenge_id  text NOT NULL REFERENCES challenges (id),
    source        text NOT NULL CHECK (source IN ('manual', 'auto')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (date, track)
);

CREATE INDEX daily_schedule_challenge_idx ON daily_schedule (track, challenge_id);

CREATE TABLE results (
    id              bigserial PRIMARY KEY,
    anon_device_id  uuid     NOT NULL,
    challenge_id    text     NOT NULL REFERENCES challenges (id),
    date            date     NOT NULL,                     -- UTC date the play counts for
    track           text,                                  -- set for daily mode only
    mode            text     NOT NULL CHECK (mode IN ('daily', 'practice')),
    format          text     NOT NULL CHECK (format IN ('design', 'quiz')),
    time_seconds    int      NOT NULL CHECK (time_seconds >= 0),
    hints_used      smallint NOT NULL DEFAULT 0 CHECK (hints_used BETWEEN 0 AND 3),
    score           smallint NOT NULL CHECK (score >= 0),
    max_score       smallint NOT NULL CHECK (max_score > 0),
    detail          jsonb    NOT NULL DEFAULT '{}',
    created_at      timestamptz NOT NULL DEFAULT now(),
    CHECK (score <= max_score),
    CHECK ((mode = 'daily') = (track IS NOT NULL))
);

-- Daily mode: one result per device per day per track.
CREATE UNIQUE INDEX results_daily_once_idx ON results (anon_device_id, date, track) WHERE mode = 'daily';
-- Stats for a given day.
CREATE INDEX results_daily_stats_idx ON results (date, track) WHERE mode = 'daily';
