package audit

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "time"
)

type AuditAction string

const (
    ActionLogin         AuditAction = "login"
    ActionLogout        AuditAction = "logout"
    ActionMatchCreate   AuditAction = "match_create"
    ActionMatchUpdate   AuditAction = "match_update"
    ActionMatchDelete   AuditAction = "match_delete"
    ActionEventAdd      AuditAction = "event_add"
    ActionEventUpdate   AuditAction = "event_update"
    ActionEventDelete   AuditAction = "event_delete"
    ActionTimerStart    AuditAction = "timer_start"
    ActionTimerPause    AuditAction = "timer_pause"
    ActionTimerEnd      AuditAction = "timer_end"
    ActionTimerAddTime  AuditAction = "timer_add_time"
    ActionPDFGenerate   AuditAction = "pdf_generate"
    ActionSettingsChange AuditAction = "settings_change"
    ActionUserCreate    AuditAction = "user_create"
    ActionUserUpdate    AuditAction = "user_update"
    ActionUserDelete    AuditAction = "user_delete"
)

type AuditLog struct {
    ID          int64           `json:"id"`
    UserID      int64           `json:"user_id"`
    Username    string          `json:"username"`
    Action      AuditAction     `json:"action"`
    ResourceID  string          `json:"resource_id"`
    ResourceType string         `json:"resource_type"`
    Description string          `json:"description"`
    OldData     json.RawMessage `json:"old_data,omitempty"`
    NewData     json.RawMessage `json:"new_data,omitempty"`
    IPAddress   string          `json:"ip_address"`
    UserAgent   string          `json:"user_agent"`
    Timestamp   time.Time       `json:"timestamp"`
}

type Auditor struct {
    db *sql.DB
}

func NewAuditor(db *sql.DB) *Auditor {
    return &Auditor{db: db}
}

func (a *Auditor) Log(action AuditAction, userID int64, username, resourceID, resourceType, description, ipAddress, userAgent string, oldData, newData interface{}) error {
    var oldDataJSON, newDataJSON []byte
    var err error

    if oldData != nil {
        oldDataJSON, err = json.Marshal(oldData)
        if err != nil {
            return fmt.Errorf("ошибка маршалинга oldData: %v", err)
        }
    }

    if newData != nil {
        newDataJSON, err = json.Marshal(newData)
        if err != nil {
            return fmt.Errorf("ошибка маршалинга newData: %v", err)
        }
    }

    query := `
        INSERT INTO audit_logs (
            user_id, username, action, resource_id, resource_type,
            description, old_data, new_data, ip_address, user_agent, timestamp
        ) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
    `

    _, err = a.db.Exec(query,
        userID,
        username,
        string(action),
        resourceID,
        resourceType,
        description,
        oldDataJSON,
        newDataJSON,
        ipAddress,
        userAgent,
        time.Now(),
    )

    if err != nil {
        return fmt.Errorf("ошибка записи аудита: %v", err)
    }

    log.Printf("📝 Аудит: %s - %s (пользователь: %s)", action, description, username)
    return nil
}

func (a *Auditor) GetLogs(filter Filter) ([]AuditLog, error) {
    query := `
        SELECT id, user_id, username, action, resource_id, resource_type,
               description, old_data, new_data, ip_address, user_agent, timestamp
        FROM audit_logs
        WHERE 1=1
    `

    args := []interface{}{}
    argCount := 1

    if filter.UserID != nil {
        query += fmt.Sprintf(" AND user_id = $%d", argCount)
        args = append(args, *filter.UserID)
        argCount++
    }

    if filter.Action != nil {
        query += fmt.Sprintf(" AND action = $%d", argCount)
        args = append(args, *filter.Action)
        argCount++
    }

    if filter.ResourceType != nil {
        query += fmt.Sprintf(" AND resource_type = $%d", argCount)
        args = append(args, *filter.ResourceType)
        argCount++
    }

    if filter.ResourceID != nil {
        query += fmt.Sprintf(" AND resource_id = $%d", argCount)
        args = append(args, *filter.ResourceID)
        argCount++
    }

    if filter.StartDate != nil {
        query += fmt.Sprintf(" AND timestamp >= $%d", argCount)
        args = append(args, *filter.StartDate)
        argCount++
    }

    if filter.EndDate != nil {
        query += fmt.Sprintf(" AND timestamp <= $%d", argCount)
        args = append(args, *filter.EndDate)
        argCount++
    }

    if filter.Username != nil {
        query += fmt.Sprintf(" AND username ILIKE $%d", argCount)
        args = append(args, "%"+*filter.Username+"%")
        argCount++
    }

    query += " ORDER BY timestamp DESC"

    if filter.Limit != nil {
        query += fmt.Sprintf(" LIMIT $%d", argCount)
        args = append(args, *filter.Limit)
        argCount++
    }

    if filter.Offset != nil {
        query += fmt.Sprintf(" OFFSET $%d", argCount)
        args = append(args, *filter.Offset)
    }

    rows, err := a.db.Query(query, args...)
    if err != nil {
        return nil, fmt.Errorf("ошибка запроса аудита: %v", err)
    }
    defer rows.Close()

    logs := []AuditLog{}
    for rows.Next() {
        var logEntry AuditLog
        var oldData, newData []byte
        
        err := rows.Scan(
            &logEntry.ID,
            &logEntry.UserID,
            &logEntry.Username,
            &logEntry.Action,
            &logEntry.ResourceID,
            &logEntry.ResourceType,
            &logEntry.Description,
            &oldData,
            &newData,
            &logEntry.IPAddress,
            &logEntry.UserAgent,
            &logEntry.Timestamp,
        )
        
        if err != nil {
            return nil, fmt.Errorf("ошибка сканирования записи аудита: %v", err)
        }
        
        logEntry.OldData = oldData
        logEntry.NewData = newData
        logs = append(logs, logEntry)
    }

    return logs, nil
}

type Filter struct {
    UserID       *int64        `json:"user_id"`
    Username     *string       `json:"username"`
    Action       *AuditAction  `json:"action"`
    ResourceID   *string       `json:"resource_id"`
    ResourceType *string       `json:"resource_type"`
    StartDate    *time.Time    `json:"start_date"`
    EndDate      *time.Time    `json:"end_date"`
    Limit        *int          `json:"limit"`
    Offset       *int          `json:"offset"`
}

// Helper functions для частых действий
func (a *Auditor) LogLogin(userID int64, username, ipAddress, userAgent string) error {
    return a.Log(ActionLogin, userID, username, "", "user", "Вход в систему", ipAddress, userAgent, nil, nil)
}

func (a *Auditor) LogMatchEventAdd(userID int64, username string, matchID int, eventType, playerName string, minute int) error {
    description := fmt.Sprintf("Добавлено событие '%s' для игрока '%s' на %d минуте", eventType, playerName, minute)
    return a.Log(ActionEventAdd, userID, username, fmt.Sprintf("%d", matchID), "match_event", description, "", "", nil, nil)
}

func (a *Auditor) LogPDFGenerate(userID int64, username string, matchID int) error {
    description := fmt.Sprintf("Сгенерирован PDF протокол для матча №%d", matchID)
    return a.Log(ActionPDFGenerate, userID, username, fmt.Sprintf("%d", matchID), "match", description, "", "", nil, nil)
}
