import React, { useState, useEffect } from 'react';
import axios from 'axios';

const MatchControl = ({ match, token, onUpdate }) => {
  const [events, setEvents] = useState([]);
  const [timer, setTimer] = useState(null);
  const [showEventForm, setShowEventForm] = useState(false);
  const [newEvent, setNewEvent] = useState({
    event_type: 'goal',
    minute: 45,
    team_id: match.home_team_id,
    player_name: '',
    player_number: '',
    description: ''
  });
  const [addedTime, setAddedTime] = useState(0);

  const API_URL = 'http://localhost:8081/api';
  const api = axios.create({
    baseURL: API_URL,
    headers: { Authorization: `Bearer ${token}` }
  });

  useEffect(() => {
    if (match) {
      loadEvents();
      loadTimer();
      startTimerPolling();
    }
    return () => clearInterval(timerInterval);
  }, [match]);

  let timerInterval;

  const startTimerPolling = () => {
    timerInterval = setInterval(() => {
      if (timer && timer.is_running) {
        loadTimer();
      }
    }, 1000);
  };

  const loadEvents = async () => {
    try {
      const response = await api.get(`/matches/${match.id}/events`);
      setEvents(response.data.events || []);
    } catch (error) {
      console.error('Ошибка загрузки событий:', error);
    }
  };

  const loadTimer = async () => {
    try {
      const response = await api.get(`/matches/${match.id}/timer`);
      setTimer(response.data.timer);
      if (response.data.timer) {
        const currentMinute = response.data.timer.current_minute;
        setNewEvent(prev => ({ ...prev, minute: currentMinute }));
      }
    } catch (error) {
      console.error('Ошибка загрузки таймера:', error);
    }
  };

  const formatTime = (seconds) => {
    const mins = Math.floor(seconds / 60);
    const secs = seconds % 60;
    return `${mins.toString().padStart(2, '0')}:${secs.toString().padStart(2, '0')}`;
  };

  const handleStartTimer = async () => {
    try {
      await api.post(`/matches/${match.id}/timer/start`);
      loadTimer();
    } catch (error) {
      alert('Ошибка запуска таймера: ' + error.message);
    }
  };

  const handlePauseTimer = async () => {
    try {
      await api.post(`/matches/${match.id}/timer/pause`);
      loadTimer();
    } catch (error) {
      alert('Ошибка паузы таймера: ' + error.message);
    }
  };

  const handleAddMinute = async () => {
    try {
      await api.post(`/matches/${match.id}/timer/add-minute`);
      loadTimer();
    } catch (error) {
      alert('Ошибка добавления минуты: ' + error.message);
    }
  };

  const handleNextHalf = async () => {
    try {
      await api.post(`/matches/${match.id}/timer/next-half`);
      loadTimer();
    } catch (error) {
      alert('Ошибка перехода к тайму: ' + error.message);
    }
  };

  const handleSetAddedTime = async () => {
    try {
      await api.post(`/matches/${match.id}/timer/set-added-time`, {
        added_time: addedTime
      });
      loadTimer();
    } catch (error) {
      alert('Ошибка установки добавленного времени: ' + error.message);
    }
  };

  const handleAddEvent = async () => {
    if (!newEvent.team_id || !newEvent.player_name) {
      alert('Заполните обязательные поля!');
      return;
    }

    try {
      await api.post(`/matches/${match.id}/events`, {
        ...newEvent,
        match_id: match.id
      });
      
      alert('Событие добавлено!');
      setShowEventForm(false);
      setNewEvent({
        event_type: 'goal',
        minute: timer ? timer.current_minute : 45,
        team_id: match.home_team_id,
        player_name: '',
        player_number: '',
        description: ''
      });
      
      loadEvents();
      if (onUpdate) onUpdate();
    } catch (error) {
      alert('Ошибка добавления события: ' + error.response?.data?.error || error.message);
    }
  };

  const getEventIcon = (type) => {
    switch (type) {
      case 'goal': return '⚽';
      case 'yellow_card': return '🟨';
      case 'red_card': return '🟥';
      case 'substitution': return '🔄';
      case 'penalty': return '🎯';
      case 'corner': return '↩️';
      case 'foul': return '💥';
      default: return '📝';
    }
  };

  const getEventColor = (type) => {
    switch (type) {
      case 'goal': return '#4caf50';
      case 'yellow_card': return '#ffeb3b';
      case 'red_card': return '#f44336';
      case 'substitution': return '#2196f3';
      case 'penalty': return '#9c27b0';
      default: return '#666';
    }
  };

  if (!match) return null;

  return (
    <div style={{ padding: 20, maxWidth: 1200, margin: '0 auto' }}>
      {/* Шапка матча */}
      <div style={{ 
        background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
        color: 'white',
        padding: '20px 30px',
        borderRadius: '10px',
        marginBottom: 20
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div>
            <h1 style={{ margin: 0, fontSize: 28 }}>Управление матчем</h1>
            <div style={{ fontSize: 18, marginTop: 5 }}>
              {match.home_team_name} vs {match.away_team_name}
            </div>
            <div style={{ fontSize: 14, opacity: 0.9, marginTop: 5 }}>
              🏟️ {match.venue} • 📅 {new Date(match.match_date).toLocaleDateString('ru-RU')}
            </div>
          </div>
          <div style={{ textAlign: 'center' }}>
            <div style={{ fontSize: 36, fontWeight: 'bold' }}>
              {match.home_score} : {match.away_score}
            </div>
            <div style={{ fontSize: 14, opacity: 0.9 }}>
              Тайм {timer?.half || 1}
            </div>
          </div>
        </div>
      </div>

      <div style={{ display: 'flex', gap: 20 }}>
        {/* Левая колонка - Таймер и управление */}
        <div style={{ flex: 1 }}>
          <div style={{ 
            background: 'white', 
            padding: 20, 
            borderRadius: 8,
            boxShadow: '0 2px 10px rgba(0,0,0,0.1)',
            marginBottom: 20
          }}>
            <h2 style={{ marginTop: 0, color: '#333' }}>Таймер матча</h2>
            
            <div style={{ 
              textAlign: 'center', 
              padding: '20px 0',
              border: '2px solid #e0e0e0',
              borderRadius: 8,
              marginBottom: 20
            }}>
              <div style={{ fontSize: 48, fontWeight: 'bold', color: '#1976d2' }}>
                {timer ? formatTime(timer.elapsed_seconds) : '00:00'}
              </div>
              <div style={{ fontSize: 20, color: '#666', marginTop: 10 }}>
                {timer?.current_minute || 0}′ {timer?.added_time ? `+${timer.added_time}` : ''}
              </div>
              <div style={{ fontSize: 14, color: '#999', marginTop: 5 }}>
                Тайм {timer?.half || 1}
              </div>
            </div>

            <div style={{ display: 'flex', gap: 10, marginBottom: 15 }}>
              <button
                onClick={handleStartTimer}
                disabled={timer?.is_running}
                style={{
                  flex: 1,
                  padding: '12px',
                  background: !timer?.is_running ? '#4caf50' : '#ccc',
                  color: 'white',
                  border: 'none',
                  borderRadius: 5,
                  cursor: !timer?.is_running ? 'pointer' : 'not-allowed',
                  fontSize: 14
                }}
              >
                ▶️ Запустить
              </button>
              <button
                onClick={handlePauseTimer}
                disabled={!timer?.is_running}
                style={{
                  flex: 1,
                  padding: '12px',
                  background: timer?.is_running ? '#ff9800' : '#ccc',
                  color: 'white',
                  border: 'none',
                  borderRadius: 5,
                  cursor: timer?.is_running ? 'pointer' : 'not-allowed',
                  fontSize: 14
                }}
              >
                ⏸️ Пауза
              </button>
            </div>

            <div style={{ display: 'flex', gap: 10, marginBottom: 15 }}>
              <button
                onClick={handleAddMinute}
                style={{
                  flex: 1,
                  padding: '10px',
                  background: '#2196f3',
                  color: 'white',
                  border: 'none',
                  borderRadius: 5,
                  cursor: 'pointer',
                  fontSize: 14
                }}
              >
                +1 минута
              </button>
              <button
                onClick={handleNextHalf}
                disabled={timer?.half === 2}
                style={{
                  flex: 1,
                  padding: '10px',
                  background: timer?.half !== 2 ? '#9c27b0' : '#ccc',
                  color: 'white',
                  border: 'none',
                  borderRadius: 5,
                  cursor: timer?.half !== 2 ? 'pointer' : 'not-allowed',
                  fontSize: 14
                }}
              >
                2-й тайм
              </button>
            </div>

            <div style={{ marginTop: 20 }}>
              <label style={{ display: 'block', marginBottom: 8, color: '#666' }}>
                Добавленное время:
              </label>
              <div style={{ display: 'flex', gap: 10 }}>
                <input
                  type="number"
                  min="0"
                  max="15"
                  value={addedTime}
                  onChange={e => setAddedTime(parseInt(e.target.value) || 0)}
                  style={{
                    flex: 1,
                    padding: 10,
                    border: '1px solid #ddd',
                    borderRadius: 5
                  }}
                />
                <button
                  onClick={handleSetAddedTime}
                  style={{
                    padding: '10px 20px',
                    background: '#ff9800',
                    color: 'white',
                    border: 'none',
                    borderRadius: 5,
                    cursor: 'pointer'
                  }}
                >
                  Установить
                </button>
              </div>
            </div>
          </div>

          {/* Форма добавления события */}
          {showEventForm ? (
            <div style={{ 
              background: 'white', 
              padding: 20, 
              borderRadius: 8,
              boxShadow: '0 2px 10px rgba(0,0,0,0.1)'
            }}>
              <h3 style={{ marginTop: 0, color: '#333' }}>Добавить событие</h3>
              
              <div style={{ marginBottom: 15 }}>
                <label style={{ display: 'block', marginBottom: 5, color: '#666' }}>Тип события:</label>
                <select
                  value={newEvent.event_type}
                  onChange={e => setNewEvent({...newEvent, event_type: e.target.value})}
                  style={{ 
                    width: '100%', 
                    padding: 10, 
                    border: '1px solid #ddd',
                    borderRadius: 5
                  }}
                >
                  <option value="goal">⚽ Гол</option>
                  <option value="yellow_card">🟨 Жёлтая карточка</option>
                  <option value="red_card">🟥 Красная карточка</option>
                  <option value="substitution">🔄 Замена</option>
                  <option value="penalty">🎯 Пенальти</option>
                  <option value="corner">↩️ Угловой</option>
                  <option value="foul">💥 Фол</option>
                </select>
              </div>

              <div style={{ marginBottom: 15 }}>
                <label style={{ display: 'block', marginBottom: 5, color: '#666' }}>Минута:</label>
                <input
                  type="number"
                  min="0"
                  max="120"
                  value={newEvent.minute}
                  onChange={e => setNewEvent({...newEvent, minute: parseInt(e.target.value) || 0})}
                  style={{ 
                    width: '100%', 
                    padding: 10, 
                    border: '1px solid #ddd',
                    borderRadius: 5
                  }}
                />
              </div>

              <div style={{ marginBottom: 15 }}>
                <label style={{ display: 'block', marginBottom: 5, color: '#666' }}>Команда:</label>
                <select
                  value={newEvent.team_id}
                  onChange={e => setNewEvent({...newEvent, team_id: parseInt(e.target.value)})}
                  style={{ 
                    width: '100%', 
                    padding: 10, 
                    border: '1px solid #ddd',
                    borderRadius: 5
                  }}
                >
                  <option value={match.home_team_id}>{match.home_team_name}</option>
                  <option value={match.away_team_id}>{match.away_team_name}</option>
                </select>
              </div>

              <div style={{ marginBottom: 15 }}>
                <label style={{ display: 'block', marginBottom: 5, color: '#666' }}>Имя игрока:</label>
                <input
                  value={newEvent.player_name}
                  onChange={e => setNewEvent({...newEvent, player_name: e.target.value})}
                  placeholder="Иванов И.И."
                  style={{ 
                    width: '100%', 
                    padding: 10, 
                    border: '1px solid #ddd',
                    borderRadius: 5
                  }}
                />
              </div>

              <div style={{ marginBottom: 20 }}>
                <label style={{ display: 'block', marginBottom: 5, color: '#666' }}>Номер игрока:</label>
                <input
                  type="number"
                  value={newEvent.player_number}
                  onChange={e => setNewEvent({...newEvent, player_number: e.target.value})}
                  placeholder="7"
                  style={{ 
                    width: '100%', 
                    padding: 10, 
                    border: '1px solid #ddd',
                    borderRadius: 5
                  }}
                />
              </div>

              <div style={{ display: 'flex', gap: 10 }}>
                <button
                  onClick={handleAddEvent}
                  style={{
                    flex: 1,
                    padding: 12,
                    background: '#4caf50',
                    color: 'white',
                    border: 'none',
                    borderRadius: 5,
                    cursor: 'pointer'
                  }}
                >
                  Добавить событие
                </button>
                <button
                  onClick={() => setShowEventForm(false)}
                  style={{
                    padding: '12px 20px',
                    background: '#f44336',
                    color: 'white',
                    border: 'none',
                    borderRadius: 5,
                    cursor: 'pointer'
                  }}
                >
                  Отмена
                </button>
              </div>
            </div>
          ) : (
            <button
              onClick={() => setShowEventForm(true)}
              style={{
                width: '100%',
                padding: 15,
                background: '#2196f3',
                color: 'white',
                border: 'none',
                borderRadius: 8,
                cursor: 'pointer',
                fontSize: 16,
                marginTop: 10
              }}
            >
              + Добавить событие
            </button>
          )}
        </div>

        {/* Правая колонка - События матча */}
        <div style={{ flex: 2 }}>
          <div style={{ 
            background: 'white', 
            padding: 20, 
            borderRadius: 8,
            boxShadow: '0 2px 10px rgba(0,0,0,0.1)'
          }}>
            <h2 style={{ marginTop: 0, color: '#333' }}>Хронология матча</h2>
            
            {events.length === 0 ? (
              <div style={{ 
                textAlign: 'center', 
                padding: '40px 20px', 
                color: '#999',
                fontSize: 16
              }}>
                ⚽ Событий пока нет
                <div style={{ fontSize: 14, marginTop: 10 }}>
                  Добавьте первое событие матча
                </div>
              </div>
            ) : (
              <div>
                {events.map(event => (
                  <div key={event.id} style={{ 
                    display: 'flex', 
                    alignItems: 'center',
                    padding: '15px 0',
                    borderBottom: '1px solid #f0f0f0'
                  }}>
                    <div style={{ 
                      width: 60,
                      textAlign: 'center',
                      fontWeight: 'bold',
                      fontSize: 18,
                      color: '#333'
                    }}>
                      {event.minute}′
                    </div>
                    <div style={{ 
                      width: 40,
                      textAlign: 'center',
                      fontSize: 24
                    }}>
                      {getEventIcon(event.event_type)}
                    </div>
                    <div style={{ flex: 1 }}>
                      <div style={{ fontWeight: 'bold', color: '#333' }}>
                        {event.player_name} {event.player_number ? `(${event.player_number})` : ''}
                      </div>
                      <div style={{ fontSize: 14, color: '#666', marginTop: 3 }}>
                        {event.team_name}
                        {event.description && ` • ${event.description}`}
                      </div>
                    </div>
                    <div style={{ 
                      padding: '3px 10px',
                      background: getEventColor(event.event_type),
                      color: 'white',
                      borderRadius: 12,
                      fontSize: 12,
                      fontWeight: 'bold'
                    }}>
                      {event.event_type === 'goal' ? 'Гол' : 
                       event.event_type === 'yellow_card' ? 'ЖК' : 
                       event.event_type === 'red_card' ? 'КК' : 
                       event.event_type === 'substitution' ? 'Замена' : 
                       event.event_type}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>

          {/* Статистика матча */}
          <div style={{ 
            background: 'white', 
            padding: 20, 
            borderRadius: 8,
            boxShadow: '0 2px 10px rgba(0,0,0,0.1)',
            marginTop: 20
          }}>
            <h3 style={{ marginTop: 0, color: '#333' }}>Статистика</h3>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr auto 1fr', gap: 10 }}>
              <div style={{ textAlign: 'right' }}>
                <div style={{ fontWeight: 'bold' }}>{match.home_team_name}</div>
              </div>
              <div style={{ textAlign: 'center', color: '#999' }}></div>
              <div>
                <div style={{ fontWeight: 'bold' }}>{match.away_team_name}</div>
              </div>
              
              <div style={{ textAlign: 'right' }}>{match.home_score}</div>
              <div style={{ textAlign: 'center', fontWeight: 'bold' }}>Голы</div>
              <div>{match.away_score}</div>
              
              <div style={{ textAlign: 'right' }}>{match.yellow_cards_home || 0}</div>
              <div style={{ textAlign: 'center' }}>🟨 Жёлтые</div>
              <div>{match.yellow_cards_away || 0}</div>
              
              <div style={{ textAlign: 'right' }}>{match.red_cards_home || 0}</div>
              <div style={{ textAlign: 'center' }}>🟥 Красные</div>
              <div>{match.red_cards_away || 0}</div>
              
              <div style={{ textAlign: 'right' }}>{match.corners_home || 0}</div>
              <div style={{ textAlign: 'center' }}>↩️ Угловые</div>
              <div>{match.corners_away || 0}</div>
              
              <div style={{ textAlign: 'right' }}>{match.substitutions_home || 0}</div>
              <div style={{ textAlign: 'center' }}>🔄 Замены</div>
              <div>{match.substitutions_away || 0}</div>
              
              <div style={{ textAlign: 'right' }}>{match.fouls_home || 0}</div>
              <div style={{ textAlign: 'center' }}>💥 Фолы</div>
              <div>{match.fouls_away || 0}</div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default MatchControl;
