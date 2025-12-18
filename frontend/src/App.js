import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './App.css';

// Настройка axios
axios.defaults.baseURL = 'http://localhost:8081/api';
axios.interceptors.request.use(config => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
});

// Интерцептор для обработки ошибок
axios.interceptors.response.use(
    response => response,
    error => {
        if (error.response?.status === 400) {
            const errorMsg = error.response.data?.error || 'Ошибка запроса';
            alert(`❌ ${errorMsg}`);
        } else if (error.response?.status === 401) {
            localStorage.removeItem('token');
            window.location.reload();
        } else if (error.response?.status === 403) {
            alert('🔒 У вас нет прав для этого действия');
        }
        return Promise.reject(error);
    }
);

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
    const [user, setUser] = useState(null);
    const [loading, setLoading] = useState(false);
    const [reportContent, setReportContent] = useState(null);
    const [showReportModal, setShowReportModal] = useState(false);
    const [statsContent, setStatsContent] = useState(null);
    const [showStatsModal, setShowStatsModal] = useState(false);
    const [auditLogs, setAuditLogs] = useState([]);
    const [showAuditModal, setShowAuditModal] = useState(false);
    const [notification, setNotification] = useState({ show: false, message: '', type: 'info' });
    
    const [newEvent, setNewEvent] = useState({
        event_type: '',
        team_id: '',
        player_name: '',
        player_number: '',
        minute: '',
        description: ''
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

    // Показать уведомление
    const showNotification = (message, type = 'info') => {
        setNotification({ show: true, message, type });
        setTimeout(() => {
            setNotification({ show: false, message: '', type: 'info' });
        }, 3000);
    };

    useEffect(() => {
        const token = localStorage.getItem('token');
        if (token) {
            setIsAuthenticated(true);
            loadUserData();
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

    const loadUserData = () => {
        const token = localStorage.getItem('token');
        if (token && token.startsWith('test_jwt_token_')) {
            const userId = token.replace('test_jwt_token_', '');
            setUser({
                id: parseInt(userId),
                username: 'user' + userId,
                full_name: 'Пользователь ' + userId,
                role: 'referee'
            });
        }
    };

    const handleLogin = async (e) => {
        e.preventDefault();
        setLoading(true);
        setError('');
        
        try {
            const response = await axios.post('/auth/login', {
                username: username.trim(),
                password: password
            });
            
            localStorage.setItem('token', response.data.token);
            setIsAuthenticated(true);
            setUser(response.data.user);
            setUsername('');
            setPassword('');
            loadMatches();
            loadTeams();
            showNotification('✅ Вход выполнен успешно!', 'success');
        } catch (err) {
            setError('Неверный логин или пароль');
        } finally {
            setLoading(false);
        }
    };

    const handleRegister = async () => {
        if (!newUser.username.trim() || !newUser.password || !newUser.full_name.trim()) {
            showNotification('❌ Заполните все поля', 'error');
            return;
        }
        
        if (newUser.password.length < 6) {
            showNotification('❌ Пароль не менее 6 символов', 'error');
            return;
        }
        
        setLoading(true);
        
        try {
            const response = await axios.post('/auth/register', {
                username: newUser.username.trim(),
                password: newUser.password,
                full_name: newUser.full_name.trim(),
                role: newUser.role
            });
            
            if (response.data.token) {
                localStorage.setItem('token', response.data.token);
                setIsAuthenticated(true);
                setUser(response.data.user);
                setShowRegisterModal(false);
                setNewUser({ username: '', password: '', full_name: '', role: 'referee' });
                loadMatches();
                loadTeams();
                showNotification('✅ Регистрация успешна! Добро пожаловать!', 'success');
            }
        } catch (err) {
            showNotification(`❌ ${err.response?.data?.error || 'Ошибка регистрации'}`, 'error');
        } finally {
            setLoading(false);
        }
    };

    const handleLogout = () => {
        if (window.confirm('Выйти из системы?')) {
            localStorage.removeItem('token');
            setIsAuthenticated(false);
            setSelectedMatch(null);
            setUser(null);
            showNotification('👋 Вы вышли из системы', 'info');
        }
    };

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
            // Если таймер не найден, создаем пустой таймер для отображения
            if (err.response?.status === 404) {
                setTimer({
                    current_minute: 0,
                    display_minute: 0,
                    half: 1,
                    added_time: 0,
                    is_running: false,
                    display_time: '00:00'
                });
            }
        }
    };

    const selectMatch = async (match) => {
        setSelectedMatch(match);
        await loadMatchEvents(match.id);
        await loadMatchTimer(match.id);
        setActiveTab('control');
        showNotification(`📋 Выбран матч: ${match.home_team} vs ${match.away_team}`, 'info');
    };

    const deleteMatch = async () => {
        if (!selectedMatch) return;
        
        try {
            const response = await axios.delete(`/matches/${selectedMatch.id}`);
            setShowDeleteModal(false);
            setSelectedMatch(null);
            loadMatches();
            showNotification('✅ Матч успешно удален!', 'success');
        } catch (err) {
            console.error('Ошибка удаления матча:', err);
        }
    };

    const startMatch = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/start`);
            await loadMatches();
            await loadMatchTimer(selectedMatch.id);
            
            // Обновляем выбранный матч с актуальными данными
            const updatedMatches = await axios.get('/matches');
            const updatedMatch = updatedMatches.data.matches.find(m => m.id === selectedMatch.id);
            if (updatedMatch) {
                setSelectedMatch(updatedMatch);
            } else {
                setSelectedMatch({...selectedMatch, status: 'in_progress'});
            }
            
            showNotification('⚽ Матч начат!', 'success');
        } catch (err) {
            console.error('Ошибка начала матча:', err);
            showNotification(`❌ Ошибка начала матча: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const pauseTimer = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/pause`);
            await loadMatchTimer(selectedMatch.id);
            showNotification('⏸️ Таймер приостановлен', 'info');
        } catch (err) {
            console.error('Ошибка паузы таймера:', err);
            showNotification(`❌ Ошибка: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const endMatch = async () => {
        if (!selectedMatch || !window.confirm('Завершить матч?')) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/finish`);
            await loadMatches();
            await loadMatchEvents(selectedMatch.id);
            await loadMatchTimer(selectedMatch.id);
            
            const updatedMatches = await axios.get('/matches');
            const updatedMatch = updatedMatches.data.matches.find(m => m.id === selectedMatch.id);
            if (updatedMatch) {
                setSelectedMatch(updatedMatch);
                showNotification(`🏁 Матч завершен! Счет: ${updatedMatch.home_score} - ${updatedMatch.away_score}`, 'success');
            } else {
                showNotification('🏁 Матч завершен!', 'success');
            }
        } catch (err) {
            console.error('Ошибка завершения матча:', err);
            showNotification(`❌ Ошибка: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const addMinute = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/add-minute`);
            await loadMatchTimer(selectedMatch.id);
            showNotification('⏩ Добавлена 1 минута', 'success');
        } catch (err) {
            console.error('Ошибка добавления минуты:', err);
            showNotification(`❌ Ошибка: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const nextHalf = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/next-half`);
            await loadMatchTimer(selectedMatch.id);
            await loadMatchEvents(selectedMatch.id);
            showNotification('🔄 Второй тайм начат', 'success');
        } catch (err) {
            console.error('Ошибка перехода ко второму тайму:', err);
            showNotification(`❌ Ошибка: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const setAddedTime = async () => {
        if (!selectedMatch) return;
        
        const timeValue = parseInt(addedTimeInput);
        if (isNaN(timeValue) || timeValue < 0 || timeValue > 10) {
            showNotification('❌ Добавленное время должно быть от 0 до 10 минут', 'error');
            return;
        }
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/set-added-time`, {
                added_time: timeValue
            });
            await loadMatchTimer(selectedMatch.id);
            setShowAddTimeModal(false);
            showNotification(`⏱️ Добавлено время: ${timeValue} мин.`, 'success');
            setAddedTimeInput(0);
        } catch (err) {
            console.error('Ошибка установки добавленного времени:', err);
            showNotification(`❌ Ошибка: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const openEventModal = (eventType) => {
        if (!selectedMatch) {
            showNotification('⚠️ Сначала выберите матч', 'warning');
            return;
        }
        
        // ПРОВЕРКА: Матч не завершен
        if (selectedMatch.status === 'finished') {
            showNotification('❌ Матч завершен. Добавление событий невозможно.', 'error');
            return;
        }
        
        setNewEvent({
            event_type: eventType,
            team_id: '',
            player_name: '',
            player_number: '',
            minute: timer?.display_minute || timer?.current_minute || 0,
            description: ''
        });
        setShowEventModal(true);
    };

    const openCreateMatchModal = () => {
        const tomorrow = new Date();
        tomorrow.setDate(tomorrow.getDate() + 1);
        tomorrow.setHours(15, 0, 0, 0);
        
        setNewMatch({
            home_team_id: '',
            away_team_id: '',
            venue: 'Стадион',
            match_date: tomorrow.toISOString().slice(0, 16)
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

    const addEvent = async () => {
        if (!selectedMatch) {
            showNotification('⚠️ Выберите матч', 'warning');
            return;
        }

        // ПРОВЕРКА: Матч не завершен
        if (selectedMatch.status === 'finished') {
            showNotification('❌ Матч завершен. Добавление событий невозможно.', 'error');
            return;
        }

        if (newEvent.event_type !== 'added_time' && newEvent.event_type !== 'match_end' && 
            newEvent.event_type !== 'half_start' && !newEvent.team_id) {
            showNotification('❌ Выберите команду', 'error');
            return;
        }

        try {
            let eventData = {
                event_type: newEvent.event_type,
                team_id: parseInt(newEvent.team_id) || null,
                player_name: newEvent.player_name,
                player_number: parseInt(newEvent.player_number) || 0,
                minute: parseInt(newEvent.minute) || timer?.display_minute || timer?.current_minute || 0,
                description: newEvent.description
            };

            if (newEvent.event_type === 'yellow_card' && !eventData.description) {
                eventData.description = 'Жёлтая карточка';
            }

            if (newEvent.event_type === 'red_card' && !eventData.description) {
                eventData.description = 'Красная карточка';
            }
            
            const response = await axios.post(`/matches/${selectedMatch.id}/events`, eventData);
            
            setShowEventModal(false);
            
            // Обновляем данные матча из ответа сервера
            if (response.data.match_stats) {
                const stats = response.data.match_stats;
                setSelectedMatch({
                    ...selectedMatch,
                    home_score: stats.home_score !== undefined ? stats.home_score : selectedMatch.home_score,
                    away_score: stats.away_score !== undefined ? stats.away_score : selectedMatch.away_score,
                    yellow_cards_home: stats.yellow_home !== undefined ? stats.yellow_home : selectedMatch.yellow_cards_home,
                    yellow_cards_away: stats.yellow_away !== undefined ? stats.yellow_away : selectedMatch.yellow_cards_away,
                    red_cards_home: stats.red_home !== undefined ? stats.red_home : selectedMatch.red_cards_home,
                    red_cards_away: stats.red_away !== undefined ? stats.red_away : selectedMatch.red_cards_away,
                    corners_home: stats.corners_home !== undefined ? stats.corners_home : selectedMatch.corners_home,
                    corners_away: stats.corners_away !== undefined ? stats.corners_away : selectedMatch.corners_away,
                    fouls_home: stats.fouls_home !== undefined ? stats.fouls_home : selectedMatch.fouls_home,
                    fouls_away: stats.fouls_away !== undefined ? stats.fouls_away : selectedMatch.fouls_away,
                });
            }
            
            await loadMatchEvents(selectedMatch.id);
            await loadMatches();
            
            // Обновляем выбранный матч из обновленного списка
            const updatedMatches = await axios.get('/matches');
            const updatedMatch = updatedMatches.data.matches.find(m => m.id === selectedMatch.id);
            if (updatedMatch) {
                setSelectedMatch(updatedMatch);
            }
            
            // Проверяем, не преобразовалась ли желтая в красную
            if (response.data.event_type === 'red_card') {
                showNotification('🟥 Игрок удален (вторая желтая карточка)!', 'warning');
            } else {
                showNotification('✅ Событие добавлено успешно', 'success');
            }
            
            // Сбрасываем форму события
            setNewEvent({
                event_type: '',
                team_id: '',
                player_name: '',
                player_number: '',
                minute: '',
                description: ''
            });
            
            if (selectedMatch.status === 'scheduled') {
                await startMatch();
            }
        } catch (err) {
            console.error('Ошибка добавления события:', err);
            showNotification(`❌ Ошибка: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const createMatch = async () => {
        if (!newMatch.home_team_id || !newMatch.away_team_id || !newMatch.match_date) {
            showNotification('❌ Заполните все поля', 'error');
            return;
        }

        if (newMatch.home_team_id === newMatch.away_team_id) {
            showNotification('❌ Команды не могут играть сами с собой', 'error');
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
            await loadMatches();
            showNotification('✅ Матч создан успешно!', 'success');
        } catch (err) {
            console.error('Ошибка создания матча:', err);
        }
    };

    const getEventIcon = (eventType) => {
        switch (eventType) {
            case 'goal': return '⚽';
            case 'yellow_card': return '🟨';
            case 'red_card': return '🟥';
            case 'corner': return '↩️';
            case 'foul': return '💥';
            case 'substitution': return '🔄';
            case 'added_time': return '⏱️';
            case 'match_end': return '🏁';
            case 'match_start': return '▶️';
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
            case 'match_end': return 'Матч завершен';
            case 'match_start': return 'Начало матча';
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

    const generatePDF = async () => {
        if (!selectedMatch) {
            showNotification('⚠️ Выберите матч', 'warning');
            return;
        }
        
        try {
            const response = await axios.get(`/matches/${selectedMatch.id}/report/pdf`);
            setReportContent(response.data.report);
            setShowReportModal(true);
        } catch (err) {
            console.error('Ошибка генерации протокола:', err);
            showNotification(`❌ Ошибка загрузки отчета: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const loadAdvancedStats = async () => {
        if (!selectedMatch) {
            showNotification('⚠️ Выберите матч', 'warning');
            return;
        }
        
        try {
            const response = await axios.get(`/matches/${selectedMatch.id}/stats/advanced`);
            setStatsContent(response.data);
            setShowStatsModal(true);
            showNotification('📈 Расширенная статистика загружена', 'success');
        } catch (err) {
            console.error('Ошибка загрузки статистики:', err);
            showNotification(`❌ Ошибка загрузки статистики: ${err.response?.data?.error || err.message}`, 'error');
        }
    };

    const loadAuditLogs = async () => {
        try {
            const response = await axios.get('/audit/logs');
            setAuditLogs(response.data.logs);
            setShowAuditModal(true);
        } catch (err) {
            console.error('Ошибка загрузки журнала аудита:', err);
        }
    };

    if (!isAuthenticated) {
        return (
            <div className="login-container">
                <div className="login-box">
                    <h1>🏆 АРМ Футбольного Судьи</h1>
                    <p style={{ textAlign: 'center', color: '#5f6368', marginBottom: '24px' }}>
                        Профессиональная система управления футбольными матчами
                    </p>
                    
                    <form onSubmit={handleLogin}>
                        <input
                            type="text"
                            placeholder="Введите логин"
                            value={username}
                            onChange={(e) => setUsername(e.target.value)}
                            required
                            disabled={loading}
                        />
                        <input
                            type="password"
                            placeholder="Введите пароль"
                            value={password}
                            onChange={(e) => setPassword(e.target.value)}
                            required
                            disabled={loading}
                        />
                        <button type="submit" disabled={loading}>
                            {loading ? '⏳ Вход...' : '🔐 Войти в систему'}
                        </button>
                        
                        <button 
                            type="button"
                            onClick={openRegisterModal}
                            className="register-btn"
                            disabled={loading}
                        >
                            📝 Создать новый аккаунт
                        </button>
                        
                        {error && <div className="error">{error}</div>}
                    </form>
                </div>

                {showRegisterModal && (
                    <div className="modal-overlay">
                        <div className="modal">
                            <div className="modal-header">
                                <h3>Создание нового аккаунта</h3>
                                <button 
                                    onClick={() => setShowRegisterModal(false)}
                                    className="close-btn"
                                    disabled={loading}
                                >
                                    ×
                                </button>
                            </div>
                            <div className="modal-content">
                                <div className="form-group">
                                    <label>Имя пользователя *</label>
                                    <input 
                                        type="text"
                                        placeholder="Придумайте логин"
                                        value={newUser.username}
                                        onChange={(e) => setNewUser({...newUser, username: e.target.value})}
                                        required
                                        disabled={loading}
                                    />
                                </div>
                                <div className="form-group">
                                    <label>Пароль *</label>
                                    <input 
                                        type="password"
                                        placeholder="Не менее 6 символов"
                                        value={newUser.password}
                                        onChange={(e) => setNewUser({...newUser, password: e.target.value})}
                                        required
                                        disabled={loading}
                                    />
                                </div>
                                <div className="form-group">
                                    <label>Полное имя *</label>
                                    <input 
                                        type="text"
                                        placeholder="Имя Фамилия"
                                        value={newUser.full_name}
                                        onChange={(e) => setNewUser({...newUser, full_name: e.target.value})}
                                        required
                                        disabled={loading}
                                    />
                                </div>
                                <div className="form-group">
                                    <label>Роль</label>
                                    <select 
                                        value={newUser.role}
                                        onChange={(e) => setNewUser({...newUser, role: e.target.value})}
                                        disabled={loading}
                                    >
                                        <option value="referee">Судья</option>
                                        <option value="assistant">Помощник судьи</option>
                                        <option value="admin">Администратор</option>
                                    </select>
                                </div>
                            </div>
                            <div className="modal-actions">
                                <button 
                                    onClick={() => setShowRegisterModal(false)} 
                                    className="btn-cancel"
                                    disabled={loading}
                                >
                                    Отмена
                                </button>
                                <button 
                                    onClick={handleRegister} 
                                    className="btn-confirm"
                                    disabled={loading}
                                >
                                    {loading ? '⏳ Регистрация...' : '📝 Зарегистрироваться'}
                                </button>
                            </div>
                        </div>
                    </div>
                )}
            </div>
        );
    }

    return (
        <div className="app-container">
            {/* Уведомления */}
            {notification.show && (
                <div className={`notification ${notification.type}`}>
                    {notification.message}
                </div>
            )}
            
            <header className="header">
                <div className="header-left">
                    <h1>🏆 АРМ Футбольного Судьи</h1>
                    {user && (
                        <div className="user-info">
                            <span className="user-name">👤 {user.full_name}</span>
                            <span className="user-role">({user.role === 'referee' ? 'Судья' : 
                                user.role === 'assistant' ? 'Помощник' : 'Администратор'})</span>
                            <span className="user-id">ID: {user.id}</span>
                        </div>
                    )}
                </div>
                <button onClick={handleLogout} className="logout-btn">
                    👋 Выйти
                </button>
            </header>

            <div className="main-content">
                <div className="matches-section">
                    <div className="matches-header">
                        <h2>📅 Мои матчи</h2>
                        <div className="matches-header-buttons">
                            <button onClick={openCreateMatchModal} className="btn-create-match">
                                ➕ Создать
                            </button>
                            <button onClick={loadAuditLogs} className="btn-audit">
                                📝 Аудит
                            </button>
                        </div>
                    </div>
                    <div className="matches-grid">
                        {matches.length > 0 ? (
                            matches.map(match => (
                                <div 
                                    key={match.id} 
                                    className={`match-card ${selectedMatch?.id === match.id ? 'selected' : ''} ${match.status}`}
                                    onClick={() => selectMatch(match)}
                                >
                                    <div className="match-teams">
                                        <span className="team home">
                                            {match.home_team}
                                        </span>
                                        <span className="score">
                                            {match.home_score} - {match.away_score}
                                        </span>
                                        <span className="team away">
                                            {match.away_team}
                                        </span>
                                    </div>
                                    <div className="match-info">
                                        <span className={`status ${match.status}`}>
                                            {match.status === 'scheduled' && '⏱️ Запланирован'}
                                            {match.status === 'in_progress' && '⚽ В процессе'}
                                            {match.status === 'finished' && '🏁 Завершен'}
                                        </span>
                                        <span className="venue">🏟️ {match.venue}</span>
                                    </div>
                                    {match.user_id && match.user_id === user?.id && (
                                        <div className="match-owner">Мой матч</div>
                                    )}
                                </div>
                            ))
                        ) : (
                            <div className="empty-matches">
                                <p>📭 Нет созданных матчей</p>
                                <p>Начните с создания первого матча</p>
                            </div>
                        )}
                    </div>
                </div>

                {selectedMatch ? (
                    <div className="match-control-section">
                        <div className="match-header">
                            <h2>
                                {selectedMatch.home_team} vs {selectedMatch.away_team}
                                <span className="score-badge">
                                    {selectedMatch.home_score} - {selectedMatch.away_score}
                                </span>
                            </h2>
                            <div className="match-status">
                                <span className={`status-badge ${selectedMatch.status}`}>
                                    {selectedMatch.status === 'scheduled' && '⏱️ Запланирован'}
                                    {selectedMatch.status === 'in_progress' && '⚽ В процессе'}
                                    {selectedMatch.status === 'finished' && '🏁 Завершен'}
                                </span>
                                <span className="venue-badge">🏟️ {selectedMatch.venue}</span>
                                
                                {/* Кнопка удаления ТОЛЬКО для запланированных матчей */}
                                {selectedMatch.status === 'scheduled' && (
                                    <button 
                                        onClick={() => setShowDeleteModal(true)}
                                        className="btn-delete-small"
                                        title="Удалить матч"
                                    >
                                        🗑️ Удалить
                                    </button>
                                )}
                            </div>
                        </div>

                        <div className="tabs">
                            <button 
                                className={`tab ${activeTab === 'control' ? 'active' : ''}`}
                                onClick={() => setActiveTab('control')}
                            >
                                🎮 Управление матчем
                            </button>
                            <button 
                                className={`tab ${activeTab === 'events' ? 'active' : ''}`}
                                onClick={() => setActiveTab('events')}
                            >
                                📝 История событий
                            </button>
                            <button 
                                className={`tab ${activeTab === 'reports' ? 'active' : ''}`}
                                onClick={() => setActiveTab('reports')}
                            >
                                📊 Отчеты
                            </button>
                        </div>

                        {activeTab === 'control' && (
                            <div className="tab-content">
                                <div className="timer-section">
                                    {timer ? (
                                        <>
                                            <div className="timer-display">
                                                <div className="timer-time">{timer.display_time || '00:00'}</div>
                                                <div className="timer-info">
                                                    <span className="timer-half">Тайм {timer.half || 1}</span>
                                                    {timer.is_running && <span className="timer-running">▶️ Идет</span>}
                                                    {!timer.is_running && selectedMatch.status === 'in_progress' && <span className="timer-paused">⏸️ Пауза</span>}
                                                </div>
                                            </div>
                                        </>
                                    ) : (
                                        <div className="timer-display">
                                            <div className="timer-time">00:00</div>
                                            <div className="timer-info">
                                                <span className="timer-half">Тайм 1</span>
                                                <span className="timer-paused">⏸️ Ожидание</span>
                                            </div>
                                        </div>
                                    )}
                                    <div className="timer-controls">
                                        {selectedMatch.status === 'scheduled' && (
                                            <button onClick={startMatch} className="btn-start">
                                                ▶️ Начать матч
                                            </button>
                                        )}
                                        {selectedMatch.status === 'in_progress' && (
                                            <>
                                                {timer && (
                                                    <>
                                                        <button onClick={startMatch} className="btn-timer" disabled={timer.is_running}>
                                                            ▶️ Старт
                                                        </button>
                                                        <button onClick={pauseTimer} className="btn-timer" disabled={!timer.is_running}>
                                                            ⏸️ Пауза
                                                        </button>
                                                        <button onClick={addMinute} className="btn-timer">
                                                            ⏩ +1 минута
                                                        </button>
                                                        <button onClick={() => setShowAddTimeModal(true)} className="btn-timer">
                                                            ⏱️ Добавить время
                                                        </button>
                                                        {timer.half === 1 && (
                                                            <button onClick={nextHalf} className="btn-timer">
                                                                🔄 Второй тайм
                                                            </button>
                                                        )}
                                                    </>
                                                )}
                                                <button onClick={endMatch} className="btn-end">
                                                    🏁 Завершить матч
                                                </button>
                                            </>
                                        )}
                                    </div>
                                </div>

                                <div className="quick-events">
                                    <h3>⚽ Быстрые события {selectedMatch.status === 'finished' && <span className="finished-badge">(МАТЧ ЗАВЕРШЕН)</span>}</h3>
                                    <div className="event-buttons">
                                        <button 
                                            onClick={() => openEventModal('goal')} 
                                            className="event-btn goal"
                                            disabled={selectedMatch.status === 'finished'}
                                        >
                                            ⚽ Гол
                                        </button>
                                        <button 
                                            onClick={() => openEventModal('yellow_card')} 
                                            className="event-btn yellow"
                                            disabled={selectedMatch.status === 'finished'}
                                        >
                                            🟨 Желтая карточка
                                        </button>
                                        <button 
                                            onClick={() => openEventModal('red_card')} 
                                            className="event-btn red"
                                            disabled={selectedMatch.status === 'finished'}
                                        >
                                            🟥 Красная карточка
                                        </button>
                                        <button 
                                            onClick={() => openEventModal('corner')} 
                                            className="event-btn corner"
                                            disabled={selectedMatch.status === 'finished'}
                                        >
                                            ↩️ Угловой
                                        </button>
                                        <button 
                                            onClick={() => openEventModal('foul')} 
                                            className="event-btn foul"
                                            disabled={selectedMatch.status === 'finished'}
                                        >
                                            💥 Фол
                                        </button>
                                        <button 
                                            onClick={() => openEventModal('substitution')} 
                                            className="event-btn substitution"
                                            disabled={selectedMatch.status === 'finished'}
                                        >
                                            🔄 Замена
                                        </button>
                                    </div>
                                </div>
                            </div>
                        )}

                        {activeTab === 'events' && (
                            <div className="tab-content">
                                <div className="events-list">
                                    <h3>🕒 Хронология событий</h3>
                                    {events.length > 0 ? (
                                        <div className="events-container">
                                            {events.map(event => (
                                                <div key={event.id} className="event-item">
                                                    <span className="event-time">{formatEventTime(event.minute)}</span>
                                                    <span className="event-icon">{getEventIcon(event.event_type)}</span>
                                                    <span className="event-team">{event.team_name || 'Судья'}</span>
                                                    <span className="event-player">
                                                        {event.player_name} {event.player_number ? `(#${event.player_number})` : ''}
                                                    </span>
                                                    <span className="event-description">{getEventDescription(event)}</span>
                                                </div>
                                            ))}
                                        </div>
                                    ) : (
                                        <p className="no-events">📭 Событий пока нет</p>
                                    )}
                                </div>
                            </div>
                        )}

                        {activeTab === 'reports' && (
                            <div className="tab-content">
                                <div className="reports-section">
                                    <h3>📊 Отчеты и статистика</h3>
                                    <div className="report-buttons">
                                        <button onClick={generatePDF} className="report-btn">
                                            📄 Скачать протокол матча
                                        </button>
                                        <button onClick={loadAdvancedStats} className="report-btn">
                                            📈 Расширенная статистика
                                        </button>
                                    </div>
                                    <div className="current-stats">
                                        <h4>📋 Текущая статистика</h4>
                                        <div className="stats-grid">
                                            <div className="stat-card">
                                                <div className="stat-label">Желтые карточки</div>
                                                <div className="stat-value">
                                                    {selectedMatch.yellow_cards_home || 0} - {selectedMatch.yellow_cards_away || 0}
                                                </div>
                                            </div>
                                            <div className="stat-card">
                                                <div className="stat-label">Красные карточки</div>
                                                <div className="stat-value">
                                                    {selectedMatch.red_cards_home || 0} - {selectedMatch.red_cards_away || 0}
                                                </div>
                                            </div>
                                            <div className="stat-card">
                                                <div className="stat-label">Угловые</div>
                                                <div className="stat-value">
                                                    {selectedMatch.corners_home || 0} - {selectedMatch.corners_away || 0}
                                                </div>
                                            </div>
                                            <div className="stat-card">
                                                <div className="stat-label">Фолы</div>
                                                <div className="stat-value">
                                                    {selectedMatch.fouls_home || 0} - {selectedMatch.fouls_away || 0}
                                                </div>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                            </div>
                        )}
                    </div>
                ) : (
                    <div className="match-control-section empty-state">
                        <div className="empty-content">
                            <div className="empty-icon">⚽</div>
                            <h3>Выберите матч</h3>
                            <p>Для управления матчем выберите его из списка слева или создайте новый</p>
                        </div>
                    </div>
                )}
            </div>

            {/* Модальные окна */}
            {showDeleteModal && (
                <div className="modal-overlay">
                    <div className="modal">
                        <div className="modal-header">
                            <h3>🗑️ Удаление матча</h3>
                            <button onClick={() => setShowDeleteModal(false)} className="close-btn">×</button>
                        </div>
                        <div className="modal-content">
                            <p>Вы уверены, что хотите удалить матч?</p>
                            <div className="match-preview">
                                <strong>{selectedMatch?.home_team} vs {selectedMatch?.away_team}</strong>
                                <p>Статус: {selectedMatch?.status === 'scheduled' ? 'Запланирован' : 
                                    selectedMatch?.status === 'in_progress' ? 'В процессе' : 'Завершен'}</p>
                                <p>Счет: {selectedMatch?.home_score} - {selectedMatch?.away_score}</p>
                            </div>
                            <p className="warning-text">⚠️ Внимание! Это действие нельзя отменить.</p>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => setShowDeleteModal(false)} className="btn-cancel">
                                Отмена
                            </button>
                            <button onClick={deleteMatch} className="btn-danger">
                                🗑️ Да, удалить
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {showEventModal && (
                <div className="modal-overlay">
                    <div className="modal">
                        <div className="modal-header">
                            <h3>Добавить событие</h3>
                            <button onClick={() => setShowEventModal(false)} className="close-btn">×</button>
                        </div>
                        <div className="modal-content">
                            <div className="form-group">
                                <label>Тип события:</label>
                                <select
                                    value={newEvent.event_type}
                                    onChange={(e) => setNewEvent({...newEvent, event_type: e.target.value})}
                                >
                                    <option value="">Выберите тип</option>
                                    <option value="goal">⚽ Гол</option>
                                    <option value="yellow_card">🟨 Желтая карточка</option>
                                    <option value="red_card">🟥 Красная карточка</option>
                                    <option value="corner">↩️ Угловой</option>
                                    <option value="foul">💥 Фол</option>
                                    <option value="substitution">🔄 Замена</option>
                                </select>
                            </div>
                            
                            <div className="form-group">
                                <label>Команда:</label>
                                <select
                                    value={newEvent.team_id}
                                    onChange={(e) => setNewEvent({...newEvent, team_id: e.target.value})}
                                >
                                    <option value="">Выберите команду</option>
                                    {getTeamOptions().map(team => (
                                        <option key={team.id} value={team.id}>{team.name}</option>
                                    ))}
                                </select>
                            </div>
                            
                            <div className="form-group">
                                <label>Игрок:</label>
                                <input
                                    type="text"
                                    placeholder="Фамилия Имя"
                                    value={newEvent.player_name}
                                    onChange={(e) => setNewEvent({...newEvent, player_name: e.target.value})}
                                />
                            </div>
                            
                            <div className="form-group">
                                <label>Номер игрока:</label>
                                <input
                                    type="number"
                                    placeholder="0"
                                    value={newEvent.player_number}
                                    onChange={(e) => setNewEvent({...newEvent, player_number: e.target.value})}
                                />
                            </div>
                            
                            <div className="form-group">
                                <label>Минута:</label>
                                <input
                                    type="number"
                                    placeholder={timer?.display_minute || 0}
                                    value={newEvent.minute}
                                    onChange={(e) => setNewEvent({...newEvent, minute: e.target.value})}
                                />
                            </div>
                            
                            <div className="form-group">
                                <label>Описание:</label>
                                <textarea
                                    placeholder="Дополнительная информация..."
                                    value={newEvent.description}
                                    onChange={(e) => setNewEvent({...newEvent, description: e.target.value})}
                                />
                            </div>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => setShowEventModal(false)} className="btn-cancel">
                                Отмена
                            </button>
                            <button onClick={addEvent} className="btn-confirm">
                                Добавить событие
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {showCreateMatchModal && (
                <div className="modal-overlay">
                    <div className="modal">
                        <div className="modal-header">
                            <h3>Создание нового матча</h3>
                            <button onClick={() => setShowCreateMatchModal(false)} className="close-btn">×</button>
                        </div>
                        <div className="modal-content">
                            <div className="form-group">
                                <label>Домашняя команда:</label>
                                <select
                                    value={newMatch.home_team_id}
                                    onChange={(e) => setNewMatch({...newMatch, home_team_id: e.target.value})}
                                    required
                                >
                                    <option value="">Выберите команду</option>
                                    {teams.map(team => (
                                        <option key={team.id} value={team.id}>{team.name}</option>
                                    ))}
                                </select>
                            </div>
                            
                            <div className="form-group">
                                <label>Гостевая команда:</label>
                                <select
                                    value={newMatch.away_team_id}
                                    onChange={(e) => setNewMatch({...newMatch, away_team_id: e.target.value})}
                                    required
                                >
                                    <option value="">Выберите команду</option>
                                    {teams.map(team => (
                                        <option key={team.id} value={team.id}>{team.name}</option>
                                    ))}
                                </select>
                            </div>
                            
                            <div className="form-group">
                                <label>Стадион:</label>
                                <input
                                    type="text"
                                    placeholder="Название стадиона"
                                    value={newMatch.venue}
                                    onChange={(e) => setNewMatch({...newMatch, venue: e.target.value})}
                                    required
                                />
                            </div>
                            
                            <div className="form-group">
                                <label>Дата и время:</label>
                                <input
                                    type="datetime-local"
                                    value={newMatch.match_date}
                                    onChange={(e) => setNewMatch({...newMatch, match_date: e.target.value})}
                                    required
                                />
                            </div>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => setShowCreateMatchModal(false)} className="btn-cancel">
                                Отмена
                            </button>
                            <button onClick={createMatch} className="btn-confirm">
                                Создать матч
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {showAddTimeModal && (
                <div className="modal-overlay">
                    <div className="modal">
                        <div className="modal-header">
                            <h3>⏱️ Добавленное время</h3>
                            <button onClick={() => setShowAddTimeModal(false)} className="close-btn">×</button>
                        </div>
                        <div className="modal-content">
                            <div className="form-group">
                                <label>Добавленное время (минуты):</label>
                                <input
                                    type="number"
                                    min="0"
                                    max="10"
                                    value={addedTimeInput}
                                    onChange={(e) => setAddedTimeInput(e.target.value)}
                                    placeholder="1-5 минут рекомендуется"
                                />
                            </div>
                            <p className="info-text">Рекомендация ФИФА: 1-5 минут за тайм</p>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => setShowAddTimeModal(false)} className="btn-cancel">
                                Отмена
                            </button>
                            <button onClick={setAddedTime} className="btn-confirm">
                                Установить время
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {showReportModal && reportContent && (
                <div className="modal-overlay report-modal">
                    <div className="modal">
                        <div className="modal-header">
                            <h3>📄 Протокол матча</h3>
                            <button onClick={() => setShowReportModal(false)} className="close-btn">×</button>
                        </div>
                        <div className="modal-content report-content">
                            <div className="report-header">
                                <h2>🏆 ФУТБОЛЬНЫЙ ПРОТОКОЛ МАТЧА</h2>
                                <p><strong>Дата протокола:</strong> {reportContent.report_date}</p>
                                <p><strong>Дата матча:</strong> {reportContent.match_date}</p>
                                <p><strong>Судья:</strong> {reportContent.referee}</p>
                            </div>
                            
                            <div className="teams-score">
                                <div className="team">{reportContent.home_team}</div>
                                <div className="score">{reportContent.home_score} - {reportContent.away_score}</div>
                                <div className="team">{reportContent.away_team}</div>
                            </div>
                            
                            <div className="match-info">
                                <p><strong>Матч №:</strong> {reportContent.match_id} | <strong>Стадион:</strong> {reportContent.venue}</p>
                            </div>
                            
                            <h3>📊 Статистика матча</h3>
                            <div className="stats-grid">
                                <div className="stat-card">
                                    <strong>Желтые карточки:</strong>
                                    <div className="stat-value">{reportContent.statistics.yellow_cards_home} - {reportContent.statistics.yellow_cards_away}</div>
                                </div>
                                <div className="stat-card">
                                    <strong>Красные карточки:</strong>
                                    <div className="stat-value">{reportContent.statistics.red_cards_home} - {reportContent.statistics.red_cards_away}</div>
                                </div>
                                <div className="stat-card">
                                    <strong>Угловые:</strong>
                                    <div className="stat-value">{reportContent.statistics.corners_home} - {reportContent.statistics.corners_away}</div>
                                </div>
                                <div className="stat-card">
                                    <strong>Фолы:</strong>
                                    <div className="stat-value">{reportContent.statistics.fouls_home} - {reportContent.statistics.fouls_away}</div>
                                </div>
                            </div>
                            
                            <h3>🕒 Хронология событий ({reportContent.total_events} событий)</h3>
                            {reportContent.events && reportContent.events.length > 0 ? (
                                <table className="events-table">
                                    <thead>
                                        <tr>
                                            <th>Минута</th>
                                            <th>Тип события</th>
                                            <th>Игрок</th>
                                            <th>Команда</th>
                                            <th>Описание</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {reportContent.events.map((event, idx) => (
                                            <tr key={idx}>
                                                <td><strong>{event.minute}'</strong></td>
                                                <td>{event.event_type}</td>
                                                <td>{event.player_name || '-'}</td>
                                                <td>{event.team_name || '-'}</td>
                                                <td>{event.description || '-'}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            ) : (
                                <p className="no-events">📭 Событий нет</p>
                            )}
                            
                            <div className="signature">
                                <p><strong>{reportContent.referee}</strong></p>
                                <p>Главный судья матча</p>
                                <p>_________________________</p>
                                <p>Дата: {reportContent.report_date}</p>
                            </div>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => window.print()} className="btn-print">
                                🖨️ Печать
                            </button>
                            <button onClick={() => setShowReportModal(false)} className="btn-cancel">
                                Закрыть
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {showStatsModal && statsContent && (
                <div className="modal-overlay stats-modal">
                    <div className="modal">
                        <div className="modal-header">
                            <h3>📈 Расширенная статистика</h3>
                            <button onClick={() => setShowStatsModal(false)} className="close-btn">×</button>
                        </div>
                        <div className="modal-content">
                            <div className="match-header-stats">
                                <h3>{statsContent.teams.home} {statsContent.score.home} - {statsContent.score.away} {statsContent.teams.away}</h3>
                            </div>
                            
                            <div className="basic-stats">
                                <h3>Основная статистика</h3>
                                <div className="basic-stats-grid">
                                    <div>
                                        <div className="stat-value">{statsContent.basic_stats.goals}</div>
                                        <div className="stat-label">Голы</div>
                                    </div>
                                    <div>
                                        <div className="stat-value">{statsContent.basic_stats.yellow_cards}</div>
                                        <div className="stat-label">Желтые</div>
                                    </div>
                                    <div>
                                        <div className="stat-value">{statsContent.basic_stats.red_cards}</div>
                                        <div className="stat-label">Красные</div>
                                    </div>
                                    <div>
                                        <div className="stat-value">{statsContent.basic_stats.corners}</div>
                                        <div className="stat-label">Угловые</div>
                                    </div>
                                    <div>
                                        <div className="stat-value">{statsContent.basic_stats.fouls}</div>
                                        <div className="stat-label">Фолы</div>
                                    </div>
                                </div>
                            </div>
                            
                            <div className="advanced-stats">
                                <h3>Расширенная статистика по командам</h3>
                                <div className="stats-container">
                                    {statsContent.advanced_stats.map((team, idx) => (
                                        <div className="team-stats" key={idx}>
                                            <h4>{team.team_name}</h4>
                                            <div className="stat-row">
                                                <span>Владение мячом</span>
                                                <span className="stat-value">{team.possession}%</span>
                                            </div>
                                            <div className="stat-row">
                                                <span>Удары (всего/в створ)</span>
                                                <span className="stat-value">{team.shots} / {team.shots_on_target}</span>
                                            </div>
                                            <div className="stat-row">
                                                <span>Точность передач</span>
                                                <span className="stat-value">{team.pass_accuracy}%</span>
                                            </div>
                                            <div className="stat-row">
                                                <span>Отборы</span>
                                                <span className="stat-value">{team.tackles}</span>
                                            </div>
                                            <div className="stat-row">
                                                <span>Перехваты</span>
                                                <span className="stat-value">{team.interceptions}</span>
                                            </div>
                                            <div className="stat-row">
                                                <span>Офсайды</span>
                                                <span className="stat-value">{team.offsides}</span>
                                            </div>
                                            <div className="stat-row">
                                                <span>Сейвы</span>
                                                <span className="stat-value">{team.saves}</span>
                                            </div>
                                        </div>
                                    ))}
                                </div>
                            </div>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => window.print()} className="btn-print">
                                🖨️ Печать
                            </button>
                            <button onClick={() => setShowStatsModal(false)} className="btn-cancel">
                                Закрыть
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {showAuditModal && (
                <div className="modal-overlay audit-modal">
                    <div className="modal">
                        <div className="modal-header">
                            <h3>📝 Журнал аудита системы</h3>
                            <button onClick={() => setShowAuditModal(false)} className="close-btn">×</button>
                        </div>
                        <div className="modal-content">
                            <div className="audit-stats">
                                <div className="stat-card">
                                    <div className="stat-value">{auditLogs.length}</div>
                                    <div className="stat-label">Всего записей</div>
                                </div>
                                <div className="stat-card">
                                    <div className="stat-value">{user?.full_name || 'Неизвестно'}</div>
                                    <div className="stat-label">Текущий пользователь</div>
                                </div>
                            </div>
                            
                            <table className="logs-table">
                                <thead>
                                    <tr>
                                        <th>Время</th>
                                        <th>Пользователь</th>
                                        <th>Действие</th>
                                        <th>Описание</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {auditLogs.map((log, idx) => (
                                        <tr key={idx}>
                                            <td>{log.timestamp}</td>
                                            <td><strong>{log.username}</strong></td>
                                            <td>
                                                <span className={`action-type ${log.resource_type}`}>
                                                    {log.action}
                                                </span>
                                            </td>
                                            <td>{log.description}</td>
                                        </tr>
                                    ))}
                                    {auditLogs.length === 0 && (
                                        <tr>
                                            <td colSpan="4" style={{ textAlign: 'center', padding: '20px' }}>
                                                📭 Журнал аудита пуст
                                            </td>
                                        </tr>
                                    )}
                                </tbody>
                            </table>
                        </div>
                        <div className="modal-actions">
                            <button onClick={() => setShowAuditModal(false)} className="btn-cancel">
                                Закрыть
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </div>
    );
}

export default App;
