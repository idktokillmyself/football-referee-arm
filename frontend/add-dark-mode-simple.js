// В самом начале файла App.js, после импортов:
const [darkMode, setDarkMode] = useState(() => {
    const saved = localStorage.getItem('darkMode');
    return saved ? JSON.parse(saved) : false;
});

useEffect(() => {
    if (darkMode) {
        document.body.classList.add('dark-mode');
    } else {
        document.body.classList.remove('dark-mode');
    }
    localStorage.setItem('darkMode', JSON.stringify(darkMode));
}, [darkMode]);

const toggleDarkMode = () => {
    setDarkMode(!darkMode);
};

// В шапке (header) заменяем кнопку выхода на:
<div className="header-controls">
    <button onClick={toggleDarkMode} className="theme-btn" title={darkMode ? "Светлая тема" : "Тёмная тема"}>
        {darkMode ? '☀️' : '🌙'}
    </button>
    <button onClick={handleLogout} className="logout-btn">Выйти</button>
</div>

// Также добавляем кнопку темы в окно логина (внутри login-box):
<div className="theme-switcher" style={{position: 'absolute', top: '20px', right: '20px'}}>
    <button onClick={toggleDarkMode} className="theme-btn" title={darkMode ? "Светлая тема" : "Тёмная тема"}>
        {darkMode ? '☀️' : '🌙'}
    </button>
</div>
