-- Удаляем старые тестовые матчи
DELETE FROM matches WHERE id > 0;

-- Создаём матчи с разными статусами
INSERT INTO matches (
    id, tournament_id, home_team_id, away_team_id, 
    match_date, venue, main_referee_id, status, 
    home_score, away_score,
    yellow_cards_home, yellow_cards_away, red_cards_home, red_cards_away,
    corners_home, corners_away, fouls_home, fouls_away
) VALUES
-- Завершённый матч
(1, 1, 1, 2, 
 NOW() - INTERVAL '2 days', 'Газпром Арена', 1, 'finished', 
 2, 1,
 2, 1, 0, 1, 5, 3, 12, 15),

-- Запланированный матч
(2, 1, 3, 4, 
 NOW() + INTERVAL '3 hours', 'ВЭБ Арена', 1, 'scheduled', 
 0, 0,
 0, 0, 0, 0, 0, 0, 0, 0),

-- Идущий матч
(3, 1, 2, 3, 
 NOW() - INTERVAL '45 minutes', 'Лужники', 1, 'in_progress', 
 1, 1,
 1, 2, 0, 0, 4, 2, 8, 10),

-- Запланированный матч
(4, 1, 4, 1, 
 NOW() + INTERVAL '1 day', 'Санкт-Петербург', 1, 'scheduled', 
 0, 0,
 0, 0, 0, 0, 0, 0, 0, 0),

-- Завершённый матч
(5, 1, 2, 4, 
 NOW() - INTERVAL '1 day', 'Центральный стадион', 1, 'finished', 
 3, 0,
 1, 3, 1, 0, 6, 1, 14, 9);

-- Сбрасываем последовательность
SELECT setval('matches_id_seq', (SELECT MAX(id) FROM matches));
