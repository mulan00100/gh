# Application de Gestion de Courriers

## Vue d'ensemble
Application web complète pour la gestion et l'automatisation de courriers avec backend Go et frontend HTML/Tailwind CSS.

## Architecture
- **Backend**: Go avec framework Gin
- **Frontend**: HTML, Tailwind CSS, JavaScript vanilla
- **Base de données**: PostgreSQL
- **Authentification**: JWT avec bcrypt

## Structure du projet
```
courrier-app/
├── cmd/server/          # Point d'entrée de l'application
├── internal/
│   ├── database/        # Connexion DB et schémas SQL
│   ├── handlers/        # Gestionnaires d'API REST
│   ├── middleware/      # Authentification et CORS
│   ├── models/          # Structures de données
│   └── utils/           # JWT et hashage de mots de passe
├── static/js/           # JavaScript frontend
├── templates/           # Pages HTML
└── scripts/             # Utilitaires
```

## Fonctionnalités principales
1. **Gestion des courriers**: CRUD complet (création, lecture, mise à jour, suppression)
2. **Imputations**: Affectation de courriers aux utilisateurs/services
3. **Alertes automatiques**: Détection des courriers en retard
4. **Notifications**: Système de notifications pour les utilisateurs
5. **Tableau de bord**: Statistiques en temps réel avec graphiques
6. **Gestion des utilisateurs**: Authentification et permissions granulaires
7. **Historique**: Traçabilité complète des changements

## Connexion par défaut
- Email: admin@courrier.local
- Mot de passe: admin123

## Endpoints API
- POST /api/login - Connexion
- GET /api/courriers - Liste des courriers (avec filtres)
- POST /api/courriers - Créer un courrier
- GET /api/courriers/:id - Détails d'un courrier
- PUT /api/courriers/:id - Modifier un courrier
- DELETE /api/courriers/:id - Supprimer un courrier
- GET /api/stats - Statistiques
- GET /api/imputations - Imputations
- GET /api/notifications - Notifications
- GET /api/alertes - Alertes actives

## Configuration
L'application utilise les variables d'environnement Replit pour la connexion à PostgreSQL.

## Notes techniques
- Port: 5000
- Vérification automatique des alertes toutes les 5 minutes
- Pagination: 20 éléments par page par défaut
- Tous les endpoints (sauf login) nécessitent un JWT valide
