package main

import (
	"courrier-app/internal/database"
	"courrier-app/internal/handlers"
	"courrier-app/internal/middleware"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := database.Connect(); err != nil {
		log.Fatal("Erreur de connexion à la base de données:", err)
	}
	defer database.Close()

	if err := database.InitSchema(); err != nil {
		log.Fatal("Erreur d'initialisation du schéma:", err)
	}

	if err := database.SeedData(); err != nil {
		log.Println("Avertissement lors du seed des données:", err)
	}

	go startAlertChecker()

	router := gin.Default()

	router.Use(middleware.CORSMiddleware())

	router.Static("/static", "./static")
	router.StaticFile("/", "./templates/index.html")
	router.StaticFile("/login", "./templates/login.html")
	router.StaticFile("/dashboard", "./templates/dashboard.html")
	router.StaticFile("/courriers", "./templates/courriers.html")
	router.StaticFile("/courrier-form", "./templates/courrier-form.html")
	router.StaticFile("/imputations", "./templates/imputations.html")

	api := router.Group("/api")
	{
		api.POST("/login", handlers.Login)
		api.POST("/users", handlers.CreateUser)

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/me", handlers.GetCurrentUser)
			
			protected.GET("/courriers", handlers.GetCourriers)
			protected.POST("/courriers", handlers.CreateCourrier)
			protected.GET("/courriers/:id", handlers.GetCourrierByID)
			protected.PUT("/courriers/:id", handlers.UpdateCourrier)
			protected.DELETE("/courriers/:id", handlers.DeleteCourrier)
			protected.PATCH("/courriers/:id/statut", handlers.UpdateCourrierStatut)
			protected.GET("/courriers/:id/historique", handlers.GetCourrierHistorique)
			
			protected.GET("/imputations", handlers.GetImputations)
			protected.POST("/imputations", handlers.CreateImputation)
			protected.PUT("/imputations/:id", handlers.UpdateImputation)
			protected.DELETE("/imputations/:id", handlers.DeleteImputation)
			
			protected.GET("/services", handlers.GetServices)
			protected.POST("/services", handlers.CreateService)
			protected.PUT("/services/:id", handlers.UpdateService)
			protected.DELETE("/services/:id", handlers.DeleteService)
			
			protected.GET("/users", handlers.GetUsers)
			protected.GET("/roles", handlers.GetRoles)
			
			protected.GET("/notifications", handlers.GetNotifications)
			protected.PATCH("/notifications/:id/read", handlers.MarkNotificationAsRead)
			
			protected.GET("/alertes", handlers.GetAlertes)
			
			protected.GET("/stats", handlers.GetStats)
		}
	}

	log.Println("🚀 Serveur démarré sur http://0.0.0.0:5000")
	router.Run("0.0.0.0:5000")
}

func startAlertChecker() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		handlers.CheckAndCreateAlerts()
	}
}
