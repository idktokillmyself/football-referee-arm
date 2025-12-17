-- Таблица для расширенной статистики
CREATE TABLE IF NOT EXISTS match_advanced_stats (
    id SERIAL PRIMARY KEY,
    match_id INTEGER REFERENCES matches(id) ON DELETE CASCADE,
    team_id INTEGER REFERENCES teams(id),
    possession INTEGER DEFAULT 50,
    shots INTEGER DEFAULT 0,
    shots_on_target INTEGER DEFAULT 0,
    passes INTEGER DEFAULT 0,
    passes_completed INTEGER DEFAULT 0,
    tackles INTEGER DEFAULT 0,
    interceptions INTEGER DEFAULT 0,
    saves INTEGER DEFAULT 0,
    offsides INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(match_id, team_id)
);

-- Таблица аудита
CREATE TABLE IF NOT EXISTS audit_logs (
    id SERIAL PRIMARY KEY,
    user_id INTEGER,
    username VARCHAR(100),
    action VARCHAR(50) NOT NULL,
    resource_id VARCHAR(100),
    resource_type VARCHAR(50),
    description TEXT,
    old_data JSONB,
    new_data JSONB,
    ip_address VARCHAR(45),
    user_agent TEXT,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Индексы для быстрого поиска по аудиту
CREATE INDEX idx_audit_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_action ON audit_logs(action);
CREATE INDEX idx_audit_timestamp ON audit_logs(timestamp DESC);
CREATE INDEX idx_audit_resource ON audit_logs(resource_type, resource_id);

-- Триггер для обновления updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_match_advanced_stats_updated_at 
    BEFORE UPDATE ON match_advanced_stats
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Вставка тестовых данных для расширенной статистики (для уже существующих матчей)
INSERT INTO match_advanced_stats (match_id, team_id, possession, shots, shots_on_target, passes, passes_completed)
SELECT 
    m.id as match_id,
    m.home_team_id as team_id,
    55 as possession,
    15 as shots,
    7 as shots_on_target,
    450 as passes,
    380 as passes_completed
FROM matches m
WHERE m.status = 'finished' AND m.id NOT IN (
    SELECT match_id FROM match_advanced_stats WHERE team_id = m.home_team_id
)
ON CONFLICT DO NOTHING;

INSERT INTO match_advanced_stats (match_id, team_id, possession, shots, shots_on_target, passes, passes_completed)
SELECT 
    m.id as match_id,
    m.away_team_id as team_id,
    45 as possession,
    10 as shots,
    4 as shots_on_target,
    380 as passes,
    320 as passes_completed
FROM matches m
WHERE m.status = 'finished' AND m.id NOT IN (
    SELECT match_id FROM match_advanced_stats WHERE team_id = m.away_team_id
)
ON CONFLICT DO NOTHING;

-- Примеры записей аудита
INSERT INTO audit_logs (user_id, username, action, resource_id, resource_type, description)
VALUES 
    (1, 'test123', 'login', '1', 'user', 'Тестовый вход в систему'),
    (1, 'test123', 'match_create', '1', 'match', 'Создан тестовый матч')
ON CONFLICT DO NOTHING;
