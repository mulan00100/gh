package handlers

import (
	"courrier-app/internal/database"
	"courrier-app/internal/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CreateImputation(c *gin.Context) {
	var imputation models.Imputation
	if err := c.ShouldBindJSON(&imputation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	userID, _ := c.Get("user_id")
	imputation.AssigneParUser = new(int)
	*imputation.AssigneParUser = userID.(int)

	query := `
		INSERT INTO imputations (courrier_id, assigne_par_user, assigne_a_user, assigne_a_service, 
		                         date_affection, date_debut, date_fin, commentaire, prioritaire)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`

	err := database.DB.QueryRow(
		query,
		imputation.CourrierID, imputation.AssigneParUser, imputation.AssigneAUser,
		imputation.AssigneAService, imputation.DateAffection, imputation.DateDebut,
		imputation.DateFin, imputation.Commentaire, imputation.Prioritaire,
	).Scan(&imputation.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création de l'imputation: " + err.Error()})
		return
	}

	database.DB.Exec("UPDATE courriers SET statut = 'EN_COURS' WHERE id = $1", imputation.CourrierID)

	database.DB.Exec(
		"INSERT INTO historiques_statut (courrier_id, statut, motif) VALUES ($1, $2, $3)",
		imputation.CourrierID, "EN_COURS", "Courrier imputé",
	)

	if imputation.AssigneAUser != nil {
		database.DB.Exec(
			`INSERT INTO notifications (destinataire, objet, contenu, statut) VALUES ($1, $2, $3, $4)`,
			*imputation.AssigneAUser,
			"Nouveau courrier assigné",
			fmt.Sprintf("Un courrier vous a été assigné (ID: %d)", imputation.CourrierID),
			"EN_ATTENTE",
		)
	}

	database.DB.Exec(
		"INSERT INTO journaux_systeme (type_evenement, message) VALUES ($1, $2)",
		"IMPUTATION_CREATED", fmt.Sprintf("Imputation créée pour courrier ID %d par user_id: %d", imputation.CourrierID, userID),
	)

	c.JSON(http.StatusCreated, imputation)
}

func GetImputations(c *gin.Context) {
	courrierID := c.Query("courrier_id")
	userID := c.Query("user_id")

	query := `
		SELECT i.id, i.courrier_id, i.assigne_par_user, i.assigne_a_user, i.assigne_a_service,
		       i.date_affection, i.date_debut, i.date_fin, i.commentaire, i.prioritaire,
		       u1.nom_utilisateur as assigne_par_nom,
		       u2.nom_utilisateur as assigne_a_nom,
		       s.nom as service_nom
		FROM imputations i
		LEFT JOIN utilisateurs u1 ON i.assigne_par_user = u1.id
		LEFT JOIN utilisateurs u2 ON i.assigne_a_user = u2.id
		LEFT JOIN services s ON i.assigne_a_service = s.id
		WHERE 1=1
	`
	args := []interface{}{}
	argCount := 1

	if courrierID != "" {
		query += fmt.Sprintf(" AND i.courrier_id = $%d", argCount)
		args = append(args, courrierID)
		argCount++
	}

	if userID != "" {
		query += fmt.Sprintf(" AND i.assigne_a_user = $%d", argCount)
		args = append(args, userID)
		argCount++
	}

	query += " ORDER BY i.date_affection DESC"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des imputations"})
		return
	}
	defer rows.Close()

	imputations := []models.Imputation{}
	for rows.Next() {
		var imp models.Imputation
		err := rows.Scan(
			&imp.ID, &imp.CourrierID, &imp.AssigneParUser, &imp.AssigneAUser,
			&imp.AssigneAService, &imp.DateAffection, &imp.DateDebut, &imp.DateFin,
			&imp.Commentaire, &imp.Prioritaire, &imp.AssigneParNom, &imp.AssigneANom, &imp.ServiceNom,
		)
		if err != nil {
			continue
		}
		imputations = append(imputations, imp)
	}

	c.JSON(http.StatusOK, imputations)
}

func UpdateImputation(c *gin.Context) {
	id := c.Param("id")
	var imputation models.Imputation

	if err := c.ShouldBindJSON(&imputation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	query := `
		UPDATE imputations 
		SET assigne_a_user = $1, assigne_a_service = $2, date_debut = $3, 
		    date_fin = $4, commentaire = $5, prioritaire = $6
		WHERE id = $7
	`

	result, err := database.DB.Exec(
		query,
		imputation.AssigneAUser, imputation.AssigneAService, imputation.DateDebut,
		imputation.DateFin, imputation.Commentaire, imputation.Prioritaire, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour de l'imputation"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Imputation non trouvée"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Imputation mise à jour avec succès"})
}

func DeleteImputation(c *gin.Context) {
	id := c.Param("id")

	result, err := database.DB.Exec("DELETE FROM imputations WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la suppression de l'imputation"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Imputation non trouvée"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Imputation supprimée avec succès"})
}
