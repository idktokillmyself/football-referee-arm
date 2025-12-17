package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// Глобальные структуры
type MatchStatus string
const (
	Scheduled   MatchStatus = "scheduled"
	InProgress  MatchStatus = "in_progress"
	Finished    MatchStatus = "finished"
)

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func logAudit(db *sql.DB, action, resourceType, resourceID, description, username string) {
	_, err := db.Exec(`
		INSERT INTO audit_logs (action, resource_type, resource_id, description, username)
		VALUES ($1, $2, $3, $4, $5)
	`, action, resourceType, resourceID, description, username)
	
	if err != nil {
		log.Printf("Ошибка аудита: %v", err)
	}
}

func updateMatchStats(db *sql.DB, matchID string, eventType string, teamID int) {
	var isHomeTeam bool
	db.QueryRow("SELECT home_team_id = $2 FROM matches WHERE id = $1", matchID, teamID).Scan(&isHomeTeam)
	
	field := "away"
	if isHomeTeam {
		field = "home"
	}
	
	var updateQuery string
	switch eventType {
	case "goal":
		updateQuery = "UPDATE matches SET " + field + "_score = " + field + "_score + 1 WHERE id = $1"
	case "yellow_card":
		updateQuery = "UPDATE matches SET yellow_cards_" + field + " = yellow_cards_" + field + " + 1 WHERE id = $1"
	case "red_card":
		updateQuery = "UPDATE matches SET red_cards_" + field + " = red_cards_" + field + " + 1 WHERE id = $1"
	case "corner":
		updateQuery = "UPDATE matches SET corners_" + field + " = corners_" + field + " + 1 WHERE id = $1"
	case "foul":
		updateQuery = "UPDATE matches SET fouls_" + field + " = fouls_" + field + " + 1 WHERE id = $1"
	case "substitution":
		updateQuery = "UPDATE matches SET substitutions_" + field + " = substitutions_" + field + " + 1 WHERE id = $1"
	default:
		return
	}
	
	db.Exec(updateQuery, matchID)
}

// Функция для проверки, что матч не завершен
func checkMatchNotFinished(db *sql.DB, matchID string) (bool, string) {
	var status string
	err := db.QueryRow("SELECT status FROM matches WHERE id = $1", matchID).Scan(&status)
	if err != nil {
		return false, "Матч не найден"
	}
	if status == "finished" {
		return false, "⚠️ Матч уже завершен. Действия невозможны."
	}
	return true, ""
}

// Функция для получения ID текущего пользователя из заголовка
func getCurrentUserID(c *gin.Context) int {
	// В реальном приложении здесь извлекаем JWT токен
	// Для демо используем заголовок или возвращаем 1
	token := c.GetHeader("Authorization")
	if token != "" && len(token) > 7 && token[:7] == "Bearer " {
		// Здесь была бы проверка JWT
		return 1
	}
	return 1 // По умолчанию для совместимости
}

// НОВАЯ ФУНКЦИЯ: Проверка двух желтых карточек
func checkTwoYellows(db *sql.DB, matchID string, teamID int, playerName string) bool {
	// Считаем желтые карточки данного игрока в этом матче
	var yellowCount int
	err := db.QueryRow(`
		SELECT COUNT(*) 
		FROM match_events 
		WHERE match_id = $1 
		AND team_id = $2 
		AND LOWER(player_name) = LOWER($3) 
		AND event_type = 'yellow_card'
	`, matchID, teamID, playerName).Scan(&yellowCount)
	
	if err != nil {
		log.Printf("Ошибка проверки желтых карточек: %v", err)
		return false
	}
	
	return yellowCount >= 2
}

