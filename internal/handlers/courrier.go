package handlers

import (
	"courrier-app/internal/database"
	"courrier-app/internal/models"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func CreateCourrier(c *gin.Context) {
	var courrier models.Courrier
	if err := c.ShouldBindJSON(&courrier); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides: " + err.Error()})
		return
	}

	query := `
		INSERT INTO courriers (reference, objet, type, classification, expediteur, destinateur, 
		                       service_concerne, date_reception, date_envoi, statut)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, created_at
	`

	err := database.DB.QueryRow(
		query,
		courrier.Reference, courrier.Objet, courrier.Type, courrier.Classification,
		courrier.Expediteur, courrier.Destinateur, courrier.ServiceConcerne,
		courrier.DateReception, courrier.DateEnvoi, courrier.Statut,
	).Scan(&courrier.ID, &courrier.CreatedAt)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création du courrier: " + err.Error()})
		return
	}

	database.DB.Exec(
		"INSERT INTO historiques_statut (courrier_id, statut, motif) VALUES ($1, $2, $3)",
		courrier.ID, courrier.Statut, "Création du courrier",
	)

	userID, _ := c.Get("user_id")
	database.DB.Exec(
		"INSERT INTO journaux_systeme (type_evenement, message) VALUES ($1, $2)",
		"COURRIER_CREATED", fmt.Sprintf("Courrier %s créé par user_id: %d", courrier.Reference, userID),
	)

	c.JSON(http.StatusCreated, courrier)
}

func GetCourriers(c *gin.Context) {
	typeFilter := c.Query("type")
	statutFilter := c.Query("statut")
	serviceFilter := c.Query("service")
	search := c.Query("search")
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "20")

	pageNum, _ := strconv.Atoi(page)
	limitNum, _ := strconv.Atoi(limit)
	offset := (pageNum - 1) * limitNum

	query := "SELECT id, reference, objet, type, classification, expediteur, destinateur, service_concerne, date_reception, date_envoi, statut, created_at FROM courriers WHERE 1=1"
	args := []interface{}{}
	argCount := 1

	if typeFilter != "" {
		query += fmt.Sprintf(" AND type = $%d", argCount)
		args = append(args, typeFilter)
		argCount++
	}

	if statutFilter != "" {
		query += fmt.Sprintf(" AND statut = $%d", argCount)
		args = append(args, statutFilter)
		argCount++
	}

	if serviceFilter != "" {
		query += fmt.Sprintf(" AND service_concerne = $%d", argCount)
		args = append(args, serviceFilter)
		argCount++
	}

	if search != "" {
		query += fmt.Sprintf(" AND (reference ILIKE $%d OR objet ILIKE $%d)", argCount, argCount)
		args = append(args, "%"+search+"%")
		argCount++
	}

	query += " ORDER BY created_at DESC"
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCount, argCount+1)
	args = append(args, limitNum, offset)

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération des courriers"})
		return
	}
	defer rows.Close()

	courriers := []models.Courrier{}
	for rows.Next() {
		var courrier models.Courrier
		err := rows.Scan(
			&courrier.ID, &courrier.Reference, &courrier.Objet, &courrier.Type,
			&courrier.Classification, &courrier.Expediteur, &courrier.Destinateur,
			&courrier.ServiceConcerne, &courrier.DateReception, &courrier.DateEnvoi,
			&courrier.Statut, &courrier.CreatedAt,
		)
		if err != nil {
			continue
		}
		courriers = append(courriers, courrier)
	}

	var total int64
	countQuery := "SELECT COUNT(*) FROM courriers WHERE 1=1"
	countArgs := []interface{}{}
	countArgNum := 1

	if typeFilter != "" {
		countQuery += fmt.Sprintf(" AND type = $%d", countArgNum)
		countArgs = append(countArgs, typeFilter)
		countArgNum++
	}
	if statutFilter != "" {
		countQuery += fmt.Sprintf(" AND statut = $%d", countArgNum)
		countArgs = append(countArgs, statutFilter)
		countArgNum++
	}
	if serviceFilter != "" {
		countQuery += fmt.Sprintf(" AND service_concerne = $%d", countArgNum)
		countArgs = append(countArgs, serviceFilter)
		countArgNum++
	}
	if search != "" {
		countQuery += fmt.Sprintf(" AND (reference ILIKE $%d OR objet ILIKE $%d)", countArgNum, countArgNum)
		countArgs = append(countArgs, "%"+search+"%")
	}

	database.DB.QueryRow(countQuery, countArgs...).Scan(&total)

	c.JSON(http.StatusOK, gin.H{
		"courriers": courriers,
		"total":     total,
		"page":      pageNum,
		"limit":     limitNum,
	})
}

