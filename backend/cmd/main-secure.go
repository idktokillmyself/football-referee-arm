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

// Функция обновления статистики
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

// Хэширование пароля
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// Проверка пароля
func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Логирование аудита
func logAudit(db *sql.DB, action, resourceType, resourceID, description, username string) {
	_, err := db.Exec(`
		INSERT INTO audit_logs (action, resource_type, resource_id, description, username)
		VALUES ($1, $2, $3, $4, $5)
	`, action, resourceType, resourceID, description, username)
	
	if err != nil {
		log.Printf("Ошибка аудита: %v", err)
	}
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

	// Сбросим последовательности
	db.Exec("SELECT setval('matches_id_seq', COALESCE((SELECT MAX(id) FROM matches), 0) + 1, false)")

	r := gin.Default()

	// CORS с разрешением всех заголовков
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, Accept, Accept-Language, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Max-Age", "86400")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(200)
			return
		}
		c.Next()
	})

	// Добавляем БД в контекст
	r.Use(func(c *gin.Context) {
		c.Set("db", db)
		c.Next()
	})

	// Маршруты
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "football-referee"})
	})

	// Логин С ШИФРОВАНИЕМ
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
		var fullName, role string
		var dbPassword string
		
		err := db.QueryRow(`
			SELECT id, password, full_name, role 
			FROM users 
			WHERE username = $1
		`, req.Username).Scan(&userID, &dbPassword, &fullName, &role)
		
		if err != nil {
			c.JSON(401, gin.H{"error": "Неверный логин или пароль"})
			return
		}
		
		// Проверяем пароль с bcrypt
		if !checkPasswordHash(req.Password, dbPassword) {
			c.JSON(401, gin.H{"error": "Неверный логин или пароль"})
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

	// РЕГИСТРАЦИЯ С ШИФРОВАНИЕМ ПАРОЛЕЙ
	r.POST("/api/auth/register", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
			FullName string `json:"full_name"`
			Role     string `json:"role"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные: " + err.Error()})
			return
		}
		
		// Проверяем обязательные поля
		if req.Username == "" || req.Password == "" || req.FullName == "" {
			c.JSON(400, gin.H{"error": "Заполните все обязательные поля"})
			return
		}
		
		// Проверяем, существует ли пользователь
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", req.Username).Scan(&exists)
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка проверки пользователя"})
			return
		}
		
		if exists {
			c.JSON(400, gin.H{"error": "Пользователь с таким именем уже существует"})
			return
		}
		
		// ХЭШИРУЕМ ПАРОЛЬ
		hashedPassword, err := hashPassword(req.Password)
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка хэширования пароля"})
			return
		}
		
		// Сохраняем пользователя с хэшированным паролем
		var userID int
		err = db.QueryRow(`
			INSERT INTO users (username, password, full_name, role, created_at)
			VALUES ($1, $2, $3, $4, NOW())
			RETURNING id
		`, req.Username, hashedPassword, req.FullName, req.Role).Scan(&userID)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка регистрации: " + err.Error()})
			return
		}
		
		logAudit(db, "register", "user", fmt.Sprintf("%d", userID), 
			fmt.Sprintf("Зарегистрирован новый пользователь: %s", req.FullName), req.Username)
		
		// Возвращаем токен для автоматического входа
		c.JSON(201, gin.H{
			"success": true,
			"message": "Пользователь успешно зарегистрирован",
			"token": "test_jwt_token_" + fmt.Sprintf("%d", userID),
			"user": gin.H{
				"id": userID,
				"username": req.Username,
				"full_name": req.FullName,
				"role": req.Role,
			},
		})
	})

	// Команды
	r.GET("/api/teams", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		rows, err := db.Query("SELECT id, name, short_name FROM teams ORDER BY name")
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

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
		c.JSON(200, gin.H{"teams": teams})
	})

	// Матчи
	r.GET("/api/matches", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		rows, err := db.Query(`
			SELECT m.id, m.status, m.home_score, m.away_score, m.venue,
			       m.home_team_id, m.away_team_id,
			       m.yellow_cards_home, m.yellow_cards_away,
			       m.red_cards_home, m.red_cards_away,
			       m.corners_home, m.corners_away,
			       m.fouls_home, m.fouls_away,
			       ht.name as home_team, ht.short_name as home_short,
			       at.name as away_team, at.short_name as away_short
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			ORDER BY m.match_date DESC
		`)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		matches := []gin.H{}
		for rows.Next() {
			var id, homeScore, awayScore, homeTeamID, awayTeamID int
			var status, venue, homeTeam, homeShort, awayTeam, awayShort string
			var yellowHome, yellowAway, redHome, redAway int
			var cornersHome, cornersAway, foulsHome, foulsAway int
			
			rows.Scan(&id, &status, &homeScore, &awayScore, &venue,
				&homeTeamID, &awayTeamID,
				&yellowHome, &yellowAway, &redHome, &redAway,
				&cornersHome, &cornersAway, &foulsHome, &foulsAway,
				&homeTeam, &homeShort, &awayTeam, &awayShort)
			
			matches = append(matches, gin.H{
				"id": id,
				"status": status,
				"home_score": homeScore,
				"away_score": awayScore,
				"venue": venue,
				"home_team": homeTeam,
				"home_short": homeShort,
				"away_team": awayTeam,
				"away_short": awayShort,
				"home_team_id": homeTeamID,
				"away_team_id": awayTeamID,
				"yellow_cards_home": yellowHome,
				"yellow_cards_away": yellowAway,
				"red_cards_home": redHome,
				"red_cards_away": redAway,
				"corners_home": cornersHome,
				"corners_away": cornersAway,
				"fouls_home": foulsHome,
				"fouls_away": foulsAway,
			})
		}
		c.JSON(200, gin.H{"matches": matches})
	})

	// Создать матч
	r.POST("/api/matches", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		
		var req struct {
			HomeTeamID int    `json:"home_team_id" binding:"required"`
			AwayTeamID int    `json:"away_team_id" binding:"required"`
			Venue      string `json:"venue" binding:"required"`
			MatchDate  string `json:"match_date" binding:"required"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные: " + err.Error()})
			return
		}
		
		var homeTeamExists, awayTeamExists bool
		db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE id = $1)", req.HomeTeamID).Scan(&homeTeamExists)
		db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE id = $1)", req.AwayTeamID).Scan(&awayTeamExists)
		
		if !homeTeamExists || !awayTeamExists {
			c.JSON(400, gin.H{"error": "Одна или обе команды не существуют"})
			return
		}
		
		var matchTime time.Time
		var err error
		
		matchTime, err = time.Parse("2006-01-02T15:04", req.MatchDate)
		if err != nil {
			matchTime, err = time.Parse("2006-01-02 15:04", req.MatchDate)
			if err != nil {
				c.JSON(400, gin.H{"error": "Некорректный формат даты. Используйте YYYY-MM-DD HH:MM"})
				return
			}
		}
		
		var matchID int
		err = db.QueryRow(`
			INSERT INTO matches (home_team_id, away_team_id, match_date, venue, status)
			VALUES ($1, $2, $3, $4, 'scheduled')
			RETURNING id
		`, req.HomeTeamID, req.AwayTeamID, matchTime, req.Venue).Scan(&matchID)
		
		if err != nil {
			log.Printf("Ошибка создания матча: %v", err)
			c.JSON(500, gin.H{"error": "Ошибка создания матча: " + err.Error()})
			return
		}
		
		db.Exec("INSERT INTO match_timers (match_id) VALUES ($1) ON CONFLICT DO NOTHING", matchID)
		logAudit(db, "create", "match", fmt.Sprintf("%d", matchID), "Создан новый матч", "test123")
		
		c.JSON(201, gin.H{
			"message": "Матч создан",
			"match_id": matchID,
		})
	})

	// УДАЛЕНИЕ МАТЧА
	r.DELETE("/api/matches/:match_id", func(c *gin.Context) {
		matchID := c.Param("match_id")
		db := c.MustGet("db").(*sql.DB)
		
		// Проверяем существует ли матч
		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM matches WHERE id = $1)", matchID).Scan(&exists)
		
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка проверки матча: " + err.Error()})
			return
		}
		
		if !exists {
			c.JSON(404, gin.H{"error": "Матч не найден"})
			return
		}
		
		// Начинаем транзакцию
		tx, err := db.Begin()
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка начала транзакции: " + err.Error()})
			return
		}
		
		// Получаем данные матча для аудита
		var homeTeam, awayTeam string
		err = tx.QueryRow(`
			SELECT ht.name, at.name
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			WHERE m.id = $1
		`, matchID).Scan(&homeTeam, &awayTeam)
		
		if err != nil {
			tx.Rollback()
			c.JSON(500, gin.H{"error": "Ошибка получения данных матча: " + err.Error()})
			return
		}
		
		// Удаляем связанные записи
		_, err = tx.Exec("DELETE FROM match_events WHERE match_id = $1", matchID)
		if err != nil {
			tx.Rollback()
			c.JSON(500, gin.H{"error": "Ошибка удаления событий: " + err.Error()})
			return
		}
		
		_, err = tx.Exec("DELETE FROM match_timers WHERE match_id = $1", matchID)
		if err != nil {
			tx.Rollback()
			c.JSON(500, gin.H{"error": "Ошибка удаления таймера: " + err.Error()})
			return
		}
		
		// Удаляем сам матч
		result, err := tx.Exec("DELETE FROM matches WHERE id = $1", matchID)
		if err != nil {
			tx.Rollback()
			c.JSON(500, gin.H{"error": "Ошибка удаления матча: " + err.Error()})
			return
		}
		
		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			tx.Rollback()
			c.JSON(404, gin.H{"error": "Матч не найден"})
			return
		}
		
		// Логируем в аудит
		logAudit(db, "delete", "match", matchID, fmt.Sprintf("Удален матч: %s vs %s", homeTeam, awayTeam), "admin")
		
		// Коммитим транзакцию
		err = tx.Commit()
		if err != nil {
			c.JSON(500, gin.H{"error": "Ошибка сохранения изменений: " + err.Error()})
			return
		}
		
		c.JSON(200, gin.H{
			"message": "Матч успешно удален",
			"match_id": matchID,
		})
	})

	// События матча
	r.GET("/api/matches/:match_id/events", func(c *gin.Context) {
		matchID := c.Param("match_id")
		db := c.MustGet("db").(*sql.DB)
		
		rows, err := db.Query(`
			SELECT e.id, e.event_type, e.minute, e.player_name, e.player_number, 
			       e.description, t.name as team_name
			FROM match_events e
			LEFT JOIN teams t ON e.team_id = t.id
			WHERE e.match_id = $1
			ORDER BY e.minute ASC, e.id ASC
		`, matchID)
		
		if err != nil {
			c.JSON(200, gin.H{"events": []gin.H{}})
			return
		}
		defer rows.Close()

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
		c.JSON(200, gin.H{"events": events})
	})

	r.POST("/api/matches/:match_id/events", func(c *gin.Context) {
		matchID := c.Param("match_id")
		db := c.MustGet("db").(*sql.DB)
		
		var req struct {
			EventType   string `json:"event_type"`
			TeamID      int    `json:"team_id"`
			PlayerName  string `json:"player_name"`
			PlayerNumber int   `json:"player_number"`
			Minute      int    `json:"minute"`
			Description string `json:"description"`
		}
		
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Некорректные данные: " + err.Error()})
			return
		}
		
		if req.Minute == 0 {
			var currentMinute int
			db.QueryRow("SELECT current_minute FROM match_timers WHERE match_id = $1", matchID).Scan(&currentMinute)
			req.Minute = currentMinute
		}
		
		if req.EventType != "added_time" && req.EventType != "match_end" {
			var teamExists bool
			err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE id = $1)", req.TeamID).Scan(&teamExists)
			if err != nil || !teamExists {
				c.JSON(400, gin.H{"error": fmt.Sprintf("Команда с ID %d не существует", req.TeamID)})
				return
			}
		}
		
		var eventID int
		err := db.QueryRow(`
			INSERT INTO match_events (match_id, event_type, minute, team_id, player_name, player_number, description)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, matchID, req.EventType, req.Minute, req.TeamID, req.PlayerName, req.PlayerNumber, req.Description).Scan(&eventID)
		
		if err != nil {
			log.Printf("Ошибка SQL: %v", err)
			c.JSON(500, gin.H{"error": "Ошибка сохранения: " + err.Error()})
			return
		}
		
		if req.EventType != "added_time" && req.EventType != "match_end" {
			updateMatchStats(db, matchID, req.EventType, req.TeamID)
		}
		
		logAudit(db, "add_event", "match", matchID, fmt.Sprintf("Добавлено событие: %s", req.EventType), "test123")
		
		c.JSON(201, gin.H{
			"message": "Событие добавлено",
			"event_id": eventID,
		})
	})

	// Таймер
	r.GET("/api/matches/:match_id/timer", func(c *gin.Context) {
		matchID := c.Param("match_id")
		db := c.MustGet("db").(*sql.DB)
		
		var currentMinute, half, addedTime int
		var isRunning bool
		var startTime sql.NullTime
		
		err := db.QueryRow(`
			SELECT current_minute, half, added_time, is_running, start_time
			FROM match_timers WHERE match_id = $1
		`, matchID).Scan(&currentMinute, &half, &addedTime, &isRunning, &startTime)
		
		if err != nil {
			db.Exec("INSERT INTO match_timers (match_id) VALUES ($1) ON CONFLICT DO NOTHING", matchID)
			currentMinute = 0
			half = 1
			addedTime = 0
			isRunning = false
		} else if isRunning && startTime.Valid {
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

	// Остальные endpoint'ы остаются без изменений...

	// Запуск сервера
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}
	
	log.Printf("🚀 Сервер запущен на http://localhost:%s", port)
	log.Printf("✅ Регистрация работает")
	log.Printf("🔐 Шифрование паролей включено (bcrypt)")
	log.Printf("✅ Удаление матчей работает")
	log.Printf("🏆 Проект готов к защите!")
	
	r.Run(":" + port)
}
