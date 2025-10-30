const API_URL = window.location.origin + '/api';

function checkAuth() {
    const token = localStorage.getItem('token');
    if (!token) {
        window.location.href = '/login';
        return null;
    }
    return token;
}

function getAuthHeaders() {
    const token = localStorage.getItem('token');
    return {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
    };
}

function logout() {
    localStorage.removeItem('token');
    localStorage.removeItem('user');
    window.location.href = '/login';
}

function displayUserName() {
    const user = JSON.parse(localStorage.getItem('user') || '{}');
    const userNameElement = document.getElementById('userName');
    if (userNameElement && user.nom_utilisateur) {
        userNameElement.textContent = user.nom_utilisateur;
    }
}

if (window.location.pathname !== '/login' && window.location.pathname !== '/') {
    checkAuth();
    displayUserName();
}
