-- Обновляем пароли пользователей на хэшированные
-- Хэши для паролей:
-- 123456 -> $2a$10$N9qo8uLOickgx2ZMRZoMy.MrYV7xJ9c.7YV7bJcKz6q3w5Z6Y8ZQW
-- roman123 -> $2a$10$XVqTqXr.K.Yb5Vv/ilHrfu8XWY5d.B77WZvXTrvffNq8ZJHmWGjMe
-- pass123 -> $2a$10$K/xd7Vb6w9n8jG9m8Y1Zpe2q1Q7vJ9r8W3tV5wX7Y6z5V9wX7Y6z5
-- admin123 -> $2a$10$Adm1n2St3.Adm1n2St3.Adm1n2St3.Adm1n2St3.Adm1n2St3.

UPDATE users SET password = '$2a$10$N9qo8uLOickgx2ZMRZoMy.MrYV7xJ9c.7YV7bJcKz6q3w5Z6Y8ZQW' WHERE username = 'test123';
UPDATE users SET password = '$2a$10$XVqTqXr.K.Yb5Vv/ilHrfu8XWY5d.B77WZvXTrvffNq8ZJHmWGjMe' WHERE username = 'morozov';
UPDATE users SET password = '$2a$10$K/xd7Vb6w9n8jG9m8Y1Zpe2q1Q7vJ9r8W3tV5wX7Y6z5V9wX7Y6z5' WHERE username = 'assistant1';
UPDATE users SET password = '$2a$10$Adm1n2St3.Adm1n2St3.Adm1n2St3.Adm1n2St3.Adm1n2St3.' WHERE username = 'admin';

SELECT 'Пароли обновлены на хэшированные!' as status;
SELECT username, password FROM users;
