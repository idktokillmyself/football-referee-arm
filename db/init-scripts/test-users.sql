-- Простые пароли для демо
TRUNCATE TABLE users CASCADE;

INSERT INTO users (username, password, full_name, role) VALUES
('test123', '123456', 'Тестовый Судья', 'referee'),
('morozov', 'roman123', 'Морозов Роман', 'referee'),
('assistant1', 'pass123', 'Петров Иван', 'assistant'),
('admin', 'admin123', 'Администратор Системы', 'admin');

SELECT 'Пользователи созданы с простыми паролями (для демо)' as status;
SELECT id, username, password FROM users;
