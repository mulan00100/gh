package models

import "time"

type Permission struct {
	ID          int       `json:"id"`
	Nom         string    `json:"nom"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Role struct {
	ID          int       `json:"id"`
	Nom         string    `json:"nom"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Utilisateur struct {
	ID               int       `json:"id"`
	NomUtilisateur   string    `json:"nom_utilisateur"`
	Email            string    `json:"email"`
	MotDePasse       string    `json:"-"`
	Actif            bool      `json:"actif"`
	RoleID           int       `json:"role_id"`
	Role             *Role     `json:"role,omitempty"`
	DateCreation     time.Time `json:"date_creation"`
	DateModification time.Time `json:"date_modification"`
}

type Service struct {
	ID                   int    `json:"id"`
	Nom                  string `json:"nom"`
	AutoriseConfidentiel bool   `json:"autorise_confidentiel"`
}

type Courrier struct {
	ID              int64      `json:"id"`
	Reference       string     `json:"reference"`
	Objet           string     `json:"objet"`
	Type            string     `json:"type"`
	Classification  string     `json:"classification"`
	Expediteur      *string    `json:"expediteur"`
	Destinateur     *string    `json:"destinateur"`
	ServiceConcerne *string    `json:"service_concerne"`
	DateReception   *time.Time `json:"date_reception"`
	DateEnvoi       *time.Time `json:"date_envoi"`
	Statut          string     `json:"statut"`
	CreatedAt       time.Time  `json:"created_at"`
}

type HistoriqueStatut struct {
	ID         int64     `json:"id"`
	CourrierID int64     `json:"courrier_id"`
	Statut     string    `json:"statut"`
	Motif      *string   `json:"motif"`
	ChangeAt   time.Time `json:"change_at"`
}

type Annotation struct {
	ID            int     `json:"id"`
	Intitule      string  `json:"intitule"`
	Description   *string `json:"description"`
	NiveauUrgence *string `json:"niveau_urgence"`
}

type Imputation struct {
	ID               int64      `json:"id"`
	CourrierID       int64      `json:"courrier_id"`
	AssigneParUser   *int       `json:"assigne_par_user"`
	AssigneAUser     *int       `json:"assigne_a_user"`
	AssigneAService  *int       `json:"assigne_a_service"`
	DateAffection    *time.Time `json:"date_affection"`
	DateDebut        *time.Time `json:"date_debut"`
	DateFin          *time.Time `json:"date_fin"`
	Commentaire      *string    `json:"commentaire"`
	Prioritaire      bool       `json:"prioritaire"`
	AssigneParNom    *string    `json:"assigne_par_nom,omitempty"`
	AssigneANom      *string    `json:"assigne_a_nom,omitempty"`
	ServiceNom       *string    `json:"service_nom,omitempty"`
}

type Alerte struct {
	ID                 int64     `json:"id"`
	CourrierID         int64     `json:"courrier_id"`
	Type               string    `json:"type"`
	Etat               *string   `json:"etat"`
	Message            *string   `json:"message"`
	DateDeclenchement  time.Time `json:"date_declenchement"`
}

type Notification struct {
	ID           int64     `json:"id"`
	Destinataire int       `json:"destinataire"`
	Objet        string    `json:"objet"`
	Contenu      *string   `json:"contenu"`
	Statut       string    `json:"statut"`
	CreatedAt    time.Time `json:"created_at"`
}

type PieceJointe struct {
	ID            int64     `json:"id"`
	CourrierID    int64     `json:"courrier_id"`
	CheminFichier string    `json:"chemin_fichier"`
	TailleOctets  *int64    `json:"taille_octets"`
	CreatedAt     time.Time `json:"created_at"`
}

type JournalSysteme struct {
	ID             int64     `json:"id"`
	TypeEvenement  string    `json:"type_evenement"`
	Message        *string   `json:"message"`
	DateCreation   time.Time `json:"date_creation"`
}

type JournalUtilisateur struct {
	ID             int64     `json:"id"`
	UtilisateurID  int       `json:"utilisateur_id"`
	Action         string    `json:"action"`
	AdresseIP      *string   `json:"adresse_ip"`
	DateCreation   time.Time `json:"date_creation"`
}

type LoginRequest struct {
	Email      string `json:"email" binding:"required"`
	MotDePasse string `json:"mot_de_passe" binding:"required"`
}

type LoginResponse struct {
	Token       string       `json:"token"`
	Utilisateur *Utilisateur `json:"utilisateur"`
}

type StatsResponse struct {
	TotalCourriers      int64            `json:"total_courriers"`
	CourrierEnAttente   int64            `json:"courrier_en_attente"`
	CourrierEnCours     int64            `json:"courrier_en_cours"`
	CourrierEnRetard    int64            `json:"courrier_en_retard"`
	CourrierTraite      int64            `json:"courrier_traite"`
	CourrierEntrant     int64            `json:"courrier_entrant"`
	CourrierSortant     int64            `json:"courrier_sortant"`
	AlertesActives      int64            `json:"alertes_actives"`
	ParService          map[string]int64 `json:"par_service"`
}
