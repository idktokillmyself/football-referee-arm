-- Создаем таблицу для отслеживания карточек игроков
CREATE TABLE IF NOT EXISTS player_cards (
    id SERIAL PRIMARY KEY,
    match_id INT REFERENCES matches(id) ON DELETE CASCADE,
    team_id INT REFERENCES teams(id),
    player_name VARCHAR(100),
    player_number INT,
    yellow_cards INT DEFAULT 0,
    red_cards INT DEFAULT 0,
    UNIQUE(match_id, team_id, player_name, player_number)
);

-- Функция для проверки второй желтой карточки
CREATE OR REPLACE FUNCTION check_second_yellow_card()
RETURNS TRIGGER AS $$
BEGIN
    -- Если это желтая карточка
    IF NEW.event_type = 'yellow_card' THEN
        -- Проверяем, есть ли уже желтая карточка у этого игрока
        INSERT INTO player_cards (match_id, team_id, player_name, player_number, yellow_cards)
        VALUES (NEW.match_id, NEW.team_id, NEW.player_name, NEW.player_number, 1)
        ON CONFLICT (match_id, team_id, player_name, player_number) 
        DO UPDATE SET yellow_cards = player_cards.yellow_cards + 1
        RETURNING yellow_cards INTO NEW.description;
        
        -- Если это вторая желтая карточка
        IF NEW.description::int >= 2 THEN
            -- Автоматически добавляем красную карточку
            INSERT INTO match_events (match_id, event_type, minute, team_id, player_name, player_number, description)
            VALUES (NEW.match_id, 'red_card', NEW.minute, NEW.team_id, NEW.player_name, NEW.player_number, 
                   'Вторая желтая карточка → красная');
            
            -- Обновляем статистику красных карточек
            UPDATE matches 
            SET red_cards_home = red_cards_home + CASE 
                WHEN (SELECT home_team_id = NEW.team_id FROM matches WHERE id = NEW.match_id) THEN 1 
                ELSE 0 
            END,
            red_cards_away = red_cards_away + CASE 
                WHEN (SELECT away_team_id = NEW.team_id FROM matches WHERE id = NEW.match_id) THEN 1 
                ELSE 0 
            END
            WHERE id = NEW.match_id;
        END IF;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Триггер для автоматической проверки второй желтой
DROP TRIGGER IF EXISTS check_yellow_cards ON match_events;
CREATE TRIGGER check_yellow_cards
AFTER INSERT ON match_events
FOR EACH ROW
EXECUTE FUNCTION check_second_yellow_card();
