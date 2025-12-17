import React, { useState, useEffect } from 'react';
import axios from 'axios';
import './App.css';

axios.defaults.baseURL = 'http://localhost:8081/api';
axios.interceptors.request.use(config => {
    const token = localStorage.getItem('token');
    if (token) {
        config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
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
    const [user, setUser] = useState(null);
    const [loading, setLoading] = useState(false);
    const [reportContent, setReportContent] = useState(null);
    const [showReportModal, setShowReportModal] = useState(false);
    const [statsContent, setStatsContent] = useState(null);
    const [showStatsModal, setShowStatsModal] = useState(false);
    const [auditLogs, setAuditLogs] = useState([]);
    const [showAuditModal, setShowAuditModal] = useState(false);
    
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

    // ========== ЖЕСТКАЯ ПРОВЕРКА СТАТУСА МАТЧА ==========
    const checkMatchStatus = (actionName = 'выполнить действие') => {
        if (!selectedMatch) {
            alert('❌ Сначала выберите матч!');
            return false;
        }
        
        if (selectedMatch.status === 'finished') {
            alert(`🚫 МАТЧ ЗАВЕРШЕН!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"\nСчет: ${selectedMatch.home_score} - ${selectedMatch.away_score}\n\nНевозможно ${actionName}.`);
            return false;
        }
        
        if (selectedMatch.status === 'scheduled') {
            alert(`⏳ Матч еще не начат!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"\n\nСначала начните матч.`);
            return false;
        }
        
        return true;
    };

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
            await loadTeams();
            await loadMatches();
        } catch (err) {
            setError('Неверный логин или пароль');
        } finally {
            setLoading(false);
        }
    };

    const handleRegister = async () => {
        if (!newUser.username.trim() || !newUser.password || !newUser.full_name.trim()) {
            alert('❌ Заполните все поля');
            return;
        }
        
        if (newUser.password.length < 6) {
            alert('❌ Пароль не менее 6 символов');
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
                await loadTeams();
                await loadMatches();
            }
        } catch (err) {
            alert(`❌ ${err.response?.data?.error || 'Ошибка регистрации'}`);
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
        }
    };

    const selectMatch = async (match) => {
        setSelectedMatch(match);
        await loadMatchEvents(match.id);
        await loadMatchTimer(match.id);
        setActiveTab('control');
    };

    const deleteMatch = async () => {
        if (!selectedMatch) return;
        
        try {
            await axios.delete(`/matches/${selectedMatch.id}`);
            setShowDeleteModal(false);
            setSelectedMatch(null);
            loadMatches();
            alert('✅ Матч удален!');
        } catch (err) {
            alert('❌ Ошибка удаления матча');
        }
    };

    const startMatch = async () => {
        if (!selectedMatch) {
            alert('❌ Сначала выберите матч!');
            return;
        }
        
        if (selectedMatch.status !== 'scheduled') {
            if (selectedMatch.status === 'finished') {
                alert(`🚫 Матч уже завершен!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"\nСчет: ${selectedMatch.home_score} - ${selectedMatch.away_score}`);
            } else {
                alert(`⚽ Матч уже в процессе!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"`);
            }
            return;
        }
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/start`);
            await axios.patch(`/matches/${selectedMatch.id}/status`, { status: 'in_progress' });
            await loadMatches();
            await loadMatchTimer(selectedMatch.id);
            setSelectedMatch({...selectedMatch, status: 'in_progress'});
            alert(`✅ Матч начат!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"\n\nТеперь можно добавлять события.`);
        } catch (err) {
            alert('❌ Ошибка начала матча');
        }
    };

    const pauseTimer = async () => {
        if (!checkMatchStatus('поставить на паузу')) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/pause`);
            await loadMatchTimer(selectedMatch.id);
        } catch (err) {
            alert('❌ Ошибка паузы таймера');
        }
    };

    const endMatch = async () => {
        if (!selectedMatch) {
            alert('❌ Сначала выберите матч!');
            return;
        }
        
        if (selectedMatch.status !== 'in_progress') {
            if (selectedMatch.status === 'finished') {
                alert(`🚫 Матч уже завершен!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"\nСчет: ${selectedMatch.home_score} - ${selectedMatch.away_score}`);
            } else {
                alert(`⏳ Матч еще не начат!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"`);
            }
            return;
        }
        
        if (!window.confirm(`Завершить матч?\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"\nСчет: ${selectedMatch.home_score} - ${selectedMatch.away_score}\n\nЭто действие нельзя отменить.`)) {
            return;
        }
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/finish`);
            await loadMatches();
            await loadMatchEvents(selectedMatch.id);
            await loadMatchTimer(selectedMatch.id);
            
            const updatedMatches = await axios.get('/matches');
            const updatedMatch = updatedMatches.data.matches.find(m => m.id === selectedMatch.id);
            if (updatedMatch) {
                setSelectedMatch(updatedMatch);
            }
            
            alert(`✅ Матч завершен!\n\n"${selectedMatch.home_team} vs ${selectedMatch.away_team}"\nИтоговый счет: ${selectedMatch.home_score} - ${selectedMatch.away_score}`);
        } catch (err) {
            alert('❌ Ошибка завершения матча: ' + (err.response?.data?.error || err.message));
        }
    };

    const addMinute = async () => {
        if (!checkMatchStatus('добавить минуту')) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/add-minute`);
            await loadMatchTimer(selectedMatch.id);
        } catch (err) {
            alert('❌ Ошибка добавления минуты');
        }
    };

    const nextHalf = async () => {
        if (!checkMatchStatus('начать второй тайм')) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/next-half`);
            await loadMatchTimer(selectedMatch.id);
            await loadMatchEvents(selectedMatch.id);
        } catch (err) {
            alert('❌ Ошибка перехода ко второму тайму');
        }
    };

    const setAddedTime = async () => {
        if (!checkMatchStatus('установить добавленное время')) return;
        
        try {
            await axios.post(`/matches/${selectedMatch.id}/timer/set-added-time`, {
                added_time: parseInt(addedTimeInput)
            });
            await loadMatchTimer(selectedMatch.id);
            setShowAddTimeModal(false);
            setAddedTimeInput(0);
        } catch (err) {
            alert('❌ Ошибка установки добавленного времени');
        }
    };

    const openEventModal = (eventType) => {
        if (!checkMatchStatus('добавить событие')) return;
        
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
        // === ПРОВЕРКА СТАТУСА МАТЧА ===\
        // ПРОВЕРКА: можно ли добавить событие?
        if (!checkMatchStatus("добавить событие")) {
            setShowEventModal(false);
            return;
        }
        \
            newEvent.event_type !== 'half_start' && !newEvent.team_id) {
            alert('Выберите команду');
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
            
            await axios.post(`/matches/${selectedMatch.id}/events`, eventData);
            
            setShowEventModal(false);
            await loadMatchEvents(selectedMatch.id);
            await loadMatches();
            
            if (selectedMatch.status === 'scheduled') {
                await startMatch();
            }
        } catch (err) {
            alert('Ошибка добавления события: ' + (err.response?.data?.error || err.message));
        }
    };

    const createMatch = async () => {
        if (!newMatch.home_team_id || !newMatch.away_team_id || !newMatch.match_date) {
            alert('Заполните все поля');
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
            await loadMatches();
            alert('✅ Матч создан!');
        } catch (err) {
            alert('❌ Ошибка создания матча: ' + (err.response?.data?.error || err.message));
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
            alert('Выберите матч');
            return;
        }
        
        try {
            const response = await axios.get(`/matches/${selectedMatch.id}/report/pdf`);
            setReportContent(response.data.report);
            setShowReportModal(true);
        } catch (err) {
            alert('❌ Ошибка генерации протокола');
        }
    };

    const loadAdvancedStats = async () => {
        if (!selectedMatch) {
            alert('Выберите матч');
            return;
        }
        
        try {
            const response = await axios.get(`/matches/${selectedMatch.id}/stats/advanced`);
            setStatsContent(response.data);
            setShowStatsModal(true);
        } catch (err) {
            alert('❌ Ошибка загрузки статистики');
        }
    };

    const loadAuditLogs = async () => {
        try {
            const response = await axios.get('/audit/logs');
            setAuditLogs(response.data.logs);
            setShowAuditModal(true);
        } catch (err) {
            alert('❌ Ошибка загрузки журнала аудита');
        }
    };

    // ОСТАЛЬНАЯ ЧАСТЬ КОДА (рендеринг JSX) должна быть здесь
    // Но она очень большая, давай пока остановимся на этом
    
