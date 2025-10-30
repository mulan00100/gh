package handlers

import (
	"courrier-app/internal/database"
	"courrier-app/internal/models"
	"courrier-app/internal/utils"
	"database/sql"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	var user models.Utilisateur
	var role models.Role
	
	query := `
		SELECT u.id, u.nom_utilisateur, u.email, u.mot_de_passe, u.actif, u.role_id,
		       r.id, r.nom, r.description
		FROM utilisateurs u
		JOIN roles r ON u.role_id = r.id
		WHERE u.email = $1
	`
	
	err := database.DB.QueryRow(query, req.Email).Scan(
		&user.ID, &user.NomUtilisateur, &user.Email, &user.MotDePasse, 
		&user.Actif, &user.RoleID,
		&role.ID, &role.Nom, &role.Description,
	)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email ou mot de passe incorrect"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la connexion"})
		return
	}

	if !user.Actif {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Compte désactivé"})
		return
	}

	if !utils.CheckPasswordHash(req.MotDePasse, user.MotDePasse) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Email ou mot de passe incorrect"})
		return
	}

	token, err := utils.GenerateJWT(user.ID, user.Email, user.RoleID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la génération du token"})
		return
	}

	user.Role = &role

	ipAddress := c.ClientIP()
	database.DB.Exec(
		"INSERT INTO journaux_utilisateurs (utilisateur_id, action, adresse_ip) VALUES ($1, $2, $3)",
		user.ID, "LOGIN", ipAddress,
	)

	c.JSON(http.StatusOK, models.LoginResponse{
		Token:       token,
		Utilisateur: &user,
	})
}

func CreateUser(c *gin.Context) {
	var user models.Utilisateur
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Données invalides"})
		return
	}

	hashedPassword, err := utils.HashPassword(user.MotDePasse)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors du hashage du mot de passe"})
		return
	}

	query := `
		INSERT INTO utilisateurs (nom_utilisateur, email, mot_de_passe, actif, role_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, date_creation, date_modification
	`

	err = database.DB.QueryRow(
		query,
		user.NomUtilisateur, user.Email, hashedPassword, user.Actif, user.RoleID,
	).Scan(&user.ID, &user.DateCreation, &user.DateModification)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Erreur lors de la création de l'utilisateur"})
		return
	}

	userID, _ := c.Get("user_id")
	database.DB.Exec(
		"INSERT INTO journaux_systeme (type_evenement, message) VALUES ($1, $2)",
		"USER_CREATED", "Utilisateur créé: "+user.NomUtilisateur+" par user_id: "+string(rune(userID.(int))),
	)

	c.JSON(http.StatusCreated, user)
}

func GetCurrentUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Non authentifié"})
		return
	}

	var user models.Utilisateur
	var role models.Role

	query := `
		SELECT u.id, u.nom_utilisateur, u.email, u.actif, u.role_id,
		       r.id, r.nom, r.description
		FROM utilisateurs u
		JOIN roles r ON u.role_id = r.id
		WHERE u.id = $1
	`

	err := database.DB.QueryRow(query, userID).Scan(
		&user.ID, &user.NomUtilisateur, &user.Email, &user.Actif, &user.RoleID,
		&role.ID, &role.Nom, &role.Description,
	)

	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Utilisateur non trouvé"})
		return
	}

	user.Role = &role
	c.JSON(http.StatusOK, user)
}
