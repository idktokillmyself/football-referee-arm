-- Удаляем существующие таблицы (если есть)
DROP TABLE IF EXISTS match_events CASCADE;
DROP TABLE IF EXISTS match_timers CASCADE;
DROP TABLE IF EXISTS matches CASCADE;
DROP TABLE IF EXISTS teams CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- Таблица пользователей
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    full_name VARCHAR(100),
    role VARCHAR(20) NOT NULL DEFAULT 'referee',
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_login TIMESTAMP
);

-- Таблица команд
CREATE TABLE teams (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    short_name VARCHAR(10),
    country VARCHAR(50),
    coach_name VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица матчей
CREATE TABLE matches (
    id SERIAL PRIMARY KEY,
    home_team_id INT REFERENCES teams(id),
    away_team_id INT REFERENCES teams(id),
    match_date TIMESTAMP NOT NULL,
    venue VARCHAR(100),
    status VARCHAR(20) DEFAULT 'scheduled',
    home_score INT DEFAULT 0,
    away_score INT DEFAULT 0,
    yellow_cards_home INT DEFAULT 0,
    yellow_cards_away INT DEFAULT 0,
    red_cards_home INT DEFAULT 0,
    red_cards_away INT DEFAULT 0,
    substitutions_home INT DEFAULT 0,
    substitutions_away INT DEFAULT 0,
    corners_home INT DEFAULT 0,
    corners_away INT DEFAULT 0,
    fouls_home INT DEFAULT 0,
    fouls_away INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Тестовый пользователь
INSERT INTO users (username, email, password_hash, full_name, role) VALUES
('test123', 'test@football.local', '$2b$10$N9qo8uLOickgx2ZMRZoMy.MrYV7xJ9c.7YV7bJcKz6q3w5Z6Y8ZQW', 'Тестовый Судья', 'referee');

-- Тестовые команды
INSERT INTO teams (id, name, short_name, country) VALUES
(1, 'Зенит', 'ZEN', 'Россия'),
(2, 'Спартак', 'SPA', 'Россия'),
(3, 'ЦСКА', 'CSKA', 'Россия'),
(4, 'Локомотив', 'LOK', 'Россия');

-- Тестовые матчи
INSERT INTO matches (id, home_team_id, away_team_id, match_date, venue, status, home_score, away_score) VALUES
(1, 1, 2, NOW() - INTERVAL '2 days', 'Газпром Арена', 'finished', 2, 1),
(2, 3, 4, NOW() + INTERVAL '3 hours', 'ВЭБ Арена', 'scheduled', 0, 0),
(3, 2, 3, NOW() - INTERVAL '45 minutes', 'Лужники', 'in_progress', 1, 1);
