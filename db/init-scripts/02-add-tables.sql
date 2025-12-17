-- Таблица событий матча (убедимся что player_name существует)
CREATE TABLE match_events (
    id SERIAL PRIMARY KEY,
    match_id INT REFERENCES matches(id) ON DELETE CASCADE,
    event_type VARCHAR(20) NOT NULL,
    minute INT NOT NULL,
    team_id INT REFERENCES teams(id),
    player_name VARCHAR(100),
    player_number INT,
    description TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица таймера матча
CREATE TABLE match_timers (
    id SERIAL PRIMARY KEY,
    match_id INT UNIQUE REFERENCES matches(id) ON DELETE CASCADE,
    is_running BOOLEAN DEFAULT FALSE,
    start_time TIMESTAMP,
    pause_time TIMESTAMP,
    elapsed_seconds INT DEFAULT 0,
    current_minute INT DEFAULT 0,
    half INT DEFAULT 1,
    added_time INT DEFAULT 0,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Создаем таймеры для матчей
INSERT INTO match_timers (match_id) VALUES (1), (2), (3)
ON CONFLICT (match_id) DO NOTHING;

-- Тестовые события для демонстрации
INSERT INTO match_events (match_id, event_type, minute, team_id, player_name, player_number) VALUES
(1, 'goal', 23, 1, 'Дзюба', 22),
(1, 'yellow_card', 45, 2, 'Промес', 10),
(1, 'corner', 67, 1, NULL, NULL),
(3, 'goal', 15, 2, 'Соболев', 7),
(3, 'goal', 30, 3, 'Чалов', 8),
(3, 'foul', 55, 3, 'Обляков', 10),
(3, 'substitution', 60, 2, 'Промес', 10);
