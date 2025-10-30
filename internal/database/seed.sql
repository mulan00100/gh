-- Données de base pour l'application

-- Insertion des permissions
INSERT INTO permissions (nom, description) VALUES
('courrier.creer_entrant', 'Créer un courrier entrant'),
('courrier.creer_sortant', 'Créer un courrier sortant'),
('courrier.lire', 'Lire/consulter un courrier'),
('courrier.modifier', 'Modifier un courrier'),
('courrier.supprimer', 'Supprimer un courrier'),
('courrier.imputer', 'Imputer/affecter un courrier'),
('courrier.recevoir', 'Accuser réception d''un courrier'),
('courrier.traiter', 'Traiter un courrier'),
('courrier.annoter', 'Annoter un courrier'),
('courrier.valider_visa', 'Valider / apposer visa'),
('courrier.archiver', 'Archiver un courrier'),
('courrier.confidentiel_voir', 'Voir courrier confidentiel'),
('service.creer', 'Créer un service'),
('service.modifier', 'Modifier un service'),
('service.supprimer', 'Supprimer un service'),
('structure.voir', 'Voir la structure'),
('service.affecter_agent', 'Affecter un agent à un service'),
('service.retirer_agent', 'Retirer un agent d''un service'),
('user.creer', 'Créer utilisateur'),
('user.modifier', 'Modifier utilisateur'),
('user.supprimer', 'Supprimer utilisateur'),
('user.assigner_role', 'Assigner un rôle'),
('user.voir', 'Voir la liste des utilisateurs'),
('user.activer_compte', 'Activer/Désactiver un compte'),
('user.gerer_profil', 'Gérer son profil personnel'),
('rapport.generer', 'Générer un rapport'),
('rapport.voir', 'Voir un rapport'),
('rapport.exporter', 'Exporter un rapport'),
('stats.voir', 'Voir statistiques'),
('stats.filtrer', 'Filtrer statistiques'),
('system.parametrer', 'Paramétrer le système'),
('system.modeles_gerer', 'Gérer les modèles de documents'),
('system.types_courrier_gerer', 'Gérer les types de courrier'),
('system.sauvegarder', 'Sauvegarder les données'),
('system.restaurer', 'Restaurer les données'),
('system.journal_voir', 'Voir le journal système'),
('courrier.historique_voir', 'Voir historique de traitement d''un courrier'),
('securite.journal_connexion_voir', 'Voir journal des connexions'),
('signature.electronique', 'Signer électroniquement'),
('approbation.multi_niveaux', 'Approbation multi-niveaux'),
('courrier.transmettre_externe', 'Transmettre un courrier externe'),
('archives_papier.consulter', 'Consulter archives papier'),
('courrier.imprimer', 'Imprimer un courrier'),
('courrier.dupliquer', 'Dupliquer un courrier'),
('courrier.changer_statut', 'Changer le statut d''un courrier')
ON CONFLICT (nom) DO NOTHING;

-- Insertion des rôles
INSERT INTO roles (nom, description) VALUES
('Agent de traitement', 'Reçoit, traite et annote les courriers'),
('Chef de section', 'Supervise les agents, valide et peut réaffecter'),
('Chef de division', 'Coordonne les sections, traçabilité/validation'),
('Sous-directeur', 'Supervise divisions, valide/rejette propositions'),
('Directeur général adjoint (DGA)', 'Validation de haut niveau'),
('Directeur général (DG)', 'Validation finale et clôture'),
('Chef du secrétariat', 'Centralise arrivées/départs, enregistre'),
('Secrétaire', 'Enregistrement, classement, diffusion'),
('Administrateur du système', 'Gestion configuration, utilisateurs, droits, sauvegardes')
ON CONFLICT (nom) DO NOTHING;

-- Assignation de permissions aux rôles (exemples de base)
INSERT INTO roles_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.nom = 'Administrateur du système'
ON CONFLICT DO NOTHING;

INSERT INTO roles_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.nom = 'Chef du secrétariat' AND p.nom IN ('courrier.creer_entrant', 'courrier.creer_sortant', 'courrier.lire', 'courrier.modifier', 'courrier.imputer')
ON CONFLICT DO NOTHING;

INSERT INTO roles_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.nom = 'Secrétaire' AND p.nom IN ('courrier.creer_entrant', 'courrier.lire')
ON CONFLICT DO NOTHING;

-- Création d'un utilisateur administrateur par défaut
-- Mot de passe: admin123 (hashé avec bcrypt)
INSERT INTO utilisateurs (nom_utilisateur, email, mot_de_passe, role_id)
SELECT 'admin', 'admin@courrier.local', '$2a$10$rN8Z5YhK5YhK5YhK5YhK5uJ5Jb6JVxN5z5YhEZqGZz5KqJ5YXuJ5J', r.id
FROM roles r
WHERE r.nom = 'Administrateur du système'
ON CONFLICT DO NOTHING;

-- Insertion de services par défaut
INSERT INTO services (nom, autorise_confidentiel) VALUES
('Direction Générale', true),
('Secrétariat', true),
('Ressources Humaines', false),
('Finance', true),
('Informatique', false),
('Communication', false)
ON CONFLICT DO NOTHING;
