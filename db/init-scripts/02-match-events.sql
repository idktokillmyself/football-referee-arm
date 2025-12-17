-- Таблица событий матча
CREATE TABLE IF NOT EXISTS match_events (
    id SERIAL PRIMARY KEY,
    match_id INT REFERENCES matches(id) ON DELETE CASCADE,
    event_type VARCHAR(20) NOT NULL, -- goal, yellow_card, red_card, substitution, penalty, etc.
    minute INT NOT NULL,
    team_id INT REFERENCES teams(id),
    player_name VARCHAR(100),
    player_number INT,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Индексы для быстрого поиска
CREATE INDEX idx_match_events_match_id ON match_events(match_id);
CREATE INDEX idx_match_events_event_type ON match_events(event_type);

-- Таблица таймера матча
CREATE TABLE IF NOT EXISTS match_timers (
    id SERIAL PRIMARY KEY,
    match_id INT UNIQUE REFERENCES matches(id) ON DELETE CASCADE,
    is_running BOOLEAN DEFAULT FALSE,
    start_time TIMESTAMP,
    pause_time TIMESTAMP,
    elapsed_seconds INT DEFAULT 0,
    current_minute INT DEFAULT 0,
    half INT DEFAULT 1, -- 1 или 2
    added_time INT DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
