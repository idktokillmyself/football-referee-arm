package pdf

import (
    "bytes"
    "fmt"
    "html/template"
    "io/ioutil"
    "log"
    "os"
    "path/filepath"
    "time"

    "github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

type MatchReportData struct {
    MatchID       int
    HomeTeam      string
    AwayTeam      string
    HomeScore     int
    AwayScore     int
    Venue         string
    MatchDate     string
    Status        string
    Events        []MatchEvent
    Stats         MatchStats
    RefereeName   string
    ReportDate    string
    TotalMinutes  int
}

type MatchEvent struct {
    Minute        int
    EventType     string
    Team          string
    Player        string
    PlayerNumber  int
    Description   string
    Icon          string
}

type MatchStats struct {
    YellowCardsHome  int
    YellowCardsAway  int
    RedCardsHome     int
    RedCardsAway     int
    CornersHome      int
    CornersAway      int
    FoulsHome        int
    FoulsAway        int
    ShotsHome        int
    ShotsAway        int
    ShotsOnTargetHome int
    ShotsOnTargetAway int
    PossessionHome   int
    PossessionAway   int
}

func GenerateMatchReportPDF(data MatchReportData) ([]byte, error) {
    // Создаем HTML-шаблон
    tmpl := `
    <!DOCTYPE html>
    <html>
    <head>
        <meta charset="UTF-8">
        <title>Протокол матча №{{.MatchID}}</title>
        <style>
            body { font-family: Arial, sans-serif; margin: 40px; }
            .header { text-align: center; margin-bottom: 30px; border-bottom: 2px solid #333; padding-bottom: 20px; }
            .match-info { display: flex; justify-content: space-between; margin-bottom: 30px; }
            .teams { text-align: center; font-size: 24px; margin: 20px 0; }
            .score { font-size: 36px; font-weight: bold; margin: 10px 0; }
            .stats-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 20px; margin: 30px 0; }
            .stat-card { border: 1px solid #ddd; padding: 15px; border-radius: 5px; }
            .events-table { width: 100%; border-collapse: collapse; margin-top: 20px; }
            .events-table th, .events-table td { border: 1px solid #ddd; padding: 10px; text-align: left; }
            .events-table th { background-color: #f4f4f4; }
            .event-icon { font-size: 18px; margin-right: 5px; }
            .footer { margin-top: 50px; text-align: center; font-size: 12px; color: #666; }
            .signatures { display: flex; justify-content: space-between; margin-top: 60px; }
            .signature { width: 200px; text-align: center; border-top: 1px solid #000; padding-top: 10px; }
        </style>
    </head>
    <body>
        <div class="header">
            <h1>🏆 ФУТБОЛЬНЫЙ ПРОТОКОЛ МАТЧА</h1>
            <p>Официальный протокол матча №{{.MatchID}}</p>
        </div>
        
        <div class="match-info">
            <div>
                <strong>Дата матча:</strong> {{.MatchDate}}<br>
                <strong>Статус:</strong> {{.Status}}<br>
                <strong>Общее время:</strong> {{.TotalMinutes}} минут
            </div>
            <div>
                <strong>Стадион:</strong> {{.Venue}}<br>
                <strong>Судья:</strong> {{.RefereeName}}<br>
                <strong>Дата отчета:</strong> {{.ReportDate}}
            </div>
        </div>
        
        <div class="teams">
            <div style="font-size: 20px; margin-bottom: 10px;">
                {{.HomeTeam}} vs {{.AwayTeam}}
            </div>
            <div class="score">{{.HomeScore}} - {{.AwayScore}}</div>
        </div>
        
        <h3>📊 Статистика матча</h3>
        <div class="stats-grid">
            <div class="stat-card">
                <strong>Жёлтые карточки:</strong><br>
                {{.HomeTeam}}: {{.Stats.YellowCardsHome}}<br>
                {{.AwayTeam}}: {{.Stats.YellowCardsAway}}
            </div>
            <div class="stat-card">
                <strong>Красные карточки:</strong><br>
                {{.HomeTeam}}: {{.Stats.RedCardsHome}}<br>
                {{.AwayTeam}}: {{.Stats.RedCardsAway}}
            </div>
            <div class="stat-card">
                <strong>Угловые:</strong><br>
                {{.HomeTeam}}: {{.Stats.CornersHome}}<br>
                {{.AwayTeam}}: {{.Stats.CornersAway}}
            </div>
            <div class="stat-card">
                <strong>Фолы:</strong><br>
                {{.HomeTeam}}: {{.Stats.FoulsHome}}<br>
                {{.AwayTeam}}: {{.Stats.FoulsAway}}
            </div>
            <div class="stat-card">
                <strong>Удары:</strong><br>
                {{.HomeTeam}}: {{.Stats.ShotsHome}} ({{.Stats.ShotsOnTargetHome}} в створ)<br>
                {{.AwayTeam}}: {{.Stats.ShotsAway}} ({{.Stats.ShotsOnTargetAway}} в створ)
            </div>
            <div class="stat-card">
                <strong>Владение мячом:</strong><br>
                {{.HomeTeam}}: {{.Stats.PossessionHome}}%<br>
                {{.AwayTeam}}: {{.Stats.PossessionAway}}%
            </div>
        </div>
        
        <h3>🕒 Хронология событий</h3>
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
            <tbody>
                {{range .Events}}
                <tr>
                    <td>{{.Minute}}'</td>
                    <td><span class="event-icon">{{.Icon}}</span> {{getEventName .EventType}}</td>
                    <td>{{.Team}}</td>
                    <td>{{if .Player}}{{.Player}} {{if gt .PlayerNumber 0}}({{.PlayerNumber}}){{end}}{{end}}</td>
                    <td>{{.Description}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>
        
        <div class="signatures">
            <div class="signature">
                <p>Главный судья</p>
                <p>_______________________</p>
                <p>{{.RefereeName}}</p>
            </div>
            <div class="signature">
                <p>Представитель лиги</p>
                <p>_______________________</p>
                <p>(ФИО)</p>
            </div>
        </div>
        
        <div class="footer">
            <p>Сгенерировано автоматически системой АРМ Футбольного Судьи</p>
            <p>© {{year}} Football Referee ARM v1.0</p>
        </div>
    </body>
    </html>`

    // Функции для шаблона
    funcMap := template.FuncMap{
        "getEventName": getEventName,
        "year": func() int { return time.Now().Year() },
    }

    // Парсим шаблон
    t, err := template.New("report").Funcs(funcMap).Parse(tmpl)
    if err != nil {
        return nil, fmt.Errorf("ошибка парсинга шаблона: %v", err)
    }

    // Генерируем HTML
    var htmlBuffer bytes.Buffer
    if err := t.Execute(&htmlBuffer, data); err != nil {
        return nil, fmt.Errorf("ошибка генерации HTML: %v", err)
    }

    // Создаем временный HTML файл
    tempDir := os.TempDir()
    htmlFile := filepath.Join(tempDir, fmt.Sprintf("match_report_%d.html", data.MatchID))
    if err := ioutil.WriteFile(htmlFile, htmlBuffer.Bytes(), 0644); err != nil {
        return nil, fmt.Errorf("ошибка записи HTML файла: %v", err)
    }
    defer os.Remove(htmlFile)

    // Генерируем PDF
    pdfg, err := wkhtmltopdf.NewPDFGenerator()
    if err != nil {
        return nil, fmt.Errorf("ошибка создания PDF генератора: %v", err)
    }

    pdfg.AddPage(wkhtmltopdf.NewPage(htmlFile))
    pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)
    pdfg.Dpi.Set(300)
    pdfg.Orientation.Set(wkhtmltopdf.OrientationPortrait)
    pdfg.MarginTop.Set(15)
    pdfg.MarginBottom.Set(15)
    pdfg.MarginLeft.Set(15)
    pdfg.MarginRight.Set(15)

    if err := pdfg.Create(); err != nil {
        return nil, fmt.Errorf("ошибка генерации PDF: %v", err)
    }

    log.Printf("✅ PDF сгенерирован для матча №%d", data.MatchID)
    return pdfg.Bytes(), nil
}

func getEventName(eventType string) string {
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
    case "added_time":
        return "Добавленное время"
    case "match_end":
        return "Конец матча"
    case "half_start":
        return "Начало тайма"
    default:
        return eventType
    }
}