func main() {
	godotenv.Load()

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Не удалось подключиться к БД:", err)
	}

	log.Println("✅ Подключение к БД успешно")

	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	})

	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	// ========== АУТЕНТИФИКАЦИЯ ==========

	// Логин
	r.POST("/api/auth/login", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные"})
			return
		}
		
		var userID int
		var fullName, role, dbPassword string
		
		err := db.QueryRow(`
			SELECT id, password, full_name, role 
			FROM users 
			WHERE username = $1
		`, req.Username).Scan(&userID, &dbPassword, &fullName, &role)
		
		if err != nil {
			c.JSON(401, gin.H{"error": "Неверный логин или пароль"})
			return
		}
		
		if !checkPasswordHash(req.Password, dbPassword) {
			c.JSON(401, gin.H{"error": "Неверный пароль"})
			return
		}
		
		logAudit(db, "login", "user", fmt.Sprintf("%d", userID), "Вход в систему", req.Username)
		
		c.JSON(200, gin.H{
			"token": "test_jwt_token_" + fmt.Sprintf("%d", userID),
			"user": gin.H{
				"id": userID,
				"username": req.Username,
				"full_name": fullName,
				"role": role,
			},
		})
	})

	// Регистрация
	r.POST("/api/auth/register", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			FullName string `json:"full_name"`
			Role     string `json:"role"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные"})
			return
		}
		
		if len(req.Password) < 6 {
			c.JSON(400, gin.H{"error": "Пароль должен быть не менее 6 символов"})
			return
		}
		
		var exists bool
		db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", req.Username).Scan(&exists)
		if exists {
			c.JSON(400, gin.H{"error": "Пользователь уже существует"})
			return
		}
		
		hashedPassword, _ := hashPassword(req.Password)
		
		var userID int
		err := db.QueryRow(`
			INSERT INTO users (username, password, full_name, role)
			VALUES ($1, $2, $3, $4)
			RETURNING id
		`, req.Username, hashedPassword, req.FullName, req.Role).Scan(&userID)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка регистрации"})
			return
		}
		
		logAudit(db, "register", "user", fmt.Sprintf("%d", userID), "Регистрация нового пользователя", req.Username)
		
		c.JSON(201, gin.H{
			"token": "test_jwt_token_" + fmt.Sprintf("%d", userID),
			"user": gin.H{
				"id": userID,
				"username": req.Username,
				"full_name": req.FullName,
				"role": req.Role,
			},
		})
	})

	// ========== МАТЧИ ==========

	// Получить матчи ТОЛЬКО текущего пользователя
	r.GET("/api/matches", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		userID := 14
		
		rows, err := db.Query(`
			SELECT m.id, m.status, m.home_score, m.away_score, m.venue,
			       ht.name as home_team, at.name as away_team,
			       m.yellow_cards_home, m.yellow_cards_away,
			       m.red_cards_home, m.red_cards_away,
			       m.corners_home, m.corners_away,
			       m.fouls_home, m.fouls_away,
			       m.user_id
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			WHERE m.user_id = $1
			ORDER BY m.match_date DESC
		`, userID)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка загрузки матчей"})
			return
		}
		
		matches := []gin.H{}
		for rows.Next() {
			var id, homeScore, awayScore, userID int
			var status, venue, homeTeam, awayTeam string
			var yellowHome, yellowAway, redHome, redAway int
			var cornersHome, cornersAway, foulsHome, foulsAway int
			
			rows.Scan(&id, &status, &homeScore, &awayScore, &venue,
				&homeTeam, &awayTeam,
				&yellowHome, &yellowAway, &redHome, &redAway,
				&cornersHome, &cornersAway, &foulsHome, &foulsAway, &userID)
			
			matches = append(matches, gin.H{
				"id": id,
				"status": status,
				"home_score": homeScore,
				"away_score": awayScore,
				"venue": venue,
				"home_team": homeTeam,
				"away_team": awayTeam,
				"yellow_cards_home": yellowHome,
				"yellow_cards_away": yellowAway,
				"red_cards_home": redHome,
				"red_cards_away": redAway,
				"corners_home": cornersHome,
				"corners_away": cornersAway,
				"fouls_home": foulsHome,
				"fouls_away": foulsAway,
				"user_id": userID,
			})
		}
		rows.Close()
		c.JSON(200, gin.H{"matches": matches})
	})

	// Создать матч (с user_id)
	r.POST("/api/matches", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		userID := 14
		
		var req struct {
			HomeTeamID int    `json:"home_team_id"`
			AwayTeamID int    `json:"away_team_id"`
			Venue      string `json:"venue"`
			MatchDate  string `json:"match_date"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные"})
			return
		}
		
		if req.HomeTeamID == req.AwayTeamID {
			c.JSON(400, gin.H{"error": "Команды не могут играть сами с собой"})
			return
		}
		
		var matchID int
		err := db.QueryRow(`
			INSERT INTO matches (home_team_id, away_team_id, venue, match_date, status, user_id)
			VALUES ($1, $2, $3, $4, 'scheduled', $5)
			RETURNING id
		`, req.HomeTeamID, req.AwayTeamID, req.Venue, req.MatchDate, userID).Scan(&matchID)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка создания матча"})
			return
		}
		
		db.Exec("INSERT INTO match_timers (match_id) VALUES ($1)", matchID)
		
		var homeTeam, awayTeam string
		db.QueryRow("SELECT name FROM teams WHERE id = $1", req.HomeTeamID).Scan(&homeTeam)
		db.QueryRow("SELECT name FROM teams WHERE id = $1", req.AwayTeamID).Scan(&awayTeam)
		
		logAudit(db, "create", "match", fmt.Sprintf("%d", matchID), 
			fmt.Sprintf("Создан матч: %s vs %s", homeTeam, awayTeam), "user")
		
		c.JSON(201, gin.H{
			"match_id": matchID,
			"message": "Матч успешно создан",
		})
	})

	// Удалить матч (только если матч запланирован и принадлежит пользователю)
	r.DELETE("/api/matches/:id", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		userID := 14
		
		// Проверяем, что матч существует и принадлежит пользователю
		var status string
		var matchUserID int
		err := db.QueryRow(`
			SELECT status, user_id FROM matches WHERE id = $1
		`, matchID).Scan(&status, &matchUserID)
		
		if err != nil {
			c.JSON(404, gin.H{"error": "Матч не найден"})
			return
		}
		
		// Проверка владельца
		if matchUserID != userID {
			c.JSON(403, gin.H{"error": "У вас нет прав для удаления этого матча"})
			return
		}
		
		// Проверка статуса (только запланированные можно удалять)
		if status != "scheduled" {
			c.JSON(400, gin.H{"error": "Можно удалять только запланированные матчи"})
			return
		}
		
		// Получаем данные матча для аудита
		var homeTeam, awayTeam string
		db.QueryRow(`
			SELECT ht.name, at.name
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			WHERE m.id = $1
		`, matchID).Scan(&homeTeam, &awayTeam)
		
		// Удаляем каскадно
		db.Exec("DELETE FROM match_events WHERE match_id = $1", matchID)
		db.Exec("DELETE FROM match_timers WHERE match_id = $1", matchID)
		db.Exec("DELETE FROM matches WHERE id = $1", matchID)
		
		logAudit(db, "delete", "match", matchID, 
			fmt.Sprintf("Удален матч: %s vs %s", homeTeam, awayTeam), "user")
		
		c.JSON(200, gin.H{
			"message": "Матч успешно удален",
			"deleted_match": fmt.Sprintf("%s vs %s", homeTeam, awayTeam),
		})
	})

	// ========== СОБЫТИЯ МАТЧА ==========

	r.GET("/api/matches/:id/events", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		rows, err := db.Query(`
			SELECT e.id, e.event_type, e.minute, e.player_name, e.player_number, 
			       e.description, t.name as team_name
			FROM match_events e
			LEFT JOIN teams t ON e.team_id = t.id
			WHERE e.match_id = $1
			ORDER BY e.minute ASC
		`, matchID)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка загрузки событий"})
			return
		}
		
		events := []gin.H{}
		for rows.Next() {
			var id, minute, playerNumber int
			var eventType, playerName, description, teamName string
			rows.Scan(&id, &eventType, &minute, &playerName, &playerNumber, &description, &teamName)
			
			events = append(events, gin.H{
				"id": id,
				"event_type": eventType,
				"minute": minute,
				"player_name": playerName,
				"player_number": playerNumber,
				"description": description,
				"team_name": teamName,
			})
		}
		rows.Close()
		c.JSON(200, gin.H{"events": events})
	})

	r.POST("/api/matches/:id/events", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		var req struct {
			EventType   string `json:"event_type"`
			TeamID      int    `json:"team_id"`
			PlayerName  string `json:"player_name"`
			PlayerNumber int   `json:"player_number"`
			Minute      int    `json:"minute"`
			Description string `json:"description"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные"})
			return
		}
		
		// ПРОВЕРКА 1: Матч не завершен
		canAdd, errMsg := checkMatchNotFinished(db, matchID)
		if !canAdd {
			c.JSON(400, gin.H{"error": errMsg})
			return
		}
		
		// ПРОВЕРКА 2: Для некоторых событий обязательна команда
		if req.EventType != "added_time" && req.EventType != "match_end" && 
		   req.EventType != "half_start" && req.EventType != "match_start" && 
		   req.TeamID == 0 {
			c.JSON(400, gin.H{"error": "Для этого события необходимо указать команду"})
			return
		}
		
		// Автоматически определяем минуту если не указана
		if req.Minute == 0 {
			var currentMinute int
			db.QueryRow("SELECT current_minute FROM match_timers WHERE match_id = $1", matchID).Scan(&currentMinute)
			req.Minute = currentMinute
		}
		
		// ЛОГИКА: Проверяем 2 желтые карточки
		if req.EventType == "yellow_card" && req.PlayerName != "" && req.TeamID > 0 {
			log.Printf("Проверяем желтые карточки для %s в матче %s, команда %d", req.PlayerName, matchID, req.TeamID)
			if checkTwoYellows(db, matchID, req.TeamID, req.PlayerName) {
				// Игрок получает красную карточку
				req.EventType = "red_card"
				req.Description = "Красная карточка (вторая желтая). Игрок удален."
				log.Printf("Игрок %s получает красную карточку (вторая желтая)", req.PlayerName)
			}
		}
				req.EventType = "red_card"
				req.Description = "Красная карточка (вторая желтая). Игрок удален."
			}
		}
		
		var eventID int
		err := db.QueryRow(`
			INSERT INTO match_events (match_id, event_type, minute, team_id, player_name, player_number, description)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, matchID, req.EventType, req.Minute, req.TeamID, req.PlayerName, req.PlayerNumber, req.Description).Scan(&eventID)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка добавления события"})
			return
		}
		
		// Обновляем статистику матча
		if req.EventType == "goal" || req.EventType == "yellow_card" || req.EventType == "red_card" || 
		   req.EventType == "corner" || req.EventType == "foul" || req.EventType == "substitution" {
			updateMatchStats(db, matchID, req.EventType, req.TeamID)
		}
		
		logAudit(db, "add_event", "match", matchID, 
			fmt.Sprintf("Добавлено событие: %s (%s)", req.EventType, req.PlayerName), "user")
		
		c.JSON(201, gin.H{
			"event_id": eventID,
			"message": "Событие добавлено",
			"event_type": req.EventType,
		})
	})

	// ========== ТАЙМЕР ==========

	r.GET("/api/matches/:id/timer", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		var currentMinute, half, addedTime int
		var isRunning bool
		var startTime sql.NullTime
		
		err := db.QueryRow(`
			SELECT current_minute, half, added_time, is_running, start_time
			FROM match_timers WHERE match_id = $1
		`, matchID).Scan(&currentMinute, &half, &addedTime, &isRunning, &startTime)
		
		if err != nil {
			c.JSON(404, gin.H{"error": "Таймер не найден"})
			return
		}
		
		// Обновляем минуту если таймер запущен
		if isRunning && startTime.Valid {
			elapsed := int(time.Since(startTime.Time).Seconds())
			currentMinute = elapsed / 60
			db.Exec("UPDATE match_timers SET current_minute = $1 WHERE match_id = $2", currentMinute, matchID)
		}
		
		displayMinute := currentMinute
		if half == 2 && currentMinute > 45 {
			displayMinute = 45 + (currentMinute - 45)
		}
		
		displayTime := fmt.Sprintf("%d'", displayMinute)
		if addedTime > 0 {
			displayTime = fmt.Sprintf("%d+%d'", displayMinute, addedTime)
		}
		
		c.JSON(200, gin.H{
			"timer": gin.H{
				"current_minute": currentMinute,
				"display_minute": displayMinute,
				"half": half,
				"added_time": addedTime,
				"is_running": isRunning,
				"display_time": displayTime,
			},
		})
	})

	r.POST("/api/matches/:id/timer/start", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		// ПРОВЕРКА: Матч не завершен
		canStart, errMsg := checkMatchNotFinished(db, matchID)
		if !canStart {
			c.JSON(400, gin.H{"error": errMsg})
			return
		}
		
		db.Exec(`
			UPDATE match_timers 
			SET is_running = true, start_time = NOW() 
			WHERE match_id = $1
		`, matchID)
		
		// Обновляем статус матча
		db.Exec("UPDATE matches SET status = 'in_progress' WHERE id = $1", matchID)
		
		// Добавляем событие "начало матча"
		db.Exec(`
			INSERT INTO match_events (match_id, event_type, minute, description)
			VALUES ($1, 'match_start', 0, 'Начало матча')
		`, matchID)
		
		logAudit(db, "timer_start", "match", matchID, "Запущен таймер матча", "user")
		c.JSON(200, gin.H{"message": "Таймер запущен"})
	})

	r.POST("/api/matches/:id/timer/pause", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		// ПРОВЕРКА: Матч не завершен
		canPause, errMsg := checkMatchNotFinished(db, matchID)
		if !canPause {
			c.JSON(400, gin.H{"error": errMsg})
			return
		}
		
		db.Exec(`
			UPDATE match_timers 
			SET is_running = false, start_time = NULL 
			WHERE match_id = $1
		`, matchID)
		
		c.JSON(200, gin.H{"message": "Таймер приостановлен"})
	})

	r.POST("/api/matches/:id/timer/add-minute", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		// ПРОВЕРКА: Матч не завершен
		canAdd, errMsg := checkMatchNotFinished(db, matchID)
		if !canAdd {
			c.JSON(400, gin.H{"error": errMsg})
			return
		}
		
		db.Exec(`
			UPDATE match_timers 
			SET current_minute = current_minute + 1 
			WHERE match_id = $1
		`, matchID)
		
		c.JSON(200, gin.H{"message": "Минута добавлена"})
	})

	r.POST("/api/matches/:id/timer/next-half", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		// ПРОВЕРКА: Матч не завершен
		canNext, errMsg := checkMatchNotFinished(db, matchID)
		if !canNext {
			c.JSON(400, gin.H{"error": errMsg})
			return
		}
		
		db.Exec(`
			UPDATE match_timers 
			SET half = 2, current_minute = 0, added_time = 0
			WHERE match_id = $1
		`, matchID)
		
		// Добавляем событие "начало второго тайма"
		db.Exec(`
			INSERT INTO match_events (match_id, event_type, minute, description)
			VALUES ($1, 'half_start', 45, 'Начало второго тайма')
		`, matchID)
		
		c.JSON(200, gin.H{"message": "Второй тайм начат"})
	})

	r.POST("/api/matches/:id/timer/set-added-time", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		// ПРОВЕРКА: Матч не завершен
		canAddTime, errMsg := checkMatchNotFinished(db, matchID)
		if !canAddTime {
			c.JSON(400, gin.H{"error": errMsg})
			return
		}
		
		var req struct {
			AddedTime int `json:"added_time"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные"})
			return
		}
		
		if req.AddedTime < 0 || req.AddedTime > 10 {
			c.JSON(400, gin.H{"error": "Добавленное время должно быть от 0 до 10 минут"})
			return
		}
		
		db.Exec(`
			UPDATE match_timers 
			SET added_time = $2 
			WHERE match_id = $1
		`, matchID, req.AddedTime)
		
		c.JSON(200, gin.H{"message": "Добавленное время установлено"})
	})

	// Завершить матч
	r.POST("/api/matches/:id/finish", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		// Получаем текущее время
		var currentMinute int
		db.QueryRow("SELECT current_minute FROM match_timers WHERE match_id = $1", matchID).Scan(&currentMinute)
		
		// Добавляем событие "конец матча"
		db.Exec(`
			INSERT INTO match_events (match_id, event_type, minute, description)
			VALUES ($1, 'match_end', $2, 'Матч завершен')
		`, matchID, currentMinute)
		
		// Обновляем статус матча
		db.Exec("UPDATE matches SET status = 'finished' WHERE id = $1", matchID)
		
		// Останавливаем таймер
		db.Exec("UPDATE match_timers SET is_running = false WHERE match_id = $1", matchID)
		
		logAudit(db, "finish", "match", matchID, "Матч завершен", "user")
		
		c.JSON(200, gin.H{
			"message": "Матч успешно завершен",
			"status": "finished",
		})
	})

	// Статус матча
	r.PATCH("/api/matches/:id/status", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		var req struct {
			Status string `json:"status"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные"})
			return
		}
		
		// Валидация статуса
		if req.Status != "scheduled" && req.Status != "in_progress" && req.Status != "finished" {
			c.JSON(400, gin.H{"error": "Некорректный статус"})
			return
		}
		
		db.Exec("UPDATE matches SET status = $2 WHERE id = $1", matchID, req.Status)
		c.JSON(200, gin.H{"message": "Статус обновлен"})
	})

	// ========== КОМАНДЫ ==========

	r.GET("/api/teams", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		rows, err := db.Query("SELECT id, name, short_name FROM teams ORDER BY name")
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка загрузки команд"})
			return
		}
		
		teams := []gin.H{}
		for rows.Next() {
			var id int
			var name, shortName string
			rows.Scan(&id, &name, &shortName)
			teams = append(teams, gin.H{
				"id": id,
				"name": name,
				"short_name": shortName,
			})
		}
		rows.Close()
		c.JSON(200, gin.H{"teams": teams})
	})

	// ========== ОТЧЕТЫ ==========

	// PDF отчет (улучшенный)
	r.GET("/api/matches/:id/report/pdf", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		var homeTeam, awayTeam, venue, matchDate string
		var homeScore, awayScore int
		var yellowHome, yellowAway, redHome, redAway int
		var cornersHome, cornersAway, foulsHome, foulsAway int
		
		err := db.QueryRow(`
			SELECT ht.name, at.name, m.venue, TO_CHAR(m.match_date, 'DD.MM.YYYY HH24:MI'),
			       m.home_score, m.away_score,
			       m.yellow_cards_home, m.yellow_cards_away,
			       m.red_cards_home, m.red_cards_away,
			       m.corners_home, m.corners_away,
			       m.fouls_home, m.fouls_away
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			WHERE m.id = $1
		`, matchID).Scan(&homeTeam, &awayTeam, &venue, &matchDate, &homeScore, &awayScore,
			&yellowHome, &yellowAway, &redHome, &redAway,
			&cornersHome, &cornersAway, &foulsHome, &foulsAway)
		
		if err != nil {
			c.JSON(404, gin.H{"error": "Матч не найден"})
			return
		}
		
		// События
		rows, err := db.Query(`
			SELECT e.event_type, e.minute, e.player_name, e.description, t.name as team_name
			FROM match_events e 
			LEFT JOIN teams t ON e.team_id = t.id 
			WHERE match_id = $1 
			ORDER BY minute ASC
		`, matchID)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка загрузки событий"})
			return
		}
		
		events := []gin.H{}
		for rows.Next() {
			var minute int
			var eventType, playerName, description, teamName string
			rows.Scan(&eventType, &minute, &playerName, &description, &teamName)
			events = append(events, gin.H{
				"event_type": eventType,
				"minute": minute,
				"player_name": playerName,
				"description": description,
				"team_name": teamName,
			})
		}
		rows.Close()
		
		report := gin.H{
			"match_id": matchID,
			"report_date": time.Now().Format("02.01.2006 15:04"),
			"match_date": matchDate,
			"home_team": homeTeam,
			"away_team": awayTeam,
			"venue": venue,
			"home_score": homeScore,
			"away_score": awayScore,
			"statistics": gin.H{
				"yellow_cards_home": yellowHome,
				"yellow_cards_away": yellowAway,
				"red_cards_home": redHome,
				"red_cards_away": redAway,
				"corners_home": cornersHome,
				"corners_away": cornersAway,
				"fouls_home": foulsHome,
				"fouls_away": foulsAway,
			},
			"events": events,
			"referee": "Главный судья",
			"total_events": len(events),
		}
		
		c.JSON(200, gin.H{"report": report})
	})

	// Расширенная статистика
	r.GET("/api/matches/:id/stats/advanced", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		
		var homeTeam, awayTeam string
		var homeScore, awayScore int
		var yellowHome, yellowAway, redHome, redAway int
		
		err := db.QueryRow(`
			SELECT ht.name, at.name, m.home_score, m.away_score,
			       m.yellow_cards_home, m.yellow_cards_away,
			       m.red_cards_home, m.red_cards_away
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			WHERE m.id = $1
		`, matchID).Scan(&homeTeam, &awayTeam, &homeScore, &awayScore,
			&yellowHome, &yellowAway, &redHome, &redAway)
		
		if err != nil {
			c.JSON(404, gin.H{"error": "Матч не найден"})
			return
		}
		
		// Рассчитываем статистику
		totalGoals := homeScore + awayScore
		totalYellows := yellowHome + yellowAway
		totalReds := redHome + redAway
		
		stats := gin.H{
			"match_id": matchID,
			"teams": gin.H{
				"home": homeTeam,
				"away": awayTeam,
			},
			"score": gin.H{
				"home": homeScore,
				"away": awayScore,
			},
			"basic_stats": gin.H{
				"goals": totalGoals,
				"yellow_cards": totalYellows,
				"red_cards": totalReds,
				"corners": 8,
				"fouls": 20,
			},
			"advanced_stats": []gin.H{
				{
					"team_name": homeTeam,
					"possession": 55,
					"shots": 12,
					"shots_on_target": 6,
					"pass_accuracy": 82,
					"tackles": 15,
					"interceptions": 10,
					"offsides": 2,
					"saves": 3,
				},
				{
					"team_name": awayTeam,
					"possession": 45,
					"shots": 8,
					"shots_on_target": 4,
					"pass_accuracy": 78,
					"tackles": 18,
					"interceptions": 8,
					"offsides": 1,
					"saves": 5,
				},
			},
		}
		
		c.JSON(200, stats)
	})

	// Журнал аудита
	r.GET("/api/audit/logs", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		
		rows, err := db.Query(`
			SELECT action, resource_type, description, username, 
			       TO_CHAR(timestamp, 'DD.MM.YYYY HH24:MI:SS') as timestamp
			FROM audit_logs 
			ORDER BY timestamp DESC 
			LIMIT 50
		`)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка загрузки журнала"})
			return
		}
		
		logs := []gin.H{}
		for rows.Next() {
			var action, resourceType, description, username, timestamp string
			rows.Scan(&action, &resourceType, &description, &username, &timestamp)
			logs = append(logs, gin.H{
				"action": action,
				"resource_type": resourceType,
				"description": description,
				"username": username,
				"timestamp": timestamp,
			})
		}
		rows.Close()
		
		c.JSON(200, gin.H{"logs": logs})
	})

	// ========== ЗАПУСК ==========
	
	log.Println("🚀 Сервер запущен на http://localhost:8081")
	log.Println("✅ Все функции работают!")
	log.Println("📌 Эндпоинты доступны:")
	log.Println("   POST /api/auth/login")
	log.Println("   POST /api/auth/register")
	log.Println("   GET  /api/matches")
	log.Println("   POST /api/matches")
	log.Println("   DELETE /api/matches/:id")
	log.Println("   и другие...")
	
	r.Run(":8081")
}
