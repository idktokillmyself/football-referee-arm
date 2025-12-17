#!/bin/bash

echo "🔧 Применяем миграцию: добавление user_id в matches..."

docker exec -it referee-postgres psql -U referee_user -d referee_db -c "
ALTER TABLE matches DROP CONSTRAINT IF EXISTS fk_matches_user;
ALTER TABLE matches ADD COLUMN IF NOT EXISTS user_id INTEGER;
UPDATE matches SET user_id = 14 WHERE user_id IS NULL;
ALTER TABLE matches ALTER COLUMN user_id SET NOT NULL;
ALTER TABLE matches ADD CONSTRAINT fk_matches_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;
CREATE INDEX idx_matches_user_id ON matches(user_id);
SELECT '✅ Колонка user_id успешно добавлена в matches' as result;
"

if [ $? -eq 0 ]; then
    echo "✅ Миграция успешно применена!"
    echo ""
    echo "📋 Что было сделано:"
    echo "   1. Добавлена колонка user_id в таблицу matches"
    echo "   2. Существующие матчи назначены пользователю test123 (ID: 14)"
    echo "   3. Добавлен внешний ключ и индекс"
    echo ""
    echo "🚀 Теперь каждый пользователь видит только свои матчи!"
else
    echo "❌ Ошибка при применении миграции"
fi
