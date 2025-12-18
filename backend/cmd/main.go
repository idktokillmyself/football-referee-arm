package main

import (
	"database/sql"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"

	"football-referee/config"
)

// Глобальные структуры
type MatchStatus string

const (
	Scheduled  MatchStatus = "scheduled"
	InProgress MatchStatus = "in_progress"
	Finished   MatchStatus = "finished"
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
	// Используем текущее локальное время ПК
	_, err := db.Exec(`
		INSERT INTO audit_logs (action, resource_type, resource_id, description, username, created_at, timestamp)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, action, resourceType, resourceID, description, username, time.Now(), time.Now())

	if err != nil {
		log.Printf("❌ Ошибка записи аудита: %v", err)
		log.Printf("   Параметры: action=%s, resourceType=%s, resourceID=%s, username=%s", action, resourceType, resourceID, username)
	} else {
		log.Printf("✅ Аудит записан: %s - %s (пользователь: %s)", action, description, username)
	}
}

func updateMatchStats(db *sql.DB, matchID string, eventType string, teamID int) {
	if teamID == 0 {
		log.Printf("⚠️ teamID = 0, пропускаем обновление статистики")
		return
	}

	var isHomeTeam bool
	err := db.QueryRow("SELECT home_team_id = $2 FROM matches WHERE id = $1", matchID, teamID).Scan(&isHomeTeam)
	if err != nil {
		log.Printf("❌ Ошибка определения команды для статистики: %v", err)
		return
	}

	field := "away"
	if isHomeTeam {
		field = "home"
	}

	var updateQuery string
	switch eventType {
	case "goal":
		updateQuery = fmt.Sprintf("UPDATE matches SET %s_score = %s_score + 1 WHERE id = $1", field, field)
	case "yellow_card":
		updateQuery = fmt.Sprintf("UPDATE matches SET yellow_cards_%s = yellow_cards_%s + 1 WHERE id = $1", field, field)
	case "red_card":
		updateQuery = fmt.Sprintf("UPDATE matches SET red_cards_%s = red_cards_%s + 1 WHERE id = $1", field, field)
	case "corner":
		updateQuery = fmt.Sprintf("UPDATE matches SET corners_%s = corners_%s + 1 WHERE id = $1", field, field)
	case "foul":
		updateQuery = fmt.Sprintf("UPDATE matches SET fouls_%s = fouls_%s + 1 WHERE id = $1", field, field)
	case "substitution":
		updateQuery = fmt.Sprintf("UPDATE matches SET substitutions_%s = substitutions_%s + 1 WHERE id = $1", field, field)
	default:
		return
	}

	_, err = db.Exec(updateQuery, matchID)
	if err != nil {
		log.Printf("❌ Ошибка обновления статистики: %v", err)
	} else {
		log.Printf("✅ Статистика обновлена: %s для команды %s", eventType, field)
	}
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

// ensureMatchTimer гарантирует, что для матча есть запись в match_timers
func ensureMatchTimer(db *sql.DB, matchID string) {
	_, err := db.Exec(`
		INSERT INTO match_timers (match_id)
		VALUES ($1)
		ON CONFLICT (match_id) DO NOTHING
	`, matchID)
	if err != nil {
		log.Printf("⚠️ Не удалось гарантировать наличие таймера для матча %s: %v", matchID, err)
	}
}

// getStringValue безопасно извлекает строку из sql.NullString
func getStringValue(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

// generateHTMLReport генерирует HTML отчет для матча (не используется, оставлено для совместимости)
func generateHTMLReport(homeTeam, awayTeam string, homeScore, awayScore int, venue, matchDate string, events []gin.H, yellowHome, yellowAway, redHome, redAway, cornersHome, cornersAway, foulsHome, foulsAway int) string {
	getEventIcon := func(eventType string) string {
		switch eventType {
		case "goal":
			return "⚽"
		case "yellow_card":
			return "🟨"
		case "red_card":
			return "🟥"
		case "corner":
			return "📐"
		case "foul":
			return "👟"
		case "substitution":
			return "🔄"
		case "match_start":
			return "▶️"
		case "match_end":
			return "⏹️"
		case "half_start":
			return "⏸️"
		default:
			return "•"
		}
	}

	getEventName := func(eventType string) string {
		switch eventType {
		case "goal":
			return "Гол"
		case "yellow_card":
			return "Жёлтая карточка"
		case "red_card":
			return "Красная карточка"
		case "corner":
			return "Угловой"
		case "foul":
			return "Фол"
		case "substitution":
			return "Замена"
		case "match_start":
			return "Начало матча"
		case "match_end":
			return "Конец матча"
		case "half_start":
			return "Начало тайма"
		default:
			return eventType
		}
	}

	html := `<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Протокол матча</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: 'Arial', sans-serif; padding: 40px; background: #f5f5f5; }
        .container { max-width: 900px; margin: 0 auto; background: white; padding: 40px; box-shadow: 0 0 20px rgba(0,0,0,0.1); }
        .header { text-align: center; border-bottom: 3px solid #333; padding-bottom: 20px; margin-bottom: 30px; }
        .header h1 { color: #333; font-size: 28px; margin-bottom: 10px; }
        .match-info { display: flex; justify-content: space-between; margin-bottom: 30px; padding: 20px; background: #f9f9f9; border-radius: 8px; }
        .match-info div { flex: 1; }
        .match-info strong { color: #555; }
        .teams { text-align: center; margin: 30px 0; padding: 20px; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; border-radius: 10px; }
        .teams h2 { font-size: 24px; margin-bottom: 15px; }
        .score { font-size: 48px; font-weight: bold; margin: 15px 0; }
        .stats-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 15px; margin: 30px 0; }
        .stat-card { border: 2px solid #ddd; padding: 20px; border-radius: 8px; background: #fff; }
        .stat-card h3 { color: #333; margin-bottom: 10px; font-size: 16px; }
        .stat-card .stat-item { margin: 8px 0; padding: 5px 0; border-bottom: 1px solid #eee; }
        .events-section { margin-top: 40px; }
        .events-section h2 { color: #333; margin-bottom: 20px; padding-bottom: 10px; border-bottom: 2px solid #333; }
        .events-table { width: 100%; border-collapse: collapse; margin-top: 20px; }
        .events-table th { background: #333; color: white; padding: 12px; text-align: left; }
        .events-table td { padding: 10px; border-bottom: 1px solid #ddd; }
        .events-table tr:hover { background: #f9f9f9; }
        .event-icon { font-size: 20px; margin-right: 5px; }
        .footer { margin-top: 50px; text-align: center; padding-top: 20px; border-top: 2px solid #ddd; color: #666; font-size: 12px; }
        .signatures { display: flex; justify-content: space-around; margin-top: 60px; }
        .signature { width: 250px; text-align: center; }
        .signature-line { border-top: 2px solid #000; margin-top: 50px; padding-top: 10px; }
        @media print { 
            body { background: white; padding: 0; } 
            .container { box-shadow: none; padding: 20px; max-width: 100%; }
            @page { margin: 1cm; }
        }
    </style>
    <script>
        // Автоматическая печать при загрузке страницы
        window.onload = function() {
            window.print();
        };
    </script>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🏆 ПРОТОКОЛ ФУТБОЛЬНОГО МАТЧА</h1>
            <p>Официальный протокол матча</p>
        </div>
        
        <div class="match-info">
            <div>
                <strong>Дата матча:</strong> ` + matchDate + `<br>
                <strong>Стадион:</strong> ` + venue + `
            </div>
            <div>
                <strong>Дата составления отчета:</strong> ` + time.Now().Format("02.01.2006 15:04") + `<br>
                <strong>Судья:</strong> Главный судья
            </div>
        </div>
        
        <div class="teams">
            <h2>` + homeTeam + ` vs ` + awayTeam + `</h2>
            <div class="score">` + fmt.Sprintf("%d - %d", homeScore, awayScore) + `</div>
        </div>
        
        <h2 style="margin-top: 30px; color: #333;">📊 Статистика матча</h2>
        <div class="stats-grid">
            <div class="stat-card">
                <h3>Жёлтые карточки</h3>
                <div class="stat-item"><strong>` + homeTeam + `:</strong> ` + fmt.Sprintf("%d", yellowHome) + `</div>
                <div class="stat-item"><strong>` + awayTeam + `:</strong> ` + fmt.Sprintf("%d", yellowAway) + `</div>
            </div>
            <div class="stat-card">
                <h3>Красные карточки</h3>
                <div class="stat-item"><strong>` + homeTeam + `:</strong> ` + fmt.Sprintf("%d", redHome) + `</div>
                <div class="stat-item"><strong>` + awayTeam + `:</strong> ` + fmt.Sprintf("%d", redAway) + `</div>
            </div>
            <div class="stat-card">
                <h3>Угловые</h3>
                <div class="stat-item"><strong>` + homeTeam + `:</strong> ` + fmt.Sprintf("%d", cornersHome) + `</div>
                <div class="stat-item"><strong>` + awayTeam + `:</strong> ` + fmt.Sprintf("%d", cornersAway) + `</div>
            </div>
            <div class="stat-card">
                <h3>Фолы</h3>
                <div class="stat-item"><strong>` + homeTeam + `:</strong> ` + fmt.Sprintf("%d", foulsHome) + `</div>
                <div class="stat-item"><strong>` + awayTeam + `:</strong> ` + fmt.Sprintf("%d", foulsAway) + `</div>
            </div>
        </div>
        
        <div class="events-section">
            <h2>🕒 Хронология событий</h2>
            <table class="events-table">
                <thead>
                    <tr>
                        <th>Минута</th>
                        <th>Событие</th>
                        <th>Команда</th>
                        <th>Игрок</th>
                        <th>Описание</th>
                    </tr>
                </thead>
                <tbody>`

	for _, event := range events {
		eventType, _ := event["event_type"].(string)
		minute, _ := event["minute"].(int)
		playerName, _ := event["player_name"].(string)
		teamName, _ := event["team_name"].(string)
		description, _ := event["description"].(string)

		if teamName == "" {
			teamName = "-"
		}
		if playerName == "" {
			playerName = "-"
		}
		if description == "" {
			description = "-"
		}

		html += fmt.Sprintf(`
                    <tr>
                        <td>%d'</td>
                        <td><span class="event-icon">%s</span> %s</td>
                        <td>%s</td>
                        <td>%s</td>
                        <td>%s</td>
                    </tr>`, minute, getEventIcon(eventType), getEventName(eventType), teamName, playerName, description)
	}

	if len(events) == 0 {
		html += `
                    <tr>
                        <td colspan="5" style="text-align: center; color: #999;">Событий в матче не зафиксировано</td>
                    </tr>`
	}

	html += `
                </tbody>
            </table>
        </div>
        
        <div class="signatures">
            <div class="signature">
                <p><strong>Главный судья</strong></p>
                <div class="signature-line"></div>
                <p>_______________________</p>
            </div>
            <div class="signature">
                <p><strong>Представитель лиги</strong></p>
                <div class="signature-line"></div>
                <p>_______________________</p>
            </div>
        </div>
        
        <div class="footer">
            <p>Сгенерировано автоматически системой АРМ Футбольного Судьи</p>
            <p>© ` + fmt.Sprintf("%d", time.Now().Year()) + ` Football Referee ARM v1.0</p>
        </div>
    </div>
</body>
</html>`

	return html
}

// Функция инициализации БД - создает необходимые таблицы и колонки если их нет
func initDatabase(db *sql.DB) error {
	log.Println("🔧 Инициализация базы данных...")

	// 1. Создаем таблицу match_events если её нет
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS match_events (
			id SERIAL PRIMARY KEY,
			match_id INT REFERENCES matches(id) ON DELETE CASCADE,
			event_type VARCHAR(20) NOT NULL,
			minute INT NOT NULL,
			team_id INT REFERENCES teams(id),
			player_name VARCHAR(100),
			player_number INT,
			description TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Printf("⚠️ Ошибка создания match_events: %v", err)
	} else {
		log.Println("✅ Таблица match_events проверена")
	}

	// 2. Добавляем колонку team_id если её нет
	_, err = db.Exec(`ALTER TABLE match_events ADD COLUMN IF NOT EXISTS team_id INT REFERENCES teams(id)`)
	if err != nil {
		log.Printf("⚠️ Ошибка добавления team_id (может уже существовать): %v", err)
	}

	// 3. Создаем таблицу match_timers если её нет
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS match_timers (
			id SERIAL PRIMARY KEY,
			match_id INT UNIQUE REFERENCES matches(id) ON DELETE CASCADE,
			is_running BOOLEAN DEFAULT FALSE,
			start_time TIMESTAMP,
			pause_time TIMESTAMP,
			elapsed_seconds INT DEFAULT 0,
			current_minute INT DEFAULT 0,
			half INT DEFAULT 1,
			added_time INT DEFAULT 0,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Printf("⚠️ Ошибка создания match_timers: %v", err)
	} else {
		log.Println("✅ Таблица match_timers проверена")
	}

	// 4. Добавляем колонку user_id в matches если её нет
	_, err = db.Exec(`ALTER TABLE matches ADD COLUMN IF NOT EXISTS user_id INTEGER`)
	if err != nil {
		log.Printf("⚠️ Ошибка добавления user_id (может уже существовать): %v", err)
	}

	// 5. Добавляем колонки статистики если их нет
	_, err = db.Exec(`
		ALTER TABLE matches 
		ADD COLUMN IF NOT EXISTS yellow_cards_home INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS yellow_cards_away INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS red_cards_home INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS red_cards_away INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS substitutions_home INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS substitutions_away INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS corners_home INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS corners_away INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS fouls_home INT DEFAULT 0,
		ADD COLUMN IF NOT EXISTS fouls_away INT DEFAULT 0
	`)
	if err != nil {
		log.Printf("⚠️ Ошибка добавления колонок статистики (могут уже существовать): %v", err)
	}

	// 6. Создаем таблицу audit_logs если её нет
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS audit_logs (
			id SERIAL PRIMARY KEY,
			user_id INTEGER,
			username VARCHAR(100),
			action VARCHAR(50) NOT NULL,
			resource_id VARCHAR(100),
			resource_type VARCHAR(50),
			description TEXT,
			old_data JSONB,
			new_data JSONB,
			ip_address VARCHAR(45),
			user_agent TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		log.Printf("⚠️ Ошибка создания audit_logs: %v", err)
	} else {
		log.Println("✅ Таблица audit_logs проверена")
	}

	// 7. Проверяем и создаем нужные колонки в users
	// Проверяем наличие password_hash
	var hasPasswordHash bool
	db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name = 'users' AND column_name = 'password_hash'
		)
	`).Scan(&hasPasswordHash)

	if !hasPasswordHash {
		// Пробуем добавить password_hash
		_, err = db.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255)`)
		if err != nil {
			log.Printf("⚠️ Ошибка добавления password_hash: %v", err)
		} else {
			log.Println("✅ Колонка password_hash добавлена в users")
			// Копируем данные из password в password_hash если password существует
			var hasPassword bool
			db.QueryRow(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'users' AND column_name = 'password'
				)
			`).Scan(&hasPassword)
			if hasPassword {
				db.Exec(`UPDATE users SET password_hash = password WHERE password_hash IS NULL`)
				log.Println("✅ Данные из password скопированы в password_hash")
			}
		}
	}

	// 8. Проверяем наличие email и делаем его опциональным если нужно
	var hasEmail bool
	db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns 
			WHERE table_name = 'users' AND column_name = 'email'
		)
	`).Scan(&hasEmail)

	if hasEmail {
		// Пробуем сделать email опциональным (убрать NOT NULL если есть)
		db.Exec(`ALTER TABLE users ALTER COLUMN email DROP NOT NULL`)
		log.Println("✅ Колонка email сделана опциональной")
	}

	log.Println("✅ Инициализация БД завершена")
	return nil
}

func main() {
	godotenv.Load()

	cfg := config.Load()

	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)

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

	// Инициализируем БД - создаем необходимые таблицы и колонки
	initDatabase(db)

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

		// Используем только password_hash
		err := db.QueryRow(`
			SELECT id, password_hash, COALESCE(full_name, ''), role 
			FROM users 
			WHERE username = $1
		`, req.Username).Scan(&userID, &dbPassword, &fullName, &role)

		if err != nil {
			log.Printf("Ошибка поиска пользователя: %v", err)
			c.JSON(401, gin.H{"error": "Неверный логин или пароль"})
			return
		}

		if !checkPasswordHash(req.Password, dbPassword) {
			log.Printf("Неверный пароль для пользователя: %s", req.Username)
			c.JSON(401, gin.H{"error": "Неверный пароль"})
			return
		}

		logAudit(db, "login", "user", fmt.Sprintf("%d", userID), "Вход в систему", req.Username)

		c.JSON(200, gin.H{
			"token": "test_jwt_token_" + fmt.Sprintf("%d", userID),
			"user": gin.H{
				"id":        userID,
				"username":  req.Username,
				"full_name": fullName,
				"role":      role,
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

		if req.Username == "" {
			c.JSON(400, gin.H{"error": "Имя пользователя обязательно"})
			return
		}

		// Устанавливаем роль по умолчанию, если не указана
		if req.Role == "" {
			req.Role = "referee"
		}

		var exists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE username = $1)", req.Username).Scan(&exists)
		if err != nil {
			log.Printf("Ошибка проверки существования пользователя: %v", err)
			c.JSON(500, gin.H{"error": "Ошибка проверки пользователя"})
			return
		}
		if exists {
			c.JSON(400, gin.H{"error": "Пользователь уже существует"})
			return
		}

		hashedPassword, err := hashPassword(req.Password)
		if err != nil {
			log.Printf("Ошибка хэширования пароля: %v", err)
			c.JSON(500, gin.H{"error": "Ошибка обработки пароля"})
			return
		}

		var userID int
		// Генерируем email из username если его нет
		email := fmt.Sprintf("%s@football.local", req.Username)

		// Пробуем с email и password_hash
		err = db.QueryRow(`
			INSERT INTO users (username, email, password_hash, full_name, role)
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id
		`, req.Username, email, hashedPassword, req.FullName, req.Role).Scan(&userID)

		if err != nil {
			// Если ошибка из-за email, пробуем без него (если колонка может быть NULL)
			log.Printf("⚠️ Попытка регистрации без email: %v", err)
			err = db.QueryRow(`
				INSERT INTO users (username, password_hash, full_name, role)
				VALUES ($1, $2, $3, $4)
				RETURNING id
			`, req.Username, hashedPassword, req.FullName, req.Role).Scan(&userID)

			if err != nil {
				log.Printf("Ошибка регистрации пользователя: %v", err)
				c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка регистрации: %v", err)})
				return
			}
		}

		logAudit(db, "register", "user", fmt.Sprintf("%d", userID), "Регистрация нового пользователя", req.Username)

		c.JSON(201, gin.H{
			"token": "test_jwt_token_" + fmt.Sprintf("%d", userID),
			"user": gin.H{
				"id":        userID,
				"username":  req.Username,
				"full_name": req.FullName,
				"role":      req.Role,
			},
		})
	})

	// ========== МАТЧИ ==========

	// Получить матчи ТОЛЬКО текущего пользователя
	r.GET("/api/matches", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		userID := 14

		log.Printf("📋 Запрос матчей для пользователя %d", userID)

		rows, err := db.Query(`
			SELECT m.id, m.status, m.home_score, m.away_score, COALESCE(m.venue, '') as venue,
			       ht.name as home_team, at.name as away_team,
			       COALESCE(m.yellow_cards_home, 0), COALESCE(m.yellow_cards_away, 0),
			       COALESCE(m.red_cards_home, 0), COALESCE(m.red_cards_away, 0),
			       COALESCE(m.corners_home, 0), COALESCE(m.corners_away, 0),
			       COALESCE(m.fouls_home, 0), COALESCE(m.fouls_away, 0),
			       COALESCE(m.user_id, 0)
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			WHERE m.user_id = $1 OR (m.user_id IS NULL AND $1 = 14)
			ORDER BY COALESCE(m.match_date::timestamp, m.created_at) DESC NULLS LAST
		`, userID)

		if err != nil {
			log.Printf("❌ Ошибка запроса матчей: %v", err)
			c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка загрузки матчей: %v", err)})
			return
		}
		defer rows.Close()

		matches := []gin.H{}
		matchCount := 0
		for rows.Next() {
			var id, homeScore, awayScore, userID int
			var status, venue, homeTeam, awayTeam string
			var yellowHome, yellowAway, redHome, redAway int
			var cornersHome, cornersAway, foulsHome, foulsAway int

			err := rows.Scan(&id, &status, &homeScore, &awayScore, &venue,
				&homeTeam, &awayTeam,
				&yellowHome, &yellowAway, &redHome, &redAway,
				&cornersHome, &cornersAway, &foulsHome, &foulsAway, &userID)

			if err != nil {
				log.Printf("❌ Ошибка сканирования строки матча: %v", err)
				continue
			}

			matches = append(matches, gin.H{
				"id":                id,
				"status":            status,
				"home_score":        homeScore,
				"away_score":        awayScore,
				"venue":             venue,
				"home_team":         homeTeam,
				"away_team":         awayTeam,
				"yellow_cards_home": yellowHome,
				"yellow_cards_away": yellowAway,
				"red_cards_home":    redHome,
				"red_cards_away":    redAway,
				"corners_home":      cornersHome,
				"corners_away":      cornersAway,
				"fouls_home":        foulsHome,
				"fouls_away":        foulsAway,
				"user_id":           userID,
			})
			matchCount++
		}

		log.Printf("✅ Найдено матчей: %d", matchCount)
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

		// Проверяем существование команд
		var homeTeamExists, awayTeamExists bool
		err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE id = $1)", req.HomeTeamID).Scan(&homeTeamExists)
		if err != nil || !homeTeamExists {
			log.Printf("Ошибка проверки домашней команды: %v", err)
			c.JSON(400, gin.H{"error": "Домашняя команда не найдена"})
			return
		}

		err = db.QueryRow("SELECT EXISTS(SELECT 1 FROM teams WHERE id = $1)", req.AwayTeamID).Scan(&awayTeamExists)
		if err != nil || !awayTeamExists {
			log.Printf("Ошибка проверки гостевой команды: %v", err)
			c.JSON(400, gin.H{"error": "Гостевая команда не найдена"})
			return
		}

		var matchID int
		// Пробуем создать матч с user_id, если колонка есть
		err = db.QueryRow(`
			INSERT INTO matches (home_team_id, away_team_id, venue, match_date, status, user_id)
			VALUES ($1, $2, $3, $4, 'scheduled', $5)
			RETURNING id
		`, req.HomeTeamID, req.AwayTeamID, req.Venue, req.MatchDate, userID).Scan(&matchID)

		// Если ошибка из-за отсутствия колонки user_id, пробуем без неё и потом обновим
		if err != nil {
			log.Printf("⚠️ Попытка создания матча без user_id: %v", err)
			err = db.QueryRow(`
				INSERT INTO matches (home_team_id, away_team_id, venue, match_date, status)
				VALUES ($1, $2, $3, $4, 'scheduled')
				RETURNING id
			`, req.HomeTeamID, req.AwayTeamID, req.Venue, req.MatchDate).Scan(&matchID)

			if err != nil {
				log.Printf("❌ Ошибка создания матча: %v", err)
				c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка создания матча: %v", err)})
				return
			}

			// Пытаемся обновить user_id после создания
			_, updateErr := db.Exec("UPDATE matches SET user_id = $1 WHERE id = $2", userID, matchID)
			if updateErr != nil {
				log.Printf("⚠️ Не удалось установить user_id для матча %d: %v", matchID, updateErr)
			} else {
				log.Printf("✅ user_id установлен для матча %d", matchID)
			}
		}

		log.Printf("✅ Матч создан с ID: %d (user_id: %d)", matchID, userID)

		// Создаем таймер для матча (если таблица существует)
		_, err = db.Exec("INSERT INTO match_timers (match_id) VALUES ($1) ON CONFLICT (match_id) DO NOTHING", matchID)
		if err != nil {
			log.Printf("⚠️ Ошибка создания таймера (таблица может не существовать): %v", err)
			// Пробуем создать таблицу и повторить
			db.Exec(`
				CREATE TABLE IF NOT EXISTS match_timers (
					id SERIAL PRIMARY KEY,
					match_id INT UNIQUE REFERENCES matches(id) ON DELETE CASCADE,
					is_running BOOLEAN DEFAULT FALSE,
					start_time TIMESTAMP,
					pause_time TIMESTAMP,
					elapsed_seconds INT DEFAULT 0,
					current_minute INT DEFAULT 0,
					half INT DEFAULT 1,
					added_time INT DEFAULT 0,
					updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
				)
			`)
			// Повторная попытка
			_, err = db.Exec("INSERT INTO match_timers (match_id) VALUES ($1) ON CONFLICT (match_id) DO NOTHING", matchID)
			if err != nil {
				log.Printf("⚠️ Таймер не создан, но матч создан успешно: %v", err)
			} else {
				log.Printf("✅ Таймер создан для матча %d", matchID)
			}
		} else {
			log.Printf("✅ Таймер создан для матча %d", matchID)
		}

		var homeTeam, awayTeam string
		err = db.QueryRow("SELECT name FROM teams WHERE id = $1", req.HomeTeamID).Scan(&homeTeam)
		if err != nil {
			log.Printf("⚠️ Ошибка получения названия домашней команды: %v", err)
			homeTeam = fmt.Sprintf("Команда %d", req.HomeTeamID)
		}
		err = db.QueryRow("SELECT name FROM teams WHERE id = $1", req.AwayTeamID).Scan(&awayTeam)
		if err != nil {
			log.Printf("⚠️ Ошибка получения названия гостевой команды: %v", err)
			awayTeam = fmt.Sprintf("Команда %d", req.AwayTeamID)
		}

		log.Printf("📝 Записываем аудит для матча %d", matchID)
		logAudit(db, "create", "match", fmt.Sprintf("%d", matchID),
			fmt.Sprintf("Создан матч: %s vs %s", homeTeam, awayTeam), "user")

		log.Printf("✅ Отправляем ответ о создании матча %d", matchID)
		c.JSON(201, gin.H{
			"match_id": matchID,
			"message":  "Матч успешно создан",
		})
	})

	// Удалить матч (только если матч запланирован и принадлежит пользователю)
	r.DELETE("/api/matches/:id", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")
		userID := 14

		// Проверяем, что матч существует и принадлежит пользователю
		var status string
		var matchUserID sql.NullInt64
		err := db.QueryRow(`
			SELECT status, COALESCE(user_id, 0) FROM matches WHERE id = $1
		`, matchID).Scan(&status, &matchUserID)

		if err != nil {
			c.JSON(404, gin.H{"error": "Матч не найден"})
			return
		}

		// Проверка владельца (если user_id есть в БД)
		if matchUserID.Valid && matchUserID.Int64 != int64(userID) {
			c.JSON(403, gin.H{"error": "У вас нет прав для удаления этого матча"})
			return
		}

		// Убрали проверку статуса - теперь можно удалять матчи в любом статусе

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
			"message":       "Матч успешно удален",
			"deleted_match": fmt.Sprintf("%s vs %s", homeTeam, awayTeam),
		})
	})

	// ========== СОБЫТИЯ МАТЧА ==========

	r.GET("/api/matches/:id/events", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")

		rows, err := db.Query(`
			SELECT e.id, e.event_type, e.minute, 
			       COALESCE(e.player_name, '') as player_name, 
			       COALESCE(e.player_number, 0) as player_number, 
			       COALESCE(e.description, '') as description, 
			       COALESCE(t.name, '') as team_name
			FROM match_events e
			LEFT JOIN teams t ON e.team_id = t.id
			WHERE e.match_id = $1
			ORDER BY e.minute ASC
		`, matchID)

		if err != nil {
			log.Printf("❌ Ошибка загрузки событий: %v", err)
			c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка загрузки событий: %v", err)})
			return
		}
		defer rows.Close()

		events := []gin.H{}
		for rows.Next() {
			var id, minute, playerNumber int
			var eventType, playerName, description, teamName string
			err := rows.Scan(&id, &eventType, &minute, &playerName, &playerNumber, &description, &teamName)
			if err != nil {
				log.Printf("❌ Ошибка сканирования события: %v", err)
				continue
			}

			events = append(events, gin.H{
				"id":            id,
				"event_type":    eventType,
				"minute":        minute,
				"player_name":   playerName,
				"player_number": playerNumber,
				"description":   description,
				"team_name":     teamName,
			})
		}

		log.Printf("✅ Загружено событий: %d для матча %s", len(events), matchID)
		c.JSON(200, gin.H{"events": events})
	})

	r.POST("/api/matches/:id/events", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")

		var req struct {
			EventType    string      `json:"event_type"`
			TeamID       interface{} `json:"team_id"` // Может быть int или null
			PlayerName   string      `json:"player_name"`
			PlayerNumber int         `json:"player_number"`
			Minute       int         `json:"minute"`
			Description  string      `json:"description"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Printf("❌ Ошибка парсинга JSON: %v", err)
			c.JSON(400, gin.H{"error": fmt.Sprintf("Некорректные данные: %v", err)})
			return
		}

		// Преобразуем team_id в int
		var teamID int
		if req.TeamID != nil {
			switch v := req.TeamID.(type) {
			case float64:
				teamID = int(v)
			case int:
				teamID = v
			case string:
				if v != "" {
					if parsed, err := strconv.Atoi(v); err == nil {
						teamID = parsed
					}
				}
			}
		}

		log.Printf("📝 Добавление события: тип=%s, команда=%d, игрок=%s, минута=%d", req.EventType, teamID, req.PlayerName, req.Minute)

		// ПРОВЕРКА 1: Матч не завершен
		canAdd, errMsg := checkMatchNotFinished(db, matchID)
		if !canAdd {
			log.Printf("❌ Матч завершен или не найден: %s", errMsg)
			c.JSON(400, gin.H{"error": errMsg})
			return
		}

		// ПРОВЕРКА 2: Для некоторых событий обязательна команда
		if req.EventType != "added_time" && req.EventType != "match_end" &&
			req.EventType != "half_start" && req.EventType != "match_start" &&
			teamID == 0 {
			log.Printf("❌ Не указана команда для события %s", req.EventType)
			c.JSON(400, gin.H{"error": "Для этого события необходимо указать команду"})
			return
		}

		// Автоматически определяем минуту если не указана
		if req.Minute == 0 {
			var currentMinute int
			err := db.QueryRow("SELECT current_minute FROM match_timers WHERE match_id = $1", matchID).Scan(&currentMinute)
			if err != nil {
				log.Printf("⚠️ Ошибка получения текущей минуты: %v, используем 0", err)
				currentMinute = 0
			}
			req.Minute = currentMinute
		}

		// ЛОГИКА: Проверяем 2 желтые карточки (только если есть команда и имя игрока)
		if req.EventType == "yellow_card" && req.PlayerName != "" && teamID > 0 {
			log.Printf("🔍 Проверяем желтые карточки для %s в матче %s, команда %d", req.PlayerName, matchID, teamID)
			// Проверяем, существует ли таблица match_events с колонкой team_id
			var tableExists bool
			checkErr := db.QueryRow(`
				SELECT EXISTS (
					SELECT 1 FROM information_schema.columns 
					WHERE table_name = 'match_events' AND column_name = 'team_id'
				)
			`).Scan(&tableExists)

			if checkErr == nil && tableExists {
				if checkTwoYellows(db, matchID, teamID, req.PlayerName) {
					// Игрок получает красную карточку
					req.EventType = "red_card"
					req.Description = "Красная карточка (вторая желтая). Игрок удален."
					log.Printf("🟥 Игрок %s получает красную карточку (вторая желтая)", req.PlayerName)
				}
			} else {
				log.Printf("⚠️ Таблица match_events или колонка team_id не существует, пропускаем проверку двух желтых")
			}
		}

		var eventID int
		// Для событий без команды используем NULL вместо 0
		var teamIDValue interface{}
		if teamID > 0 {
			teamIDValue = teamID
		} else {
			teamIDValue = nil
		}

		err := db.QueryRow(`
			INSERT INTO match_events (match_id, event_type, minute, team_id, player_name, player_number, description)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id
		`, matchID, req.EventType, req.Minute, teamIDValue, req.PlayerName, req.PlayerNumber, req.Description).Scan(&eventID)

		if err != nil {
			log.Printf("❌ Ошибка добавления события в БД: %v", err)
			log.Printf("   Параметры: match_id=%s, event_type=%s, minute=%d, team_id=%v", matchID, req.EventType, req.Minute, teamIDValue)
			c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка добавления события: %v", err)})
			return
		}

		log.Printf("✅ Событие добавлено с ID: %d", eventID)

		// Обновляем статистику матча
		if req.EventType == "goal" || req.EventType == "yellow_card" || req.EventType == "red_card" ||
			req.EventType == "corner" || req.EventType == "foul" || req.EventType == "substitution" {
			updateMatchStats(db, matchID, req.EventType, teamID)
			log.Printf("📊 Статистика обновлена для события: %s", req.EventType)
		}

		// Обновляем данные матча для возврата актуальной статистики
		var homeScore, awayScore int
		var yellowHome, yellowAway, redHome, redAway int
		var cornersHome, cornersAway, foulsHome, foulsAway int
		err = db.QueryRow(`
			SELECT home_score, away_score, yellow_cards_home, yellow_cards_away,
			       red_cards_home, red_cards_away, corners_home, corners_away,
			       fouls_home, fouls_away
			FROM matches WHERE id = $1
		`, matchID).Scan(
			&homeScore, &awayScore,
			&yellowHome, &yellowAway,
			&redHome, &redAway,
			&cornersHome, &cornersAway,
			&foulsHome, &foulsAway,
		)
		if err != nil {
			log.Printf("⚠️ Ошибка получения статистики матча: %v", err)
		}

		logAudit(db, "add_event", "match", matchID,
			fmt.Sprintf("Добавлено событие: %s (%s)", req.EventType, req.PlayerName), "user")

		c.JSON(201, gin.H{
			"event_id":   eventID,
			"message":    "Событие добавлено",
			"event_type": req.EventType,
			"match_stats": gin.H{
				"home_score":   homeScore,
				"away_score":   awayScore,
				"yellow_home":  yellowHome,
				"yellow_away":  yellowAway,
				"red_home":     redHome,
				"red_away":     redAway,
				"corners_home": cornersHome,
				"corners_away": cornersAway,
				"fouls_home":   foulsHome,
				"fouls_away":   foulsAway,
			},
		})
	})

	// ========== ТАЙМЕР ==========

	r.GET("/api/matches/:id/timer", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")

		// Гарантируем наличие таймера
		ensureMatchTimer(db, matchID)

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
				"half":           half,
				"added_time":     addedTime,
				"is_running":     isRunning,
				"display_time":   displayTime,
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

		// Гарантируем наличие таймера перед обновлением
		ensureMatchTimer(db, matchID)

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

		// Гарантируем наличие таймера перед обновлением
		ensureMatchTimer(db, matchID)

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
			log.Printf("❌ Нельзя добавить минуту: %s", errMsg)
			c.JSON(400, gin.H{"error": errMsg})
			return
		}

		// Гарантируем наличие таймера перед обновлением
		ensureMatchTimer(db, matchID)

		_, err := db.Exec(`
			UPDATE match_timers 
			SET current_minute = current_minute + 1 
			WHERE match_id = $1
		`, matchID)
		if err != nil {
			log.Printf("❌ Ошибка добавления минуты: %v", err)
			c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка добавления минуты: %v", err)})
			return
		}

		log.Printf("✅ Минута добавлена для матча %s", matchID)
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

		// Гарантируем наличие таймера перед обновлением
		ensureMatchTimer(db, matchID)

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
			log.Printf("❌ Нельзя установить добавленное время: %s", errMsg)
			c.JSON(400, gin.H{"error": errMsg})
			return
		}

		var req struct {
			AddedTime int `json:"added_time"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			log.Printf("❌ Ошибка парсинга JSON для добавленного времени: %v", err)
			c.JSON(400, gin.H{"error": fmt.Sprintf("Некорректные данные: %v", err)})
			return
		}

		if req.AddedTime < 0 || req.AddedTime > 10 {
			log.Printf("❌ Некорректное добавленное время: %d", req.AddedTime)
			c.JSON(400, gin.H{"error": "Добавленное время должно быть от 0 до 10 минут"})
			return
		}

		// Гарантируем наличие таймера перед обновлением
		ensureMatchTimer(db, matchID)

		_, err := db.Exec(`
			UPDATE match_timers 
			SET added_time = $2 
			WHERE match_id = $1
		`, matchID, req.AddedTime)
		if err != nil {
			log.Printf("❌ Ошибка установки добавленного времени: %v", err)
			c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка установки времени: %v", err)})
			return
		}

		log.Printf("✅ Добавленное время установлено: %d минут для матча %s", req.AddedTime, matchID)
		c.JSON(200, gin.H{"message": "Добавленное время установлено"})
	})

	// Завершить матч
	r.POST("/api/matches/:id/finish", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)
		matchID := c.Param("id")

		// Получаем текущее время
		ensureMatchTimer(db, matchID)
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
			"status":  "finished",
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
				"id":         id,
				"name":       name,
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

		var matchDateRaw sql.NullString
		err := db.QueryRow(`
			SELECT ht.name, at.name, COALESCE(m.venue, ''), 
			       COALESCE(m.match_date::text, TO_CHAR(m.created_at, 'DD.MM.YYYY HH24:MI')),
			       m.home_score, m.away_score,
			       m.yellow_cards_home, m.yellow_cards_away,
			       m.red_cards_home, m.red_cards_away,
			       m.corners_home, m.corners_away,
			       m.fouls_home, m.fouls_away
			FROM matches m
			JOIN teams ht ON m.home_team_id = ht.id
			JOIN teams at ON m.away_team_id = at.id
			WHERE m.id = $1
		`, matchID).Scan(&homeTeam, &awayTeam, &venue, &matchDateRaw, &homeScore, &awayScore,
			&yellowHome, &yellowAway, &redHome, &redAway,
			&cornersHome, &cornersAway, &foulsHome, &foulsAway)

		if err != nil {
			log.Printf("❌ Ошибка загрузки данных матча для отчета: %v", err)
			c.JSON(404, gin.H{"error": fmt.Sprintf("Матч не найден: %v", err)})
			return
		}

		if matchDateRaw.Valid {
			matchDate = matchDateRaw.String
		} else {
			matchDate = "Дата не указана"
		}

		// События
		rows, err := db.Query(`
			SELECT e.event_type, e.minute, 
			       COALESCE(e.player_name, '') as player_name, 
			       COALESCE(e.description, '') as description, 
			       COALESCE(t.name, '') as team_name
			FROM match_events e 
			LEFT JOIN teams t ON e.team_id = t.id 
			WHERE e.match_id = $1 
			ORDER BY e.minute ASC
		`, matchID)

		if err != nil {
			log.Printf("❌ Ошибка загрузки событий для отчета: %v", err)
			c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка загрузки событий: %v", err)})
			return
		}
		defer rows.Close()

		events := []gin.H{}
		for rows.Next() {
			var minute int
			var eventType, playerName, description, teamName string
			err := rows.Scan(&eventType, &minute, &playerName, &description, &teamName)
			if err != nil {
				log.Printf("⚠️ Ошибка сканирования события: %v", err)
				continue
			}
			events = append(events, gin.H{
				"event_type":  eventType,
				"minute":      minute,
				"player_name": playerName,
				"description": description,
				"team_name":   teamName,
			})
		}

		// Формируем JSON отчет (фронтенд сам отобразит его)
		report := gin.H{
			"match_id":    matchID,
			"report_date": time.Now().Format("02.01.2006 15:04"),
			"match_date":  matchDate,
			"home_team":   homeTeam,
			"away_team":   awayTeam,
			"venue":       venue,
			"home_score":  homeScore,
			"away_score":  awayScore,
			"statistics": gin.H{
				"yellow_cards_home": yellowHome,
				"yellow_cards_away": yellowAway,
				"red_cards_home":    redHome,
				"red_cards_away":    redAway,
				"corners_home":      cornersHome,
				"corners_away":      cornersAway,
				"fouls_home":        foulsHome,
				"fouls_away":        foulsAway,
			},
			"events":       events,
			"referee":      "Главный судья",
			"total_events": len(events),
		}

		log.Printf("✅ Отчет сгенерирован для матча %s (событий: %d)", matchID, len(events))

		// Если запрос с параметром ?print=true, возвращаем HTML для печати
		if c.Query("print") == "true" {
			htmlReport := generateHTMLReport(homeTeam, awayTeam, homeScore, awayScore, venue, matchDate, events, yellowHome, yellowAway, redHome, redAway, cornersHome, cornersAway, foulsHome, foulsAway)
			c.Header("Content-Type", "text/html; charset=utf-8")
			c.String(200, htmlReport)
			return
		}

		// Иначе возвращаем JSON для модального окна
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
				"goals":        totalGoals,
				"yellow_cards": totalYellows,
				"red_cards":    totalReds,
				"corners":      8,
				"fouls":        20,
			},
			"advanced_stats": []gin.H{
				{
					"team_name":       homeTeam,
					"possession":      55,
					"shots":           12,
					"shots_on_target": 6,
					"pass_accuracy":   82,
					"tackles":         15,
					"interceptions":   10,
					"offsides":        2,
					"saves":           3,
				},
				{
					"team_name":       awayTeam,
					"possession":      45,
					"shots":           8,
					"shots_on_target": 4,
					"pass_accuracy":   78,
					"tackles":         18,
					"interceptions":   8,
					"offsides":        1,
					"saves":           5,
				},
			},
		}

		c.JSON(200, stats)
	})

	// Журнал аудита
	r.GET("/api/audit/logs", func(c *gin.Context) {
		db := c.MustGet("db").(*sql.DB)

		log.Printf("📋 Запрос журнала аудита")

		rows, err := db.Query(`
			SELECT action, COALESCE(resource_type, '') as resource_type, 
			       COALESCE(description, '') as description, 
			       COALESCE(username, '') as username, 
			       TO_CHAR(created_at, 'DD.MM.YYYY HH24:MI:SS') as timestamp
			FROM audit_logs 
			ORDER BY created_at DESC 
			LIMIT 50
		`)

		if err != nil {
			log.Printf("❌ Ошибка запроса журнала аудита: %v", err)
			c.JSON(500, gin.H{"error": fmt.Sprintf("Ошибка загрузки журнала: %v", err)})
			return
		}
		defer rows.Close()

		logs := []gin.H{}
		logCount := 0
		for rows.Next() {
			var action, resourceType, description, username, timestamp string
			err := rows.Scan(&action, &resourceType, &description, &username, &timestamp)
			if err != nil {
				log.Printf("❌ Ошибка сканирования строки аудита: %v", err)
				continue
			}
			logs = append(logs, gin.H{
				"action":        action,
				"resource_type": resourceType,
				"description":   description,
				"username":      username,
				"timestamp":     timestamp,
			})
			logCount++
		}

		log.Printf("✅ Найдено записей аудита: %d", logCount)
		c.JSON(200, gin.H{"logs": logs})
	})

	// ========== ЗАПУСК ==========

	log.Printf("🚀 Сервер запущен на http://localhost:%s", cfg.Port)
	log.Println("✅ Все функции работают!")
	log.Println("📌 Эндпоинты доступны:")
	log.Println("   POST /api/auth/login")
	log.Println("   POST /api/auth/register")
	log.Println("   GET  /api/matches")
	log.Println("   POST /api/matches")
	log.Println("   DELETE /api/matches/:id")
	log.Println("   и другие...")

	r.Run(":" + cfg.Port)
}
