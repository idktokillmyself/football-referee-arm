-- Удаляем старые тестовые матчи
DELETE FROM matches WHERE id > 0;

-- Создаём матчи с разными статусами
INSERT INTO matches (id, tournament_id, home_team_id, away_team_id, match_date, venue, main_referee_id, status, home_score, away_score) VALUES
(1, 1, 1, 2, NOW() - INTERVAL '2 days', 'Газпром Арена', 1, 'finished', 2, 1),
(2, 1, 3, 4, NOW() + INTERVAL '3 hours', 'ВЭБ Арена', 1, 'scheduled', 0, 0),
(3, 1, 2, 3, NOW() - INTERVAL '45 minutes', 'Лужники', 1, 'in_progress', 1, 1),
(4, 1, 4, 1, NOW() + INTERVAL '1 day', 'Санкт-Петербург', 1, 'scheduled', 0, 0),
(5, 1, 2, 4, NOW() - INTERVAL '1 day', 'Центральный стадион', 1, 'finished', 3, 0);

-- Добавляем статистику для идущего матча
UPDATE matches SET 
  yellow_cards_home = 2,
  yellow_cards_away = 1,
  red_cards_away = 1,
  corners_home = 5,
  corners_away = 3,
  fouls_home = 12,
  fouls_away = 15
WHERE id = 3;

-- Сбрасываем последовательность
SELECT setval('matches_id_seq', (SELECT MAX(id) FROM matches));
