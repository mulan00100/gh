-- Base de données : courriers
-- Converti de MySQL vers PostgreSQL

-- Table des permissions
CREATE TABLE IF NOT EXISTS permissions (
  id SERIAL PRIMARY KEY,
  nom VARCHAR(150) NOT NULL UNIQUE,
  description VARCHAR(255),
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table des rôles
CREATE TABLE IF NOT EXISTS roles (
  id SERIAL PRIMARY KEY,
  nom VARCHAR(100) NOT NULL UNIQUE,
  description VARCHAR(255),
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table des utilisateurs
CREATE TABLE IF NOT EXISTS utilisateurs (
  id SERIAL PRIMARY KEY,
  nom_utilisateur VARCHAR(100) NOT NULL UNIQUE,
  email VARCHAR(190) NOT NULL UNIQUE,
  mot_de_passe VARCHAR(255) NOT NULL,
  actif BOOLEAN NOT NULL DEFAULT TRUE,
  role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE RESTRICT ON UPDATE CASCADE,
  date_creation TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  date_modification TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table des services
CREATE TABLE IF NOT EXISTS services (
  id SERIAL PRIMARY KEY,
  nom VARCHAR(120) NOT NULL UNIQUE,
  autorise_confidentiel BOOLEAN NOT NULL DEFAULT FALSE
);

-- Table des courriers
CREATE TABLE IF NOT EXISTS courriers (
  id BIGSERIAL PRIMARY KEY,
  reference VARCHAR(100) NOT NULL UNIQUE,
  objet VARCHAR(300) NOT NULL,
  type VARCHAR(20) NOT NULL CHECK (type IN ('ENTRANT','SORTANT')),
  classification VARCHAR(20) NOT NULL DEFAULT 'ORDINAIRE' CHECK (classification IN ('ORDINAIRE','CONFIDENTIEL')),
  expediteur VARCHAR(200),
  destinateur VARCHAR(200),
  service_concerne VARCHAR(200),
  date_reception DATE,
  date_envoi DATE,
  statut VARCHAR(20) NOT NULL DEFAULT 'EN_ATTENTE' CHECK (statut IN ('EN_ATTENTE','EN_COURS','EN_RETARD','TRAITE')),
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table des historiques de statut
CREATE TABLE IF NOT EXISTS historiques_statut (
  id BIGSERIAL PRIMARY KEY,
  courrier_id BIGINT NOT NULL REFERENCES courriers(id) ON DELETE CASCADE,
  statut VARCHAR(20) NOT NULL CHECK (statut IN ('EN_ATTENTE','EN_COURS','EN_RETARD','TRAITE')),
  motif VARCHAR(300),
  change_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_hs_courrier ON historiques_statut(courrier_id);

-- Table des annotations
CREATE TABLE IF NOT EXISTS annotations (
  id SERIAL PRIMARY KEY,
  intitule VARCHAR(200) NOT NULL,
  description TEXT,
  niveau_urgence VARCHAR(50)
);

-- Table des imputations
CREATE TABLE IF NOT EXISTS imputations (
  id BIGSERIAL PRIMARY KEY,
  courrier_id BIGINT NOT NULL REFERENCES courriers(id) ON DELETE CASCADE,
  assigne_par_user INTEGER REFERENCES utilisateurs(id),
  assigne_a_user INTEGER REFERENCES utilisateurs(id),
  assigne_a_service INTEGER REFERENCES services(id),
  date_affection DATE,
  date_debut DATE,
  date_fin DATE,
  commentaire TEXT,
  prioritaire BOOLEAN NOT NULL DEFAULT FALSE
);

CREATE INDEX IF NOT EXISTS idx_imp_courrier ON imputations(courrier_id);
CREATE INDEX IF NOT EXISTS idx_imp_a_user ON imputations(assigne_a_user);
CREATE INDEX IF NOT EXISTS idx_imp_a_service ON imputations(assigne_a_service);

-- Table de liaison imputations_annotations
CREATE TABLE IF NOT EXISTS imputations_annotations (
  imputation_id BIGINT NOT NULL REFERENCES imputations(id) ON DELETE CASCADE,
  annotation_id INTEGER NOT NULL REFERENCES annotations(id) ON DELETE CASCADE,
  PRIMARY KEY (imputation_id, annotation_id)
);

-- Table des alertes
CREATE TABLE IF NOT EXISTS alertes (
  id BIGSERIAL PRIMARY KEY,
  courrier_id BIGINT NOT NULL REFERENCES courriers(id) ON DELETE CASCADE,
  type VARCHAR(100) NOT NULL,
  etat VARCHAR(50),
  message TEXT,
  date_declenchement TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_alertes_courrier ON alertes(courrier_id);

-- Table des notifications
CREATE TABLE IF NOT EXISTS notifications (
  id BIGSERIAL PRIMARY KEY,
  destinataire INTEGER NOT NULL REFERENCES utilisateurs(id) ON DELETE CASCADE,
  objet VARCHAR(200) NOT NULL,
  contenu TEXT,
  statut VARCHAR(20) NOT NULL DEFAULT 'EN_ATTENTE' CHECK (statut IN ('EN_ATTENTE','ENVOYE','ECHEC','LU')),
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notif_dest ON notifications(destinataire);

-- Table des pièces jointes
CREATE TABLE IF NOT EXISTS pieces_jointes (
  id BIGSERIAL PRIMARY KEY,
  courrier_id BIGINT NOT NULL REFERENCES courriers(id) ON DELETE CASCADE,
  chemin_fichier VARCHAR(500) NOT NULL,
  taille_octets BIGINT,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_pj_courrier ON pieces_jointes(courrier_id);

-- Table des liens correspondants
CREATE TABLE IF NOT EXISTS liens_correspondants (
  id BIGSERIAL PRIMARY KEY,
  courrier_id BIGINT NOT NULL REFERENCES courriers(id) ON DELETE CASCADE,
  intitule VARCHAR(200) NOT NULL,
  valeur VARCHAR(500)
);

CREATE INDEX IF NOT EXISTS idx_lc_courrier ON liens_correspondants(courrier_id);

-- Table des journaux système
CREATE TABLE IF NOT EXISTS journaux_systeme (
  id BIGSERIAL PRIMARY KEY,
  type_evenement VARCHAR(100) NOT NULL,
  message TEXT,
  date_creation TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table des journaux utilisateurs
CREATE TABLE IF NOT EXISTS journaux_utilisateurs (
  id BIGSERIAL PRIMARY KEY,
  utilisateur_id INTEGER NOT NULL REFERENCES utilisateurs(id) ON DELETE CASCADE,
  action VARCHAR(255) NOT NULL,
  adresse_ip VARCHAR(45),
  date_creation TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Table de liaison roles_permissions
CREATE TABLE IF NOT EXISTS roles_permissions (
  id SERIAL PRIMARY KEY,
  role_id INTEGER NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
  permission_id INTEGER NOT NULL REFERENCES permissions(id) ON DELETE RESTRICT,
  date_creation TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  UNIQUE (role_id, permission_id)
);

-- Table de liaison utilisateurs_permissions
CREATE TABLE IF NOT EXISTS utilisateurs_permissions (
  utilisateur_id INTEGER NOT NULL REFERENCES utilisateurs(id) ON DELETE CASCADE,
  permission_id INTEGER NOT NULL REFERENCES permissions(id) ON DELETE CASCADE,
  PRIMARY KEY (utilisateur_id, permission_id)
);
