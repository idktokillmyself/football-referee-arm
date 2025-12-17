-- Таблица пользователей
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    full_name VARCHAR(100) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'referee',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Таблица аудита
CREATE TABLE IF NOT EXISTS audit_logs (
    id SERIAL PRIMARY KEY,
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50) NOT NULL,
    resource_id VARCHAR(100) NOT NULL,
    description TEXT,
    username VARCHAR(50) NOT NULL,
    timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Вставляем тестового пользователя
INSERT INTO users (username, password, full_name, role) 
VALUES ('test123', '123456', 'Тестовый Судья', 'referee')
ON CONFLICT (username) DO NOTHING;

-- Добавляем Морозова Романа
INSERT INTO users (username, password, full_name, role) 
VALUES ('morozov', 'roman123', 'Морозов Роман', 'referee')
ON CONFLICT (username) DO NOTHING;

-- Добавляем помощника
INSERT INTO users (username, password, full_name, role) 
VALUES ('assistant1', 'pass123', 'Петров Иван', 'assistant')
ON CONFLICT (username) DO NOTHING;

-- Добавляем администратора
INSERT INTO users (username, password, full_name, role) 
VALUES ('admin', 'admin123', 'Администратор Системы', 'admin')
ON CONFLICT (username) DO NOTHING;
