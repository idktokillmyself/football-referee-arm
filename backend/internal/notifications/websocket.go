package notifications

import (
    "log"
    "net/http"
    "sync"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/gorilla/websocket"
)

var (
    upgrader = websocket.Upgrader{
        CheckOrigin: func(r *http.Request) bool {
            return true // В продакшене нужно ограничить
        },
    }
    
    clients   = make(map[*websocket.Conn]bool)
    clientsMu sync.Mutex
)

type Notification struct {
    Type      string      `json:"type"`
    Message   string      `json:"message"`
    Data      interface{} `json:"data,omitempty"`
    Timestamp time.Time   `json:"timestamp"`
    MatchID   int         `json:"match_id,omitempty"`
}

func WebSocketHandler(c *gin.Context) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Printf("WebSocket upgrade error: %v", err)
        return
    }
    defer conn.Close()

    // Регистрируем клиента
    clientsMu.Lock()
    clients[conn] = true
    clientsMu.Unlock()

    log.Printf("✅ Новый WebSocket клиент подключен. Всего клиентов: %d", len(clients))

    // Отправляем приветственное сообщение
    welcomeMsg := Notification{
        Type:      "system",
        Message:   "Подключено к системе уведомлений",
        Timestamp: time.Now(),
    }
    conn.WriteJSON(welcomeMsg)

    // Читаем сообщения от клиента (для поддержания соединения)
    for {
        var msg map[string]interface{}
        if err := conn.ReadJSON(&msg); err != nil {
            log.Printf("WebSocket read error: %v", err)
            
            clientsMu.Lock()
            delete(clients, conn)
            clientsMu.Unlock()
            
            log.Printf("🔌 Клиент отключен. Осталось клиентов: %d", len(clients))
            break
        }
        
        // Обработка ping/pong
        if msg["type"] == "ping" {
            conn.WriteJSON(map[string]string{"type": "pong"})
        }
    }
}

// SendNotification отправляет уведомление всем подключенным клиентам
func SendNotification(notif Notification) {
    clientsMu.Lock()
    defer clientsMu.Unlock()

    if len(clients) == 0 {
        return
    }

    log.Printf("📢 Отправка уведомления: %s (клиентов: %d)", notif.Type, len(clients))

    for client := range clients {
        err := client.WriteJSON(notif)
        if err != nil {
            log.Printf("Ошибка отправки уведомления: %v", err)
            client.Close()
            delete(clients, client)
        }
    }
}

// SendMatchEvent отправляет уведомление о событии матча
func SendMatchEvent(matchID int, eventType, message string, data interface{}) {
    notif := Notification{
        Type:      "match_event",
        Message:   message,
        Data:      data,
        Timestamp: time.Now(),
        MatchID:   matchID,
    }
    
    SendNotification(notif)
}

// SendGoal отправляет уведомление о голе
func SendGoal(matchID int, team, player string, minute, scoreHome, scoreAway int) {
    SendMatchEvent(matchID, "goal", "⚽ ГОЛ!", map[string]interface{}{
        "team":      team,
        "player":    player,
        "minute":    minute,
        "score":     map[string]int{"home": scoreHome, "away": scoreAway},
        "sound":     "goal",
    })
}

// SendCard отправляет уведомление о карточке
func SendCard(matchID int, cardType, team, player string, minute int) {
    var message, sound string
    if cardType == "yellow_card" {
        message = "🟨 ЖЁЛТАЯ КАРТОЧКА"
        sound = "yellow_card"
    } else {
        message = "🟥 КРАСНАЯ КАРТОЧКА"
        sound = "red_card"
    }
    
    SendMatchEvent(matchID, "card", message, map[string]interface{}{
        "team":      team,
        "player":    player,
        "minute":    minute,
        "card_type": cardType,
        "sound":     sound,
    })
}

// SendSubstitution отправляет уведомление о замене
func SendSubstitution(matchID int, team, playerOut, playerIn string, minute int) {
    SendMatchEvent(matchID, "substitution", "🔄 ЗАМЕНА", map[string]interface{}{
        "team":        team,
        "player_out":  playerOut,
        "player_in":   playerIn,
        "minute":      minute,
        "sound":       "substitution",
    })
}

// SendMatchStart отправляет уведомление о начале матча
func SendMatchStart(matchID int, homeTeam, awayTeam string) {
    SendNotification(Notification{
        Type:      "match_start",
        Message:   "🏁 МАТЧ НАЧАЛСЯ!",
        Data:      map[string]string{"home_team": homeTeam, "away_team": awayTeam},
        Timestamp: time.Now(),
        MatchID:   matchID,
    })
}

// SendMatchEnd отправляет уведомление о завершении матча
func SendMatchEnd(matchID int, homeTeam, awayTeam string, scoreHome, scoreAway int) {
    SendNotification(Notification{
        Type:      "match_end",
        Message:   "🏁 МАТЧ ЗАВЕРШЁН!",
        Data: map[string]interface{}{
            "home_team": homeTeam,
            "away_team": awayTeam,
            "score":     map[string]int{"home": scoreHome, "away": scoreAway},
        },
        Timestamp: time.Now(),
        MatchID:   matchID,
    })
}

// SendImportantEvent отправляет уведомление о важном событии
func SendImportantEvent(matchID int, eventType, message string) {
    var icon string
    switch eventType {
    case "penalty":
        icon = "🎯"
    case "free_kick":
        icon = "🥅"
    case "offside":
        icon = "🚩"
    case "var_review":
        icon = "📺"
    case "injury":
        icon = "🏥"
    default:
        icon = "📢"
    }
    
    SendMatchEvent(matchID, "important", icon+" "+message, map[string]interface{}{
        "event_type": eventType,
        "sound":      "important",
    })
}
