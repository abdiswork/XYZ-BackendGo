CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username_active
    ON users (lower(username)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS teams (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    logo_url TEXT,
    founded_year INT NOT NULL,
    headquarters_address VARCHAR(255) NOT NULL,
    city VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_teams_name_active
    ON teams (lower(name)) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS players (
    id BIGSERIAL PRIMARY KEY,
    team_id BIGINT NOT NULL REFERENCES teams (id),
    name VARCHAR(100) NOT NULL,
    height_cm INT NOT NULL CHECK (height_cm BETWEEN 100 AND 250),
    weight_kg INT NOT NULL CHECK (weight_kg BETWEEN 30 AND 200),
    position VARCHAR(20) NOT NULL CHECK (position IN ('penyerang', 'gelandang', 'bertahan', 'penjaga_gawang')),
    jersey_number INT NOT NULL CHECK (jersey_number BETWEEN 1 AND 99),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_players_team_id ON players (team_id) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_players_team_jersey_active
    ON players (team_id, jersey_number) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS matches (
    id BIGSERIAL PRIMARY KEY,
    match_date DATE NOT NULL,
    match_time TIME NOT NULL,
    home_team_id BIGINT NOT NULL REFERENCES teams (id),
    away_team_id BIGINT NOT NULL REFERENCES teams (id),
    status VARCHAR(20) NOT NULL DEFAULT 'scheduled' CHECK (status IN ('scheduled', 'completed')),
    home_score INT NOT NULL DEFAULT 0 CHECK (home_score >= 0),
    away_score INT NOT NULL DEFAULT 0 CHECK (away_score >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_matches_distinct_teams CHECK (home_team_id <> away_team_id)
);

CREATE INDEX IF NOT EXISTS idx_matches_schedule ON matches (match_date, match_time, id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_matches_home_team ON matches (home_team_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_matches_away_team ON matches (away_team_id) WHERE deleted_at IS NULL;

CREATE TABLE IF NOT EXISTS goals (
    id BIGSERIAL PRIMARY KEY,
    match_id BIGINT NOT NULL REFERENCES matches (id),
    player_id BIGINT NOT NULL REFERENCES players (id),
    team_id BIGINT NOT NULL REFERENCES teams (id),
    minute INT NOT NULL CHECK (minute BETWEEN 1 AND 130),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_goals_match_id ON goals (match_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_goals_player_id ON goals (player_id) WHERE deleted_at IS NULL;
