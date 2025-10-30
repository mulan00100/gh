document.getElementById('courrierForm').addEventListener('submit', async (e) => {
    e.preventDefault();
    
    const errorDiv = document.getElementById('errorMessage');
    const successDiv = document.getElementById('successMessage');
    
    errorDiv.classList.add('hidden');
    successDiv.classList.add('hidden');
    
    const formData = {
        reference: document.getElementById('reference').value,
        objet: document.getElementById('objet').value,
        type: document.getElementById('type').value,
        classification: document.getElementById('classification').value,
        expediteur: document.getElementById('expediteur').value || null,
        destinateur: document.getElementById('destinateur').value || null,
        service_concerne: document.getElementById('service_concerne').value || null,
        date_reception: document.getElementById('date_reception').value || null,
        date_envoi: document.getElementById('date_envoi').value || null,
        statut: 'EN_ATTENTE'
    };
    
    try {
        const response = await fetch(`${API_URL}/courriers`, {
            method: 'POST',
            headers: getAuthHeaders(),
            body: JSON.stringify(formData)
        });
        
        const data = await response.json();
        
        if (response.ok) {
            successDiv.textContent = 'Courrier créé avec succès !';
            successDiv.classList.remove('hidden');
            setTimeout(() => {
                window.location.href = '/courriers';
            }, 1500);
        } else {
            errorDiv.textContent = data.error || 'Erreur lors de la création du courrier';
            errorDiv.classList.remove('hidden');
        }
    } catch (error) {
        errorDiv.textContent = 'Erreur de connexion au serveur';
        errorDiv.classList.remove('hidden');
    }
});
