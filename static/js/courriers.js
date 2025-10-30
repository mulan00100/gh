let currentPage = 1;
const limit = 20;

async function loadCourriers(page = 1) {
    const search = document.getElementById('searchInput').value;
    const type = document.getElementById('typeFilter').value;
    const statut = document.getElementById('statutFilter').value;
    
    const params = new URLSearchParams({
        page: page,
        limit: limit
    });
    
    if (search) params.append('search', search);
    if (type) params.append('type', type);
    if (statut) params.append('statut', statut);
    
    try {
        const response = await fetch(`${API_URL}/courriers?${params}`, {
            headers: getAuthHeaders()
        });
        
        if (!response.ok) throw new Error('Erreur de chargement');
        
        const data = await response.json();
        displayCourriers(data.courriers);
        displayPagination(data.page, data.total, limit);
        
    } catch (error) {
        console.error('Erreur:', error);
    }
}

function displayCourriers(courriers) {
    const tbody = document.getElementById('courriersTable');
    
    if (courriers.length === 0) {
        tbody.innerHTML = '<tr><td colspan="6" class="px-6 py-4 text-center text-gray-500">Aucun courrier trouvé</td></tr>';
        return;
    }
    
    tbody.innerHTML = courriers.map(c => `
        <tr class="hover:bg-gray-50">
            <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">${c.reference}</td>
            <td class="px-6 py-4 text-sm text-gray-900">${c.objet}</td>
            <td class="px-6 py-4 whitespace-nowrap">
                <span class="px-2 py-1 text-xs rounded-full ${c.type === 'ENTRANT' ? 'bg-blue-100 text-blue-800' : 'bg-green-100 text-green-800'}">
                    ${c.type}
                </span>
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
                <span class="px-2 py-1 text-xs rounded-full ${getStatutColor(c.statut)}">
                    ${c.statut.replace('_', ' ')}
                </span>
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                ${new Date(c.created_at).toLocaleDateString('fr-FR')}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm space-x-2">
                <button onclick="viewCourrier(${c.id})" class="text-blue-600 hover:text-blue-900">Voir</button>
                <button onclick="deleteCourrier(${c.id})" class="text-red-600 hover:text-red-900">Supprimer</button>
            </td>
        </tr>
    `).join('');
}

function getStatutColor(statut) {
    const colors = {
        'EN_ATTENTE': 'bg-yellow-100 text-yellow-800',
        'EN_COURS': 'bg-blue-100 text-blue-800',
        'EN_RETARD': 'bg-red-100 text-red-800',
        'TRAITE': 'bg-green-100 text-green-800'
    };
    return colors[statut] || 'bg-gray-100 text-gray-800';
}

function displayPagination(currentPage, total, limit) {
    const totalPages = Math.ceil(total / limit);
    const pagination = document.getElementById('pagination');
    
    let html = '';
    
    if (currentPage > 1) {
        html += `<button onclick="loadCourriers(${currentPage - 1})" class="px-4 py-2 bg-white border rounded hover:bg-gray-50">Précédent</button>`;
    }
    
    html += `<span class="px-4 py-2 bg-blue-600 text-white rounded">Page ${currentPage} / ${totalPages}</span>`;
    
    if (currentPage < totalPages) {
        html += `<button onclick="loadCourriers(${currentPage + 1})" class="px-4 py-2 bg-white border rounded hover:bg-gray-50">Suivant</button>`;
    }
    
    pagination.innerHTML = html;
}

async function deleteCourrier(id) {
    if (!confirm('Êtes-vous sûr de vouloir supprimer ce courrier ?')) return;
    
    try {
        const response = await fetch(`${API_URL}/courriers/${id}`, {
            method: 'DELETE',
            headers: getAuthHeaders()
        });
        
        if (response.ok) {
            loadCourriers(currentPage);
        } else {
            alert('Erreur lors de la suppression');
        }
    } catch (error) {
        console.error('Erreur:', error);
        alert('Erreur lors de la suppression');
    }
}

function viewCourrier(id) {
    alert('Fonctionnalité de visualisation à implémenter - Courrier ID: ' + id);
}

function searchCourriers() {
    currentPage = 1;
    loadCourriers(currentPage);
}

loadCourriers(currentPage);
