-- 1. Добавляем колонку user_id в таблицу matches
ALTER TABLE matches ADD COLUMN IF NOT EXISTS user_id INTEGER;

-- 2. Присваиваем существующие матчи пользователю с ID 1 (админ)
UPDATE matches SET user_id = 1 WHERE user_id IS NULL;

-- 3. Делаем колонку обязательной
ALTER TABLE matches ALTER COLUMN user_id SET NOT NULL;

-- 4. Добавляем внешний ключ
ALTER TABLE matches ADD CONSTRAINT fk_matches_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

-- 5. Добавляем индекс для быстрого поиска
CREATE INDEX idx_matches_user_id ON matches(user_id);

SELECT '✅ Колонка user_id успешно добавлена в matches' as result;
