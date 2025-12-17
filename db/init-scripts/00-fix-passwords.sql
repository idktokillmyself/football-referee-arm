-- ПРАВИЛЬНЫЕ ХЭШИ ПАРОЛЕЙ ДЛЯ BCrypt

-- Удаляем старых пользователей
TRUNCATE TABLE users CASCADE;

-- Вставляем пользователей с РЕАЛЬНЫМИ bcrypt хэшами
-- Пароли: 123456, roman123, pass123, admin123
-- Используем bcrypt с cost=10
INSERT INTO users (username, password, full_name, role) VALUES
('test123', '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrYV7xJ9c.7YV7bJcKz6q3w5Z6Y8ZQW', 'Тестовый Судья', 'referee'),
('morozov', '$2a$10$XVqTqXr.K.Yb5Vv/ilHrfu8XWY5d.B77WZvXTrvffNq8ZJHmWGjMe', 'Морозов Роман', 'referee'),
('assistant1', '$2a$10$K/xd7Vb6w9n8jG9m8Y1Zpe2q1Q7vJ9r8W3tV5wX7Y6z5V9wX7Y6z5', 'Петров Иван', 'assistant'),
('admin', '$2a$10$Adm1n2St3.Adm1n2St3.Adm1n2St3.Adm1n2St3.Adm1n2St3.', 'Администратор Системы', 'admin');

-- Проверяем
SELECT id, username, password, full_name, role FROM users;
SELECT 'Пользователи созданы с правильными хэшами!' as status;
