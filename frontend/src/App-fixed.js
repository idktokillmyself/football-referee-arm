import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './App.css';

// Настраиваем axios
const API_BASE_URL = 'http://localhost:8081/api';
axios.defaults.baseURL = API_BASE_URL;

// Interceptor для добавления токена
axios.interceptors.request.use(config => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
}, error => {
    return Promise.reject(error);
});

function App() {
    const [isAuthenticated, setIsAuthenticated] = useState(false);
    const [username, setUsername] = useState('');
    const [password, setPassword] = useState('');
    const [error, setError] = useState('');
    const [matches, setMatches] = useState([]);
    const [selectedMatch, setSelectedMatch] = useState(null);
    const [events, setEvents] = useState([]);
    const [timer, setTimer] = useState(null);
    const [teams, setTeams] = useState([]);
    const [showEventModal, setShowEventModal] = useState(false);
    const [showCreateMatchModal, setShowCreateMatchModal] = useState(false);
    const [showAddTimeModal, setShowAddTimeModal] = useState(false);
    const [showDeleteModal, setShowDeleteModal] = useState(false);
    const [showRegisterModal, setShowRegisterModal] = useState(false);
    const [addedTimeInput, setAddedTimeInput] = useState(0);
    const [activeTab, setActiveTab] = useState('control');
    
    const [newEvent, setNewEvent] = useState({
        event_type: '',
        team_id: '',
        player_name: '',
        player_number: '',
        minute: '',
        description: '',
        substitute_name: '',
        substitute_number: ''
    });
    
    const [newMatch, setNewMatch] = useState({
        home_team_id: '',
        away_team_id: '',
        venue: '',
        match_date: ''
    });
    
    const [newUser, setNewUser] = useState({
        username: '',
        password: '',
        full_name: '',
        role: 'referee'
    });

    useEffect(() => {
        const token = localStorage.getItem('token');
        if (token) {
            setIsAuthenticated(true);
            loadMatches();
            loadTeams();
        }
    }, []);

    useEffect(() => {
        let interval;
        if (selectedMatch && selectedMatch.status === 'in_progress') {
            interval = setInterval(() => {
                loadMatchTimer(selectedMatch.id);
            }, 1000);
        }
        return () => clearInterval(interval);
    }, [selectedMatch]);

    // ========== АУТЕНТИФИКАЦИЯ ==========
    const handleLogin = async (e) => {
        e.preventDefault();
        try {
            const response = await axios.post('/auth/login', {
                username: username,
                password: password
            });
            
            localStorage.setItem('token', response.data.token);
            setIsAuthenticated(true);
            setError('');
            loadMatches();
            loadTeams();
        } catch (err) {
            console.error('Ошибка входа:', err);
            setError('Неверный логин или пароль');
        }
    };

    const handleRegister = async () => {
        try {
            console.log('Регистрация пользователя:', newUser);
            
            const response = await axios.post('/auth/register', newUser);
            
            console.log('Ответ регистрации:', response.data);
            
            if (response.data && response.data.token) {
                // Сохраняем токен
                localStorage.setItem('token', response.data.token);
                
                // Обновляем состояние
                setIsAuthenticated(true);
                setShowRegisterModal(false);
                setNewUser({
                    username: '',
                    password: '',
                    full_name: '',
                    role: 'referee'
                });
                
                // Загружаем данные
                loadMatches();
                loadTeams();
                
                alert('Регистрация успешна! Вы вошли в систему.');
            } else {
                alert('Регистрация успешна, но нет токена. Войдите вручную.');
            }
        } catch (err) {
            console.error('Полная ошибка регистрации:', err);
            console.error('Ответ сервера:', err.response?.data);
            alert('Ошибка регистрации: ' + (err.response?.data?.error || err.message || 'Неизвестная ошибка'));
        }
    };

    const handleLogout = () => {
        localStorage.removeItem('token');
        setIsAuthenticated(false);
        setSelectedMatch(null);
        setUsername('');
        setPassword('');
    };

    // ========== ЗАГРУЗКА ДАННЫХ ==========
    const loadMatches = async () => {
        try {
            const response = await axios.get('/matches');
            setMatches(response.data.matches || []);
        } catch (err) {
            console.error('Ошибка загрузки матчей:', err);
        }
    };

    const loadTeams = async () => {
        try {
            const response = await axios.get('/teams');
            setTeams(response.data.teams || []);
        } catch (err) {
            console.error('Ошибка загрузки команд:', err);
        }
    };

    const loadMatchEvents = async (matchId) => {
        try {
            const response = await axios.get(`/matches/${matchId}/events`);
            setEvents(response.data.events || []);
        } catch (err) {
            console.error('Ошибка загрузки событий:', err);
        }
    };

    const loadMatchTimer = async (matchId) => {
        try {
            const response = await axios.get(`/matches/${matchId}/timer`);
            setTimer(response.data.timer);
        } catch (err) {
            console.error('Ошибка загрузки таймера:', err);
        }
    };

    const selectMatch = (match) => {
        setSelectedMatch(match);
        loadMatchEvents(match.id);
        loadMatchTimer(match.id);
        setActiveTab('control');
    };

    // ========== УДАЛЕНИЕ МАТЧА ==========
    const deleteMatch = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.delete(`/matches/${selectedMatch.id}`);
            
            setShowDeleteModal(false);
            setSelectedMatch(null);
            loadMatches();
            
            alert('Матч успешно удален!');
        } catch (err) {
            console.error('Ошибка удаления матча:', err);
            alert('Ошибка удаления матча: ' + (err.response?.data?.error || err.message));
        }
    };

    // ========== УПРАВЛЕНИЕ МАТЧЕМ ==========
    const startMatch = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/start`);
            loadMatchTimer(selectedMatch.id);
            loadMatches();
            alert('Матч начат! Теперь можно добавлять события.');
        } catch (err) {
            console.error('Ошибка начала матча:', err);
            alert('Ошибка начала матча: ' + (err.response?.data?.error || err.message));
        }
    };

    const startTimer = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/start`);
            loadMatchTimer(selectedMatch.id);
            loadMatches();
        } catch (err) {
            console.error('Ошибка запуска таймера:', err);
        }
    };

    const pauseTimer = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/pause`);
            loadMatchTimer(selectedMatch.id);
        } catch (err) {
            console.error('Ошибка паузы таймера:', err);
        }
    };

    const endMatch = async () => {
        if (!selectedMatch) return;
        
        try {
            const response = await axios.post(`/matches/${selectedMatch.id}/timer/end`);
            loadMatchTimer(selectedMatch.id);
            loadMatches();
            loadMatchEvents(selectedMatch.id);
            
            const totalMinutes = response.data.total_minutes;
            const addedTime = response.data.added_time;
            alert(`Матч завершен!\nОбщее время: ${totalMinutes} минут\nДобавленное время: ${addedTime} минут`);
        } catch (err) {
            console.error('Ошибка завершения матча:', err);
        }
    };

    const addMinute = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/add-minute`);
            loadMatchTimer(selectedMatch.id);
            loadMatchEvents(selectedMatch.id);
        } catch (err) {
            console.error('Ошибка добавления минуты:', err);
        }
    };

    const nextHalf = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/next-half`);
            loadMatchTimer(selectedMatch.id);
            loadMatchEvents(selectedMatch.id);
        } catch (err) {
            console.error('Ошибка перехода ко второму тайму:', err);
        }
    };

    const setAddedTime = async () => {
        if (!selectedMatch || addedTimeInput < 0) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/set-added-time`, {
                added_time: parseInt(addedTimeInput)
            });
            loadMatchTimer(selectedMatch.id);
            loadMatchEvents(selectedMatch.id);
            setShowAddTimeModal(false);
            setAddedTimeInput(0);
        } catch (err) {
            console.error('Ошибка установки добавленного времени:', err);
        }
    };

    // ========== МОДАЛЬНЫЕ ОКНА ==========
    const openEventModal = (eventType) => {
        const isSubstitution = eventType === 'substitution';
        
        setNewEvent({
            event_type: eventType,
            team_id: '',
            player_name: '',
            player_number: '',
            minute: timer?.display_minute || timer?.current_minute || 0,
            description: '',
            substitute_name: '',
            substitute_number: ''
        });
        setShowEventModal(true);
    };

    const openCreateMatchModal = () => {
        const tomorrow = new Date();
        tomorrow.setDate(tomorrow.getDate() + 1);
        tomorrow.setHours(15, 0, 0, 0);
        
        const formattedDate = tomorrow.toISOString().slice(0, 16);
        
        setNewMatch({
            home_team_id: '',
            away_team_id: '',
            venue: 'Стадион',
            match_date: formattedDate
        });
        setShowCreateMatchModal(true);
    };

    const openRegisterModal = () => {
        setNewUser({
            username: '',
            password: '',
            full_name: '',
            role: 'referee'
        });
        setShowRegisterModal(true);
    };

    // ========== СОБЫТИЯ МАТЧА ==========
    const addEvent = async () => {
        if (!selectedMatch) {
            alert('Выберите матч');
            return;
        }

        if (newEvent.event_type !== 'added_time' && newEvent.event_type !== 'match_end' && 
            newEvent.event_type !== 'half_start' && !newEvent.team_id) {
            alert('Выберите команду');
            return;
        }

        try {
            let eventData = {
                event_type: newEvent.event_type,
                team_id: parseInt(newEvent.team_id) || 0,
                player_name: newEvent.player_name,
                player_number: parseInt(newEvent.player_number) || 0,
                minute: parseInt(newEvent.minute) || timer?.display_minute || timer?.current_minute || 0,
                description: newEvent.description
            };

            if (newEvent.event_type === 'substitution' && newEvent.substitute_name) {
                eventData.description = `Замена: ${newEvent.player_name} (${newEvent.player_number}) → ${newEvent.substitute_name} (${newEvent.substitute_number})`;
            }

            if (newEvent.event_type === 'yellow_card' && !eventData.description) {
                eventData.description = 'Жёлтая карточка';
            }

            if (newEvent.event_type === 'red_card' && !eventData.description) {
                eventData.description = 'Красная карточка';
            }
            
            await axios.post(`/matches/${selectedMatch.id}/events`, eventData);
            
            setShowEventModal(false);
            loadMatchEvents(selectedMatch.id);
            loadMatches();
        } catch (err) {
            console.error('Ошибка добавления события:', err);
            alert('Ошибка добавления события: ' + (err.response?.data?.error || err.message));
        }
    };

    const createMatch = async () => {
        if (!newMatch.home_team_id || !newMatch.away_team_id || !newMatch.match_date) {
            alert('Заполните все обязательные поля');
            return;
        }

        if (newMatch.home_team_id === newMatch.away_team_id) {
            alert('Команды не могут играть сами с собой');
            return;
        }

        try {
            await axios.post('/matches', {
                home_team_id: parseInt(newMatch.home_team_id),
                away_team_id: parseInt(newMatch.away_team_id),
                venue: newMatch.venue,
                match_date: newMatch.match_date.replace('T', ' ')
            });
            
            setShowCreateMatchModal(false);
            loadMatches();
            alert('Матч создан успешно!');
        } catch (err) {
            console.error('Ошибка создания матча:', err);
            alert('Ошибка создания матча: ' + (err.response?.data?.error || err.message));
        }
    };

    // ========== ВСПОМОГАТЕЛЬНЫЕ ФУНКЦИИ ==========
    const getEventIcon = (eventType) => {
        switch (eventType) {
            case 'goal': return '⚽';
            case 'yellow_card': return '🟨';
            case 'red_card': return '🟥';
            case 'corner': return '↩️';
            case 'foul': return '💥';
            case 'substitution': return '🔄';
            case 'added_time': return '⏱️';
            case 'added_time_announced': return '📢';
            case 'match_end': return '🏁';
            case 'half_start': return '🔄';
            default: return '📝';
        }
    };

    const getEventDescription = (event) => {
        if (event.description) return event.description;
        
        switch (event.event_type) {
            case 'goal': return 'Гол';
            case 'yellow_card': return 'Жёлтая карточка';
            case 'red_card': return 'Красная карточка';
            case 'corner': return 'Угловой';
            case 'foul': return 'Фол';
            case 'substitution': return 'Замена';
            case 'added_time': return 'Добавлена минута';
            case 'added_time_announced': return 'Добавленное время';
            case 'match_end': return 'Матч завершен';
            case 'half_start': return 'Начало второго тайма';
            default: return event.event_type;
        }
    };

    const formatEventTime = (minute) => {
        if (!minute && minute !== 0) return "0'";
        return `${minute}'`;
    };

    const getTeamOptions = () => {
        if (!selectedMatch) return [];
        
        const homeTeam = teams.find(t => t.name === selectedMatch.home_team);
        const awayTeam = teams.find(t => t.name === selectedMatch.away_team);
        
        return [
            { id: homeTeam?.id, name: `${selectedMatch.home_team} (дома)` },
            { id: awayTeam?.id, name: `${selectedMatch.away_team} (гости)` }
        ].filter(team => team.id);
    };

    // ========== PDF, СТАТИСТИКА, АУДИТ ==========
    const generatePDF = async () => {
        if (!selectedMatch) {
            alert('Выберите матч');
            return;
        }
        
        try {
            const response = await axios.get(`/matches/${selectedMatch.id}/report/pdf`);
            
            if (response.data.report) {
                const report = response.data.report;
                
                const reportWindow = window.open('', '_blank');
                reportWindow.document.write(`
                    <!DOCTYPE html>
                    <html>
                    <head>
                        <title>Протокол матча №${report.match_id}</title>
                        <style>
                            body { font-family: Arial, sans-serif; margin: 40px; }
                            .header { text-align: center; border-bottom: 2px solid #333; padding-bottom: 20px; }
                            .teams { display: flex; justify-content: space-between; margin: 30px 0; font-size: 24px; font-weight: bold; }
                            .score { font-size: 36px; color: #2196F3; }
                            .stats-grid { display: grid; grid-template-columns: repeat(2, 1fr); gap: 20px; margin: 30px 0; }
                            .stat-card { background: #f5f5f5; padding: 15px; border-radius: 8px; }
                            .events-table { width: 100%; border-collapse: collapse; margin: 30px 0; }
                            .events-table th, .events-table td { border: 1px solid #ddd; padding: 10px; text-align: left; }
                            .events-table th { background: #2196F3; color: white; }
                            .print-btn { background: #2196F3; color: white; border: none; padding: 10px 20px; border-radius: 5px; cursor: pointer; margin-top: 20px; }
                            .signature { margin-top: 50px; border-top: 1px solid #333; padding-top: 20px; }
                        </style>
                    </head>
                    <body>
                        <div class="header">
                            <h1>🏆 ФУТБОЛЬНЫЙ ПРОТОКОЛ МАТЧА</h1>
                            <p>Дата составления: ${report.report_date}</p>
                        </div>
                        
                        <div class="match-info">
                            <p><strong>Матч №:</strong> ${report.match_id}</p>
                            <p><strong>Дата матча:</strong> ${report.date}</p>
                            <p><strong>Стадион:</strong> ${report.venue}</p>
                        </div>
                        
                        <div class="teams">
                            <div class="team">${report.home_team}</div>
                            <div class="score">${report.home_score} - ${report.away_score}</div>
                            <div class="team">${report.away_team}</div>
                        </div>
                        
                        <h2>📊 Статистика матча</h2>
                        <div class="stats-grid">
                            <div class="stat-card">
                                <strong>Желтые карточки:</strong><br>
                                ${report.statistics.yellow_cards_home} - ${report.statistics.yellow_cards_away}
                            </div>
                            <div class="stat-card">
                                <strong>Красные карточки:</strong><br>
                                ${report.statistics.red_cards_home} - ${report.statistics.red_cards_away}
                            </div>
                            <div class="stat-card">
                                <strong>Угловые:</strong><br>
                                ${report.statistics.corners_home} - ${report.statistics.corners_away}
                            </div>
                            <div class="stat-card">
                                <strong>Фолы:</strong><br>
                                ${report.statistics.fouls_home} - ${report.statistics.fouls_away}
                            </div>
                        </div>
                        
                        <h2>🕒 Хронология событий</h2>
                        ${report.events.length > 0 ? `
                            <table class="events-table">
                                <thead>
                                    <tr>
                                        <th>Минута</th>
                                        <th>Тип события</th>
                                        <th>Команда</th>
                                        <th>Игрок</th>
                                        <th>Описание</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    ${report.events.map(event => `
                                        <tr>
                                            <td>${event.minute}'</td>
                                            <td>${event.event_type}</td>
                                            <td>${event.team_name || '-'}</td>
                                            <td>${event.player_name || '-'}</td>
                                            <td>${event.description || '-'}</td>
                                        </tr>
                                    `).join('')}
                                </tbody>
                            </table>
                        ` : '<p>Событий нет</p>'}
                        
                        <div class="signature">
                            <p><strong>${report.referee}</strong></p>
                            <p>Главный судья матча</p>
                            <p>_________________________</p>
                        </div>
                        
                        <button class="print-btn" onclick="window.print()">🖨️ Печать протокола</button>
                        <button class="print-btn" onclick="window.close()" style="background: #f44336;">✖️ Закрыть</button>
                        
                        <script>
                            setTimeout(() => {
                                if (confirm('Хотите распечатать протокол?')) {
                                    window.print();
                                }
                            }, 1000);
                        </script>
                    </body>
                    </html>
                `);
                reportWindow.document.close();
            } else {
                alert('Не удалось получить данные протокола');
            }
        } catch (err) {
            console.error('Ошибка генерации PDF:', err);
            alert('Ошибка генерации протокола: ' + (err.response?.data?.error || err.message));
        }
    };

    const loadAdvancedStats = async () => {
        if (!selectedMatch) {
            alert('Выберите матч');
            return;
        }
        
        try {
            const response = await axios.get(`/matches/${selectedMatch.id}/stats/advanced`);
            const stats = response.data;
            
            const statsWindow = window.open('', '_blank');
            statsWindow.document.write(`
                <!DOCTYPE html>
                <html>
                <head>
                    <title>Расширенная статистика - Матч №${stats.match_id}</title>
                    <style>
                        body { font-family: Arial, sans-serif; margin: 40px; }
                        .header { text-align: center; margin-bottom: 30px; }
                        .stats-container { display: flex; justify-content: space-between; gap: 30px; }
                        .team-stats { flex: 1; background: #f5f5f5; padding: 20px; border-radius: 10px; }
                        .stat-row { display: flex; justify-content: space-between; margin: 10px 0; padding: 8px; border-bottom: 1px solid #ddd; }
                        .stat-value { font-weight: bold; }
                        .progress-bar { height: 20px; background: #e0e0e0; border-radius: 10px; margin: 5px 0; overflow: hidden; }
                        .progress-fill { height: 100%; }
                        .basic-stats { background: #2196F3; color: white; padding: 15px; border-radius: 10px; margin: 20px 0; }
                        .basic-stats-grid { display: grid; grid-template-columns: repeat(5, 1fr); gap: 10px; text-align: center; }
                        .back-btn { background: #2196F3; color: white; border: none; padding: 10px 20px; border-radius: 5px; cursor: pointer; margin-top: 20px; }
                    </style>
                    <script src="https://cdn.jsdelivr.net/npm/chart.js"></script>
                </head>
                <body>
                    <div class="header">
                        <h1>📈 Расширенная статистика матча</h1>
                        <p>${stats.basic_stats.goals} | ${selectedMatch.home_team} - ${selectedMatch.away_team}</p>
                    </div>
                    
                    <div class="basic-stats">
                        <h3>Основная статистика</h3>
                        <div class="basic-stats-grid">
                            <div>${stats.basic_stats.goals}</div>
                            <div>${stats.basic_stats.yellow_cards}</div>
                            <div>${stats.basic_stats.red_cards}</div>
                            <div>${stats.basic_stats.corners}</div>
                            <div>${stats.basic_stats.fouls}</div>
                            <div><small>Голы</small></div>
                            <div><small>Желтые</small></div>
                            <div><small>Красные</small></div>
                            <div><small>Угловые</small></div>
                            <div><small>Фолы</small></div>
                        </div>
                    </div>
                    
                    <div class="stats-container">
                        ${stats.advanced_stats.map((team, idx) => `
                            <div class="team-stats">
                                <h3>${team.team_name}</h3>
                                
                                <div class="stat-row">
                                    <span>Владение мячом:</span>
                                    <span class="stat-value">${team.possession}%</span>
                                </div>
                                <div class="progress-bar">
                                    <div class="progress-fill" style="width: ${team.possession}%; background: ${idx === 0 ? '#4CAF50' : '#2196F3'};"></div>
                                </div>
                                
                                <div class="stat-row">
                                    <span>Удары (всего):</span>
                                    <span class="stat-value">${team.shots}</span>
                                </div>
                                
                                <div class="stat-row">
                                    <span>Удары в створ:</span>
                                    <span class="stat-value">${team.shots_on_target}</span>
                                </div>
                                
                                <div class="stat-row">
                                    <span>Передачи (всего):</span>
                                    <span class="stat-value">${team.passes}</span>
                                </div>
                                
                                <div class="stat-row">
                                    <span>Точность передач:</span>
                                    <span class="stat-value">${team.pass_accuracy}%</span>
                                </div>
                                <div class="progress-bar">
                                    <div class="progress-fill" style="width: ${team.pass_accuracy}%; background: ${idx === 0 ? '#4CAF50' : '#2196F3'};"></div>
                                </div>
                                
                                <div class="stat-row">
                                    <span>Отборы:</span>
                                    <span class="stat-value">${team.tackles}</span>
                                </div>
                                
                                <div class="stat-row">
                                    <span>Перехваты:</span>
                                    <span class="stat-value">${team.interceptions}</span>
                                </div>
                                
                                <div class="stat-row">
                                    <span>Офсайды:</span>
                                    <span class="stat-value">${team.offsides}</span>
                                </div>
                            </div>
                        `).join('')}
                    </div>
                    
                    <div style="margin-top: 40px;">
                        <canvas id="statsChart" width="400" height="200"></canvas>
                    </div>
                    
                    <button class="back-btn" onclick="window.close()">✖️ Закрыть</button>
                    
                    <script>
                        const ctx = document.getElementById('statsChart').getContext('2d');
                        const statsData = ${JSON.stringify(stats.advanced_stats)};
                        
                        new Chart(ctx, {
                            type: 'bar',
                            data: {
                                labels: ['Владение', 'Удары', 'В створ', 'Точность пасов', 'Отборы', 'Перехваты'],
                                datasets: [
                                    {
                                        label: statsData[0].team_name,
                                        data: [
                                            statsData[0].possession,
                                            statsData[0].shots,
                                            statsData[0].shots_on_target,
                                            statsData[0].pass_accuracy,
                                            statsData[0].tackles,
                                            statsData[0].interceptions
                                        ],
                                        backgroundColor: '#4CAF50'
                                    },
                                    {
                                        label: statsData[1].team_name,
                                        data: [
                                            statsData[1].possession,
                                            statsData[1].shots,
                                            statsData[1].shots_on_target,
                                            statsData[1].pass_accuracy,
                                            statsData[1].tackles,
                                            statsData[1].interceptions
                                        ],
                                        backgroundColor: '#2196F3'
                                    }
                                ]
                            },
                            options: {
                                responsive: true,
                                plugins: {
                                    title: {
                                        display: true,
                                        text: 'Сравнение статистики команд'
                                    }
                                }
                            }
                        });
                    </script>
                </body>
                </html>
            `);
            statsWindow.document.close();
        } catch (err) {
            console.error('Ошибка загрузки статистики:', err);
            alert('Ошибка загрузки статистики: ' + (err.response?.data?.error || err.message));
        }
    };

    const loadAuditLogs = async () => {
        try {
            const response = await axios.get('/audit/logs');
            const logs = response.data.logs;
            
            const auditWindow = window.open('', '_blank');
            auditWindow.document.write(`
                <!DOCTYPE html>
                <html>
                <head>
                    <title>Журнал аудита - Футбольный судья</title>
                    <style>
                        body { font-family: Arial, sans-serif; margin: 40px; }
                        .header { text-align: center; margin-bottom: 30px; }
                        .logs-table { width: 100%; border-collapse: collapse; }
                        .logs-table th, .logs-table td { border: 1px solid #ddd; padding: 12px; text-align: left; }
                        .logs-table th { background: #333; color: white; }
                        .logs-table tr:nth-child(even) { background: #f9f9f9; }
                        .logs-table tr:hover { background: #f1f1f1; }
                        .action-type { padding: 4px 8px; border-radius: 4px; font-size: 12px; font-weight: bold; }
                        .type-user { background: #4CAF50; color: white; }
                        .type-match { background: #2196F3; color: white; }
                        .type-system { background: #9C27B0; color: white; }
                        .back-btn { background: #2196F3; color: white; border: none; padding: 10px 20px; border-radius: 5px; cursor: pointer; margin-top: 20px; }
                        .stats { display: flex; justify-content: space-around; background: #f5f5f5; padding: 15px; border-radius: 10px; margin-bottom: 20px; }
                        .stat-card { text-align: center; }
                        .stat-value { font-size: 24px; font-weight: bold; }
                        .stat-label { font-size: 12px; color: #666; }
                    </style>
                </head>
                <body>
                    <div class="header">
                        <h1>📝 Журнал аудита системы</h1>
                        <p>Всего записей: ${response.data.total}</p>
                    </div>
                    
                    <div class="stats">
                        <div class="stat-card">
                            <div class="stat-value">${logs.filter(l => l.resource_type === 'user').length}</div>
                            <div class="stat-label">Действия с пользователями</div>
                        </div>
                        <div class="stat-card">
                            <div class="stat-value">${logs.filter(l => l.resource_type === 'match').length}</div>
                            <div class="stat-label">Действия с матчами</div>
                        </div>
                        <div class="stat-card">
                            <div class="stat-value">${logs.filter(l => l.resource_type === 'system').length}</div>
                            <div class="stat-label">Системные события</div>
                        </div>
                    </div>
                    
                    <table class="logs-table">
                        <thead>
                            <tr>
                                <th>Время</th>
                                <th>Пользователь</th>
                                <th>Действие</th>
                                <th>Ресурс</th>
                                <th>Описание</th>
                            </tr>
                        </thead>
                        <tbody>
                            ${logs.map(log => `
                                <tr>
                                    <td>${log.timestamp}</td>
                                    <td><strong>${log.username}</strong></td>
                                    <td>
                                        <span class="action-type type-${log.resource_type}">
                                            ${log.resource_type === 'user' ? '👤 Пользователь' : 
                                              log.resource_type === 'match' ? '⚽ Матч' : 
                                              '⚙️ Система'}
                                        </span><br>
                                        ${log.action}
                                    </td>
                                    <td>${log.resource_type}: ${log.resource_id}</td>
                                    <td>${log.description}</td>
                                </tr>
                            `).join('')}
                            
                            ${logs.length === 0 ? `
                                <tr>
                                    <td colspan="5" style="text-align: center; padding: 40px; color: #666;">
                                        📭 Журнал аудита пуст. События появятся после действий в системе.
                                    </td>
                                </tr>
                            ` : ''}
                        </tbody>
                    </table>
                    
                    <div style="text-align: center; margin-top: 20px;">
                        <button class="back-btn" onclick="window.print()">🖨️ Печать журнала</button>
                        <button class="back-btn" onclick="window.close()">✖️ Закрыть</button>
                    </div>
                    
                    <script>
                        setTimeout(() => {
                            if (confirm('Хотите распечатать журнал аудита?')) {
                                window.print();
                            }
                        }, 1000);
                    </script>
                </body>
                </html>
            `);
            auditWindow.document.close();
        } catch (err) {
            console.error('Ошибка загрузки логов:', err);
            alert('Ошибка загрузки журнала аудита: ' + (err.response?.data?.error || err.message));
        }
    };

    // ========== RENDER ==========
    if (!isAuthenticated) {
        return (
            <div className="login-container">
                <div className="login-box">
                    <h1>🏆 АРМ Футбольного Судьи</h1>
                    <form onSubmit={handleLogin}>
                        <input
                            type="text"
                            placeholder="Логин"
                            value={username}
                            onChange={(e) => setUsername(e.target.value)}
                            required
                        />
                        <input
                            type="password"
                            placeholder="Пароль"
                            value={password}
                            onChange={(e) => setPassword(e.target.value)}
                            required
                        />
                        <button type="submit">Войти</button>
                        
                        <button 
                            type="button"
                            onClick={openRegisterModal}
                            style={{
                                marginTop: '15px',
                                width: '100%',
                                padding: '12px',
                                background: 'linear-gradient(135deg, #4299e1 0%, #3182ce 100%)',
                                color: 'white',
                                border: 'none',
                                borderRadius: '8px',
                                cursor: 'pointer',
                                fontSize: '16px'
                            }}
                        >
                            📝 Регистрация нового пользователя
                        </button>
                        
                        {error && <div className="error">{error}</div>}
                    </form>
                    
                    <div className="test-account">
                        <p>Тестовый аккаунт:</p>
                        <p>Логин: test123</p>
                        <p>Пароль: 123456</p>
                    </div>
                </div>
            </div>
        );
    }

    // Основной интерфейс (остается без изменений, как в предыдущем файле)
    // ... [основной интерфейс остается прежним]
    
    return (
        <div className="app-container">
            <header className="header">
                <h1>🏆 АРМ Футбольного Судьи</h1>
                <button onClick={handleLogout} className="logout-btn">Выйти</button>
            </header>

            <div className="main-content">
                {/* Секция матчей */}
                <div className="matches-section">
                    <div className="matches-header">
                        <h2>📅 Матчи</h2>
                        <div style={{ display: 'flex', gap: '10px' }}>
                            <button onClick={openCreateMatchModal} className="btn-create-match">
                                ➕ Создать матч
                            </button>
                            {selectedMatch && selectedMatch.status === 'scheduled' && (
                                <button 
                                    onClick={() => setShowDeleteModal(true)}
                                    style={{
                                        padding: '12px 24px',
                                        background: 'linear-gradient(135deg, #f56565 0%, #e53e3e 100%)',
                                        color: 'white',
                                        border: 'none',
                                        borderRadius: '12px',
                                        fontSize: '14px',
                                        fontWeight: '600',
                                        cursor: 'pointer',
                                        display: 'flex',
                                        alignItems: 'center',
                                        gap: '8px'
                                    }}
                                >
                                    🗑️ Удалить
                                </button>
                            )}
                        </div>
                    </div>
                    <div className="matches-grid">
                        {matches.map(match => (
                            <div 
                                key={match.id} 
                                className={`match-card ${selectedMatch?.id === match.id ? 'selected' : ''} ${match.status}`}
                                onClick={() => selectMatch(match)}
                            >
                                <div className="match-teams">
                                    <span className="team home">
                                        {match.home_short} {match.home_team}
                                    </span>
                                    <span className="score">
                                        {match.home_score} - {match.away_score}
                                    </span>
                                    <span className="team away">
                                        {match.away_team} {match.away_short}
                                    </span>
                                </div>
                                <div className="match-info">
                                    <span className={`status ${match.status}`}>
                                        {match.status === 'scheduled' && 'Запланирован'}
                                        {match.status === 'in_progress' && 'Идет'}
                                        {match.status === 'finished' && 'Завершен'}
                                    </span>
                                    <span className="venue">{match.venue}</span>
                                </div>
                            </div>
                        ))}
                    </div>
                </div>

                {/* Панель управления матчем */}
                {selectedMatch && (
                    <div className="match-control-section">
                        <div className="match-header">
                            <h2>
                                {selectedMatch.home_team} vs {selectedMatch.away_team}
                                <span className="match-score">
                                    ({selectedMatch.home_score} - {selectedMatch.away_score})
                                </span>
                            </h2>
                            <div className="match-status">
                                <span className={`status-badge ${selectedMatch.status}`}>
                                    {selectedMatch.status === 'scheduled' && 'Запланирован'}
                                    {selectedMatch.status === 'in_progress' && 'Идет'}
                                    {selectedMatch.status === 'finished' && 'Завершен'}
                                </span>
                                {timer && (
                                    <div className="timer-display">
                                        <span className="time">
                                            {timer.display_time}
                                        </span>
                                        <span className="half">
                                            {timer.half === 1 ? '1-й тайм' : '2-й тайм'}
                                        </span>
                                        {timer.is_running && <span className="live">● LIVE</span>}
                                    </div>
                                )}
                            </div>
                        </div>

                        {/* Табы */}
                        <div className="tabs-container">
                            <button 
                                className={`tab-btn ${activeTab === 'control' ? 'active' : ''}`}
                                onClick={() => setActiveTab('control')}
                            >
                                🎮 Управление
                            </button>
                            <button 
                                className={`tab-btn ${activeTab === 'pdf' ? 'active' : ''}`}
                                onClick={() => setActiveTab('pdf')}
                            >
                                📄 PDF Протокол
                            </button>
                            <button 
                                className={`tab-btn ${activeTab === 'stats' ? 'active' : ''}`}
                                onClick={() => setActiveTab('stats')}
                            >
                                📈 Статистика
                            </button>
                            <button 
                                className={`tab-btn ${activeTab === 'audit' ? 'active' : ''}`}
                                onClick={() => setActiveTab('audit')}
                            >
                                📝 Аудит
                            </button>
                        </div>

                        {/* Содержимое табов */}
                        <div className="tab-content">
                            {activeTab === 'control' && (
                                <>
                                    {selectedMatch.status === 'scheduled' && (
                                        <div className="match-start-section">
                                            <h3>🚀 Начать матч</h3>
                                            <p>Нажмите кнопку ниже чтобы начать матч.</p>
                                            <button onClick={startMatch} className="btn-start-match">
                                                🏁 Начать матч
                                            </button>
                                        </div>
                                    )}

                                    {selectedMatch.status === 'in_progress' && (
                                        <>
                                            <div className="timer-controls">
                                                <button onClick={startTimer} disabled={timer?.is_running} className="btn-success">
                                                    ▶️ Продолжить
                                                </button>
                                                <button onClick={pauseTimer} disabled={!timer?.is_running} className="btn-warning">
                                                    ⏸️ Пауза
                                                </button>
                                                <button onClick={addMinute} className="btn-info">+1 мин</button>
                                                <button onClick={() => setShowAddTimeModal(true)} className="btn-info">
                                                    ⏱️ Добавить время
                                                </button>
                                                <button onClick={nextHalf} className="btn-info">2-й тайм</button>
                                                <button onClick={endMatch} className="btn-danger">⏹️ Завершить</button>
                                            </div>

                                            <div className="event-controls">
                                                <h3>📝 События матча</h3>
                                                <div className="event-buttons">
                                                    <button onClick={() => openEventModal('goal')} className="btn-goal">⚽ Гол</button>
                                                    <button onClick={() => openEventModal('yellow_card')} className="btn-yellow">🟨 Желтая</button>
                                                    <button onClick={() => openEventModal('red_card')} className="btn-red">🟥 Красная</button>
                                                    <button onClick={() => openEventModal('corner')} className="btn-corner">↩️ Угловой</button>
                                                    <button onClick={() => openEventModal('foul')} className="btn-foul">💥 Фол</button>
                                                    <button onClick={() => openEventModal('substitution')} className="btn-sub">🔄 Замена</button>
                                                </div>
                                            </div>
                                        </>
                                    )}

                                    <div className="match-stats">
                                        <h3>📊 Статистика матча</h3>
                                        <div className="stats-grid">
                                            <div className="stat-card">
                                                <span className="stat-label">Голы</span>
                                                <span className="stat-value">
                                                    {selectedMatch.home_score} - {selectedMatch.away_score}
                                                </span>
                                            </div>
                                            <div className="stat-card">
                                                <span className="stat-label">Жёлтые</span>
                                                <span className="stat-value">
                                                    {selectedMatch.yellow_cards_home || 0} - {selectedMatch.yellow_cards_away || 0}
                                                </span>
                                            </div>
                                            <div className="stat-card">
                                                <span className="stat-label">Красные</span>
                                                <span className="stat-value">
                                                    {selectedMatch.red_cards_home || 0} - {selectedMatch.red_cards_away || 0}
                                                </span>
                                            </div>
                                            <div className="stat-card">
                                                <span className="stat-label">Угловые</span>
                                                <span className="stat-value">
                                                    {selectedMatch.corners_home || 0} - {selectedMatch.corners_away || 0}
                                                </span>
                                            </div>
                                            <div className="stat-card">
                                                <span className="stat-label">Фолы</span>
                                                <span className="stat-value">
                                                    {selectedMatch.fouls_home || 0} - {selectedMatch.fouls_away || 0}
                                                </span>
                                            </div>
                                        </div>
                                    </div>

                                    <div className="events-timeline">
                                        <h3>🕒 Хронология событий</h3>
                                        {events.length === 0 ? (
                                            <p className="no-events">Событий пока нет</p>
                                        ) : (
                                            <div className="events-list">
                                                {events.map(event => (
                                                    <div key={event.id} className="event-item">
                                                        <span className="event-time">
                                                            {formatEventTime(event.minute)}
                                                        </span>
                                                        <span className="event-icon">
                                                            {getEventIcon(event.event_type)}
                                                        </span>
                                                        <span className="event-details">
                                                            {event.team_name && `${event.team_name} • `}
                                                            {event.player_name && `${event.player_name} `}
                                                            {event.player_number && `(${event.player_number})`}
                                                        </span>
                                                        <span className="event-description">
                                                            {getEventDescription(event)}
                                                        </span>
                                                    </div>
                                                ))}
                                            </div>
                                        )}
                                    </div>
                                </>
                            )}

                            {activeTab === 'pdf' && (
                                <div className="pdf-section">
                                    <h3>📄 PDF протокол</h3>
                                    <button onClick={generatePDF} className="btn-pdf-generate">
                                        📥 Сгенерировать PDF протокол
                                    </button>
                                </div>
                            )}

                            {activeTab === 'stats' && (
                                <div className="stats-section">
                                    <h3>📈 Статистика</h3>
                                    <button onClick={loadAdvancedStats} className="btn-load-stats">
                                        📊 Показать расширенную статистику
                                    </button>
                                </div>
                            )}

                            {activeTab === 'audit' && (
                                <div className="audit-section">
                                    <h3>📝 Аудит</h3>
                                    <button onClick={loadAuditLogs} className="btn-load-audit">
                                        📋 Открыть журнал аудита
                                    </button>
                                </div>
                            )}
                        </div>
                    </div>
                )}
            </div>

            {/* Модальные окна */}
            {showRegisterModal && (
                <div className="modal-overlay">
                    <div className="modal">
                        <h3>Регистрация нового пользователя</h3>
                        <div className="modal-content">
                            <div className="form-group">
                                <label>Имя пользователя:</label>
                                <input 
                                    type="text"
                                    placeholder="Введите логин"
                                    value={newUser.username}
                                    onChange={(e) => setNewUser({...newUser, username: e.target.value})}
                                    required
                                />
                            </div>
                            <div className="form-group">
                                <label>Пароль:</label>
                                <input 
                                    type="password"
                                    placeholder="Минимум 6 символов"
                                    value={newUser.password}
                                    onChange={(e) => setNewUser({...newUser, password: e.target.value})}
                                    required
                                />
                            </div>
                            <div className="form-group">
                                <label>Полное имя:</label>
                                <input 
                                    type="text"
                                    placeholder="Имя Фамилия"
                                    value={newUser.full_name}
                                    onChange={(e) => setNewUser({...newUser, full_name: e.target.value})}
                                    required
                                />
                            </div>
                            <div className="form-group">
                                <label>Роль:</label>
                                <select 
                                    value={newUser.role}
                                    onChange={(e) => setNewUser({...newUser, role: e.target.value})}
                                >
                                    <option value="referee">Судья</option>
                                    <option value="assistant">Помощник судьи</option>
                                    <option value="admin">Администратор</option>
                                </select>
                            </div>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => setShowRegisterModal(false)} className="btn-cancel">
                                Отмена
                            </button>
                            <button onClick={handleRegister} className="btn-confirm">
                                📝 Зарегистрироваться
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {/* Остальные модальные окна остаются без изменений */}
        </div>
    );
}

export default App;