func GetCourrierByID(c *gin.Context) {
	id := c.Param("id")

	var courrier models.Courrier
	query := `
		SELECT id, reference, objet, type, classification, expediteur, destinateur, 
		       service_concerne, date_reception, date_envoi, statut, created_at 
		FROM courriers WHERE id = $1
	`

	err := database.DB.QueryRow(query, id).Scan(
		&courrier.ID, &courrier.Reference, &courrier.Objet, &courrier.Type,
		&courrier.Classification, &courrier.Expediteur, &courrier.Destinateur,
		&courrier.ServiceConcerne, &courrier.DateReception, &courrier.DateEnvoi,
		&courrier.Statut, &courrier.CreatedAt,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Courrier non trouvé"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération du courrier"})
		return
	}

	c.JSON(http.StatusOK, courrier)
}

func UpdateCourrier(c *gin.Context) {
	id := c.Param("id")
	var courrier models.Courrier
	
	if err := c.ShouldBindJSON(&courrier); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	query := `
		UPDATE courriers 
		SET reference = $1, objet = $2, type = $3, classification = $4, 
		    expediteur = $5, destinateur = $6, service_concerne = $7, 
		    date_reception = $8, date_envoi = $9, statut = $10
		WHERE id = $11
		RETURNING id, created_at
	`

	err := database.DB.QueryRow(
		query,
		courrier.Reference, courrier.Objet, courrier.Type, courrier.Classification,
		courrier.Expediteur, courrier.Destinateur, courrier.ServiceConcerne,
		courrier.DateReception, courrier.DateEnvoi, courrier.Statut, id,
	).Scan(&courrier.ID, &courrier.CreatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Courrier non trouvé"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour du courrier"})
		return
	}

	userID, _ := c.Get("user_id")
	database.DB.Exec(
		"INSERT INTO journaux_systeme (type_evenement, message) VALUES ($1, $2)",
		"COURRIER_UPDATED", fmt.Sprintf("Courrier %s modifié par user_id: %d", courrier.Reference, userID),
	)

	c.JSON(http.StatusOK, courrier)
}

