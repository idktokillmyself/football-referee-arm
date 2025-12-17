-- Удаляем таблицу users если она существует
DROP TABLE IF EXISTS users CASCADE;

-- Создаем таблицу users заново с правильной структурой
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'referee',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Удаляем таблицу audit_logs если она существует
DROP TABLE IF EXISTS audit_logs CASCADE;

-- Создаем таблицу audit_logs
CREATE TABLE audit_logs (
    id SERIAL PRIMARY KEY,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id VARCHAR(100) NOT NULL,
    description TEXT,
    username VARCHAR(50) NOT NULL,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Вставляем тестовых пользователей
INSERT INTO users (username, password, full_name, role) VALUES
('test123', '123456', 'Тестовый Судья', 'referee'),
('morozov', 'roman123', 'Морозов Роман', 'referee'),
('assistant1', 'pass123', 'Петров Иван', 'assistant'),
('admin', 'admin123', 'Администратор Системы', 'admin');

-- Вставляем тестовые логи аудита
INSERT INTO audit_logs (action, resource_type, resource_id, description, username, timestamp) VALUES
('login', 'user', '1', 'Вход в систему', 'test123', NOW() - INTERVAL '5 minutes'),
('create', 'match', '1', 'Создан новый матч', 'test123', NOW() - INTERVAL '10 minutes'),
('add_event', 'match', '1', 'Добавлено событие: goal', 'test123', NOW() - INTERVAL '15 minutes'),
('register', 'user', '2', 'Зарегистрирован новый пользователь', 'morozov', NOW() - INTERVAL '20 minutes');

-- Выводим результат
SELECT 'Таблицы созданы успешно!' as status;
SELECT COUNT(*) as users_count FROM users;
SELECT COUNT(*) as audit_logs_count FROM audit_logs;
