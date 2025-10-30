let typeChart, statutChart;

async function loadStats() {
    try {
        const response = await fetch(`${API_URL}/stats`, {
            headers: getAuthHeaders()
        });
        
        if (!response.ok) throw new Error('Erreur de chargement');
        
        const stats = await response.json();
        
        document.getElementById('totalCourriers').textContent = stats.total_courriers;
        document.getElementById('enAttente').textContent = stats.courrier_en_attente;
        document.getElementById('enCours').textContent = stats.courrier_en_cours;
        document.getElementById('enRetard').textContent = stats.courrier_en_retard;
        
        createTypeChart(stats.courrier_entrant, stats.courrier_sortant);
        createStatutChart(stats);
        
    } catch (error) {
        console.error('Erreur:', error);
    }
}

function createTypeChart(entrant, sortant) {
    const ctx = document.getElementById('typeChart').getContext('2d');
    
    if (typeChart) {
        typeChart.destroy();
    }
    
    typeChart = new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels: ['Entrants', 'Sortants'],
            datasets: [{
                data: [entrant, sortant],
                backgroundColor: ['#3B82F6', '#10B981']
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: true
        }
    });
}

function createStatutChart(stats) {
    const ctx = document.getElementById('statutChart').getContext('2d');
    
    if (statutChart) {
        statutChart.destroy();
    }
    
    statutChart = new Chart(ctx, {
        type: 'bar',
        data: {
            labels: ['En Attente', 'En Cours', 'En Retard', 'Traité'],
            datasets: [{
                label: 'Courriers',
                data: [
                    stats.courrier_en_attente,
                    stats.courrier_en_cours,
                    stats.courrier_en_retard,
                    stats.courrier_traite
                ],
                backgroundColor: ['#EAB308', '#3B82F6', '#EF4444', '#10B981']
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: true,
            scales: {
                y: {
                    beginAtZero: true
                }
            }
        }
    });
}

async function loadAlertes() {
    try {
        const response = await fetch(`${API_URL}/alertes`, {
            headers: getAuthHeaders()
        });
        
        if (!response.ok) throw new Error('Erreur de chargement');
        
        const alertes = await response.json();
        
        document.getElementById('alerteCount').textContent = alertes.length;
        
        const alertesList = document.getElementById('alertesList');
        
        if (alertes.length === 0) {
            alertesList.innerHTML = '<p class="text-gray-500">Aucune alerte active</p>';
            return;
        }
        
        alertesList.innerHTML = alertes.map(alerte => `
            <div class="border-l-4 border-red-500 bg-red-50 p-4 mb-3">
                <div class="flex justify-between">
                    <div>
                        <p class="font-semibold text-red-800">${alerte.type}</p>
                        <p class="text-sm text-gray-700">Courrier: ${alerte.courrier_reference} - ${alerte.courrier_objet}</p>
                        <p class="text-xs text-gray-500">${alerte.message || ''}</p>
                    </div>
                    <span class="text-xs text-gray-500">${new Date(alerte.date_declenchement).toLocaleDateString('fr-FR')}</span>
                </div>
            </div>
        `).join('');
        
    } catch (error) {
        console.error('Erreur:', error);
    }
}

loadStats();
loadAlertes();
setInterval(loadStats, 60000);
setInterval(loadAlertes, 30000);
