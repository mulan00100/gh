package handlers

import (
	"courrier-app/internal/database"
	"courrier-app/internal/models"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func GetServices(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, nom, autorise_confidentiel FROM services ORDER BY nom")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des services"})
		return
	}
	defer rows.Close()

	services := []models.Service{}
	for rows.Next() {
		var service models.Service
		rows.Scan(&service.ID, &service.Nom, &service.AutoriseConfidentiel)
		services = append(services, service)
	}

	c.JSON(http.StatusOK, services)
}

func CreateService(c *gin.Context) {
	var service models.Service
	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	err := database.DB.QueryRow(
		"INSERT INTO services (nom, autorise_confidentiel) VALUES ($1, $2) RETURNING id",
		service.Nom, service.AutoriseConfidentiel,
	).Scan(&service.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du service"})
		return
	}

	c.JSON(http.StatusCreated, service)
}

func UpdateService(c *gin.Context) {
	id := c.Param("id")
	var service models.Service

	if err := c.ShouldBindJSON(&service); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	result, err := database.DB.Exec(
		"UPDATE services SET nom = $1, autorise_confidentiel = $2 WHERE id = $3",
		service.Nom, service.AutoriseConfidentiel, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour du service"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service non trouvé"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Service mis à jour avec succès"})
}

func DeleteService(c *gin.Context) {
	id := c.Param("id")

	result, err := database.DB.Exec("DELETE FROM services WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la suppression du service"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service non trouvé"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Service supprimé avec succès"})
}

func GetNotifications(c *gin.Context) {
	userID, _ := c.Get("user_id")

	rows, err := database.DB.Query(
		"SELECT id, destinataire, objet, contenu, statut, created_at FROM notifications WHERE destinataire = $1 ORDER BY created_at DESC LIMIT 50",
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des notifications"})
		return
	}
	defer rows.Close()

	notifications := []models.Notification{}
	for rows.Next() {
		var notif models.Notification
		rows.Scan(&notif.ID, &notif.Destinataire, &notif.Objet, &notif.Contenu, &notif.Statut, &notif.CreatedAt)
		notifications = append(notifications, notif)
	}

	c.JSON(http.StatusOK, notifications)
}

func MarkNotificationAsRead(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")

	result, err := database.DB.Exec(
		"UPDATE notifications SET statut = 'LU' WHERE id = $1 AND destinataire = $2",
		id, userID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour de la notification"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Notification non trouvée"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Notification marquée comme lue"})
}

func GetUsers(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT u.id, u.nom_utilisateur, u.email, u.actif, u.role_id, r.nom as role_nom
		FROM utilisateurs u
		JOIN roles r ON u.role_id = r.id
		ORDER BY u.nom_utilisateur
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des utilisateurs"})
		return
	}
	defer rows.Close()

	users := []gin.H{}
	for rows.Next() {
		var id, roleID int
		var nomUtilisateur, email, roleNom string
		var actif bool
		rows.Scan(&id, &nomUtilisateur, &email, &actif, &roleID, &roleNom)
		users = append(users, gin.H{
			"id":              id,
			"nom_utilisateur": nomUtilisateur,
			"email":           email,
			"actif":           actif,
			"role_id":         roleID,
			"role_nom":        roleNom,
		})
	}

	c.JSON(http.StatusOK, users)
}

func GetRoles(c *gin.Context) {
	rows, err := database.DB.Query("SELECT id, nom, description FROM roles ORDER BY nom")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des rôles"})
		return
	}
	defer rows.Close()

	roles := []models.Role{}
	for rows.Next() {
		var role models.Role
		var description sql.NullString
		rows.Scan(&role.ID, &role.Nom, &description)
		if description.Valid {
			role.Description = description.String
		}
		roles = append(roles, role)
	}

	c.JSON(http.StatusOK, roles)
}

func GetAlertes(c *gin.Context) {
	rows, err := database.DB.Query(`
		SELECT a.id, a.courrier_id, a.type, a.etat, a.message, a.date_declenchement,
		       c.reference, c.objet
		FROM alertes a
		JOIN courriers c ON a.courrier_id = c.id
		WHERE a.etat = 'ACTIVE'
		ORDER BY a.date_declenchement DESC
	`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des alertes"})
		return
	}
	defer rows.Close()

	alertes := []gin.H{}
	for rows.Next() {
		var id, courrierID int64
		var typeAlerte, etat string
		var message sql.NullString
		var dateDeclenchement string
		var reference, objet string
		
		rows.Scan(&id, &courrierID, &typeAlerte, &etat, &message, &dateDeclenchement, &reference, &objet)
		
		alertes = append(alertes, gin.H{
			"id":                 id,
			"courrier_id":        courrierID,
			"type":               typeAlerte,
			"etat":               etat,
			"message":            message,
			"date_declenchement": dateDeclenchement,
			"courrier_reference": reference,
			"courrier_objet":     objet,
		})
	}

	c.JSON(http.StatusOK, alertes)
}
