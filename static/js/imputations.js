async function loadImputations() {
    const user = JSON.parse(localStorage.getItem('user') || '{}');
    
    try {
        const response = await fetch(`${API_URL}/imputations?user_id=${user.id}`, {
            headers: getAuthHeaders()
        });
        
        if (!response.ok) throw new Error('Erreur de chargement');
        
        const imputations = await response.json();
        displayImputations(imputations);
        
    } catch (error) {
        console.error('Erreur:', error);
    }
}

function displayImputations(imputations) {
    const tbody = document.getElementById('imputationsTable');
    
    if (imputations.length === 0) {
        tbody.innerHTML = '<tr><td colspan="6" class="px-6 py-4 text-center text-gray-500">Aucune imputation trouvée</td></tr>';
        return;
    }
    
    tbody.innerHTML = imputations.map(imp => `
        <tr class="hover:bg-gray-50">
            <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">${imp.courrier_id}</td>
            <td class="px-6 py-4 text-sm text-gray-900">${imp.assigne_par_nom || 'N/A'}</td>
            <td class="px-6 py-4 text-sm text-gray-900">${imp.service_nom || 'N/A'}</td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                ${imp.date_debut ? new Date(imp.date_debut).toLocaleDateString('fr-FR') : 'N/A'}
            </td>
            <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                ${imp.date_fin ? new Date(imp.date_fin).toLocaleDateString('fr-FR') : 'N/A'}
            </td>
            <td class="px-6 py-4 whitespace-nowrap">
                ${imp.prioritaire ? 
                    '<span class="px-2 py-1 text-xs rounded-full bg-red-100 text-red-800">OUI</span>' : 
                    '<span class="px-2 py-1 text-xs rounded-full bg-gray-100 text-gray-800">NON</span>'
                }
            </td>
        </tr>
    `).join('');
}

loadImputations();
