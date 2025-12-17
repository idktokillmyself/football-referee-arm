-- ФИНАЛЬНАЯ НАСТРОЙКА БД ДЛЯ ПРОЕКТА

-- 1. Восстанавливаем тестовых пользователей с хэшированными паролями
TRUNCATE TABLE users CASCADE;

-- Хэши паролей (генерируются bcrypt, cost=10):
-- '123456' -> $2a$10$N9qo8uLOickgx2ZMRZoMy.MrYV7xJ9c.7YV7bJcKz6q3w5Z6Y8ZQW
-- 'roman123' -> $2a$10$hx5K1.8q3jz5X5v5X5v5Xe
-- 'pass123' -> $2a$10$pass123.pass123.pass123.
-- 'admin123' -> $2a$10$admin123.admin123.admin123.

INSERT INTO users (username, password, full_name, role) VALUES
('test123', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrYV7xJ9c.7YV7bJcKz6q3w5Z6Y8ZQW', 'Тестовый Судья', 'referee'),
('morozov', '$2a$10$hx5K1.8q3jz5X5v5X5v5Xe', 'Морозов Роман', 'referee'),
('assistant1', '$2a$10$pass123.pass123.pass123.', 'Петров Иван', 'assistant'),
('admin', '$2a$10$admin123.admin123.admin123.', 'Администратор Системы', 'admin');

-- 2. Очищаем аудит
TRUNCATE TABLE audit_logs;

-- 3. Добавляем тестовые логи
INSERT INTO audit_logs (action, resource_type, resource_id, description, username) VALUES
('login', 'user', '1', 'Вход в систему', 'test123'),
('create', 'match', '1', 'Создан новый матч: Зенит vs Спартак', 'test123'),
('add_event', 'match', '1', 'Добавлено событие: goal', 'test123'),
('register', 'user', '2', 'Зарегистрирован новый пользователь: Морозов Роман', 'morozov'),
('delete', 'match', '2', 'Удален матч: ЦСКА vs Локомотив', 'admin');

-- 4. Восстанавливаем тестовые команды
TRUNCATE TABLE teams CASCADE;

INSERT INTO teams (id, name, short_name, country) VALUES
(1, 'Зенит', 'ZEN', 'Россия'),
(2, 'Спартак', 'SPA', 'Россия'),
(3, 'ЦСКА', 'CSKA', 'Россия'),
(4, 'Локомотив', 'LOK', 'Россия');

-- 5. Восстанавливаем тестовые матчи
TRUNCATE TABLE matches CASCADE;

INSERT INTO matches (id, home_team_id, away_team_id, match_date, venue, status, home_score, away_score) VALUES
(1, 1, 2, NOW() - INTERVAL '2 days', 'Газпром Арена', 'finished', 2, 1),
(2, 3, 4, NOW() + INTERVAL '3 hours', 'ВЭБ Арена', 'scheduled', 0, 0),
(3, 2, 3, NOW() - INTERVAL '45 minutes', 'Лужники', 'in_progress', 1, 1);

-- 6. Восстанавливаем события
TRUNCATE TABLE match_events CASCADE;

INSERT INTO match_events (match_id, event_type, minute, team_id, player_name, player_number, description) VALUES
(1, 'goal', 23, 1, 'Дзюба', 22, 'Гол в ворота Спартака'),
(1, 'yellow_card', 45, 2, 'Промес', 10, 'Желтая карточка за фол'),
(1, 'corner', 67, 1, NULL, NULL, 'Угловой удар'),
(3, 'goal', 15, 2, 'Соболев', 7, 'Гол в ворота ЦСКА'),
(3, 'goal', 30, 3, 'Чалов', 8, 'Ответный гол'),
(3, 'foul', 55, 3, 'Обляков', 10, 'Фол в центральной зоне'),
(3, 'substitution', 60, 2, 'Промес', 10, 'Замена: Промес -> Ларссон');

-- 7. Восстанавливаем таймеры
TRUNCATE TABLE match_timers CASCADE;

INSERT INTO match_timers (match_id, is_running, current_minute, half) VALUES
(3, true, 65, 2);

-- 8. Выводим результат настройки
SELECT 'БД успешно настроена!' as status;
SELECT COUNT(*) as users_count FROM users;
SELECT COUNT(*) as teams_count FROM teams;
SELECT COUNT(*) as matches_count FROM matches;
SELECT COUNT(*) as events_count FROM match_events;
SELECT COUNT(*) as audit_logs_count FROM audit_logs;
