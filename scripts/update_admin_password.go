package main

import (
	"courrier-app/internal/database"
	"log"
)

func main() {
	// Connexion en utilisant la logique du projet (chargera .env si présent)
	if err := database.Connect(); err != nil {
		log.Fatalf("Impossible de se connecter à la BDD: %v", err)
	}
	defer database.Close()

	hash := "$2a$10$7gIjan5NoD95GiDbTHr4lOvk4w3Ky3.Q/4YGUHSrViHP3PVcbLoEW"
	email := "admin@courrier.local"

	res, err := database.DB.Exec("UPDATE utilisateurs SET mot_de_passe = $1 WHERE email = $2", hash, email)
	if err != nil {
		log.Fatalf("Erreur lors de la mise à jour du mot de passe: %v", err)
	}

	n, _ := res.RowsAffected()
	log.Printf("Mise à jour terminée, lignes affectées: %d", n)
}