func UpdateCourrierStatut(c *gin.Context) {
	id := c.Param("id")
	
	var req struct {
		Statut string  `json:"statut" binding:"required"`
		Motif  *string `json:"motif"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	query := "UPDATE courriers SET statut = $1 WHERE id = $2"
	result, err := database.DB.Exec(query, req.Statut, id)
	
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la mise à jour du statut"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Courrier non trouvé"})
		return
	}

	database.DB.Exec(
		"INSERT INTO historiques_statut (courrier_id, statut, motif) VALUES ($1, $2, $3)",
		id, req.Statut, req.Motif,
	)

	if req.Statut == "EN_RETARD" {
		database.DB.Exec(
			"INSERT INTO alertes (courrier_id, type, etat, message) VALUES ($1, $2, $3, $4)",
			id, "RETARD", "ACTIVE", "Le courrier est en retard",
		)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Statut mis à jour avec succès"})
}

func DeleteCourrier(c *gin.Context) {
	id := c.Param("id")

	result, err := database.DB.Exec("DELETE FROM courriers WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la suppression du courrier"})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Courrier non trouvé"})
		return
	}

	userID, _ := c.Get("user_id")
	database.DB.Exec(
		"INSERT INTO journaux_systeme (type_evenement, message) VALUES ($1, $2)",
		"COURRIER_DELETED", fmt.Sprintf("Courrier ID %s supprimé par user_id: %d", id, userID),
	)

	c.JSON(http.StatusOK, gin.H{"message": "Courrier supprimé avec succès"})
}

func GetCourrierHistorique(c *gin.Context) {
	id := c.Param("id")

	rows, err := database.DB.Query(
		"SELECT id, courrier_id, statut, motif, change_at FROM historiques_statut WHERE courrier_id = $1 ORDER BY change_at DESC",
		id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la récupération de l'historique"})
		return
	}
	defer rows.Close()

	historique := []models.HistoriqueStatut{}
	for rows.Next() {
		var h models.HistoriqueStatut
		rows.Scan(&h.ID, &h.CourrierID, &h.Statut, &h.Motif, &h.ChangeAt)
		historique = append(historique, h)
	}

	c.JSON(http.StatusOK, historique)
}

func GetStats(c *gin.Context) {
	stats := models.StatsResponse{
		ParService: make(map[string]int64),
	}

	database.DB.QueryRow("SELECT COUNT(*) FROM courriers").Scan(&stats.TotalCourriers)
	database.DB.QueryRow("SELECT COUNT(*) FROM courriers WHERE statut = 'EN_ATTENTE'").Scan(&stats.CourrierEnAttente)
	database.DB.QueryRow("SELECT COUNT(*) FROM courriers WHERE statut = 'EN_COURS'").Scan(&stats.CourrierEnCours)
	database.DB.QueryRow("SELECT COUNT(*) FROM courriers WHERE statut = 'EN_RETARD'").Scan(&stats.CourrierEnRetard)
	database.DB.QueryRow("SELECT COUNT(*) FROM courriers WHERE statut = 'TRAITE'").Scan(&stats.CourrierTraite)
	database.DB.QueryRow("SELECT COUNT(*) FROM courriers WHERE type = 'ENTRANT'").Scan(&stats.CourrierEntrant)
	database.DB.QueryRow("SELECT COUNT(*) FROM courriers WHERE type = 'SORTANT'").Scan(&stats.CourrierSortant)
	database.DB.QueryRow("SELECT COUNT(*) FROM alertes WHERE etat = 'ACTIVE'").Scan(&stats.AlertesActives)

	rows, err := database.DB.Query("SELECT service_concerne, COUNT(*) as count FROM courriers WHERE service_concerne IS NOT NULL GROUP BY service_concerne")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var service string
			var count int64
			rows.Scan(&service, &count)
			stats.ParService[service] = count
		}
	}

	c.JSON(http.StatusOK, stats)
}

func CheckAndCreateAlerts() {
	now := time.Now()
	
	rows, err := database.DB.Query(`
		SELECT c.id, c.reference, i.date_fin 
		FROM courriers c
		JOIN imputations i ON c.id = i.courrier_id
		WHERE c.statut IN ('EN_ATTENTE', 'EN_COURS') 
		AND i.date_fin < $1
		AND NOT EXISTS (
			SELECT 1 FROM alertes a 
			WHERE a.courrier_id = c.id 
			AND a.type = 'RETARD' 
			AND a.etat = 'ACTIVE'
		)
	`, now)

	if err != nil {
		return
	}
	defer rows.Close()

	for rows.Next() {
		var courrierID int64
		var reference string
		var dateFin time.Time
		
		rows.Scan(&courrierID, &reference, &dateFin)
		
		database.DB.Exec(`
			INSERT INTO alertes (courrier_id, type, etat, message)
			VALUES ($1, $2, $3, $4)
		`, courrierID, "RETARD", "ACTIVE", fmt.Sprintf("Courrier %s en retard depuis le %s", reference, dateFin.Format("2006-01-02")))
		
		database.DB.Exec("UPDATE courriers SET statut = 'EN_RETARD' WHERE id = $1", courrierID)
	}
}
