package database

import (
        "database/sql"
        "fmt"
        "os"
        "log"
        _ "github.com/lib/pq"
)

var DB *sql.DB

func Connect() error {
        databaseURL := os.Getenv("DATABASE_URL")
        if databaseURL == "" {
                return fmt.Errorf("DATABASE_URL n'est pas défini")
        }

        var err error
        DB, err = sql.Open("postgres", databaseURL)
        if err != nil {
                return fmt.Errorf("erreur lors de la connexion à la base de données: %w", err)
        }

        DB.SetMaxOpenConns(25)
        DB.SetMaxIdleConns(5)

        if err = DB.Ping(); err != nil {
                return fmt.Errorf("impossible de se connecter à la base de données: %w", err)
        }

        log.Println("✓ Connexion à la base de données établie")
        return nil
}

func InitSchema() error {
        schema, err := os.ReadFile("internal/database/schema.sql")
        if err != nil {
                return fmt.Errorf("erreur lors de la lecture du fichier schema.sql: %w", err)
        }

        _, err = DB.Exec(string(schema))
        if err != nil {
                return fmt.Errorf("erreur lors de l'initialisation du schéma: %w", err)
        }

        log.Println("✓ Schéma de base de données initialisé")
        return nil
}

func SeedData() error {
        var count int
        err := DB.QueryRow("SELECT COUNT(*) FROM permissions").Scan(&count)
        if err != nil {
                return fmt.Errorf("erreur lors de la vérification des données: %w", err)
        }

        if count > 0 {
                log.Println("✓ Données de base déjà présentes")
                return nil
        }

        seed, err := os.ReadFile("internal/database/seed.sql")
        if err != nil {
                return fmt.Errorf("erreur lors de la lecture du fichier seed.sql: %w", err)
        }

        _, err = DB.Exec(string(seed))
        if err != nil {
                return fmt.Errorf("erreur lors du seed des données: %w", err)
        }

        log.Println("✓ Données de base insérées")
        return nil
}

func Close() error {
        if DB != nil {
                return DB.Close()
        }
        return nil
}
