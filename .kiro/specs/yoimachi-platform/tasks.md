# Plan d'Implémentation : Yoimachi Platform

## Vue d'ensemble

Implémentation incrémentale du compositeur d'infrastructure Yoimachi en Go. Le plan suit l'ordre du pipeline : modèles de données → parsing → catalogue → résolution → planification → génération → CLI, en s'assurant que chaque étape est testable et intégrée avant de passer à la suivante.

## Tâches

- [x] 1. Initialiser la structure monorepo et les modèles de données fondamentaux
  - [x] 1.1 Créer la structure de répertoires monorepo et les modules Go
    - Créer `cli/go.mod`, `engine/go.mod` avec les dépendances initiales (gopkg.in/yaml.v3, github.com/flyingmutant/rapid)
    - Créer les sous-packages vides : `engine/parser/`, `engine/catalog/`, `engine/resolver/`, `engine/planner/`, `engine/generator/`, `engine/runner/`
    - Créer les répertoires `catalog/stacks/`, `catalog/modules/`, `modules/`, `templates/`, `examples/`
    - Copier `engine/src/config.yaml` vers `engine/parser/testdata/v1_config.yaml` comme fixture de test V1 de référence
    - Copier `engine/scripts/compile.sh` vers `tools/compile.sh` et adapter pour le monorepo (deux modules Go)
    - _Exigences : 14.1, 14.2, 14.3, 14.4, 14.5, 14.6_

  - [x] 1.2 Implémenter les modèles de données Go dans `engine/`
    - Créer `engine/models.go` avec les types : `NormalizedModel`, `NormalizedWorkspace`, `AppConfig`, `ServiceConfig`, `WorkerConfig`
    - Créer `engine/manifest.go` avec les types : `StackManifest`, `ModuleManifest`, `OptionalServiceDef`, `OptionalWorkerDef`, `DestinationSource`
    - Créer `engine/plan.go` avec les types : `CompositionPlan`, `PlannedModule`, `ProviderConfig`
    - Créer `engine/graph.go` avec les types : `DependencyGraph`, `GraphNode`
    - Créer `engine/errors.go` avec les types : `YoimachiError`, `ValidationError`, `ValidationResult` et les méthodes associées
    - _Exigences : 1.1, 5.1, 6.1, 12.2, 15.1_

  - [x] 1.3 Implémenter les générateurs rapid pour les tests de propriétés
    - Créer `engine/testutil/generators.go` avec les générateurs : `GenNormalizedModel`, `GenNormalizedWorkspace`, `GenAppConfig`, `GenStackManifest`, `GenModuleManifest`, `GenCompositionPlan`, `GenModuleDAG`, `GenV1Config`, `GenV2Config`, `GenInvalidConfig`
    - S'assurer que les modèles générés sont valides et cohérents (destinations dans l'ensemble MVP, types de stack valides, etc.)
    - _Exigences : 1.1, 2.1, 5.4_

- [x] 2. Implémenter le Parseur Config V2
  - [x] 2.1 Implémenter le parsing YAML V2 dans `engine/parser/`
    - Créer `engine/parser/parser.go` avec les fonctions `Parse(filePath)` et `ParseBytes(content)`
    - Implémenter la détection de format (présence du champ `version: 2`)
    - Parser les workspaces, app config, services et workers vers le Modèle Normalisé
    - S'appuyer sur le pattern existant de `engine/src/parser.go` : structure `Workspace` (Provider/Domain/Modules), `yaml.Unmarshal` vers `map[string]Workspace`, `readConfigurationFile` — refactorer en remplaçant `log.Fatal` par des erreurs retournées
    - _Exigences : 1.1, 1.5_

  - [x] 2.2 Implémenter la résolution d'héritage entre workspaces
    - Implémenter la fusion profonde avec priorité au workspace enfant
    - Implémenter la détection de cycles d'héritage (ensemble de workspaces visités)
    - Retourner une erreur si le workspace parent référencé n'existe pas
    - _Exigences : 1.2, 1.3, 1.6, 1.7_

  - [x] 2.3 Implémenter la validation structurelle du modèle normalisé
    - Créer `engine/parser/validate.go` avec la fonction `Validate(model) []ValidationError`
    - Valider les champs obligatoires (`destination`, `app.type`) pour les workspaces sans héritage
    - Collecter toutes les erreurs en une seule passe
    - Inclure le chemin YAML, la valeur fournie et la valeur attendue dans chaque erreur
    - _Exigences : 1.4, 12.1, 12.2, 12.3_

  - [x] 2.4 Écrire le test de propriété P2 — Complétude du parsing V2
    - **Propriété 2 : Complétude du parsing V2**
    - **Valide : Exigence 1.1**

  - [x] 2.5 Écrire le test de propriété P3 — Fusion par héritage avec priorité enfant
    - **Propriété 3 : Fusion par héritage avec priorité enfant**
    - **Valide : Exigences 1.2, 1.3**

  - [x] 2.6 Écrire le test de propriété P18 — Champs obligatoires manquants
    - **Propriété 18 : Champs obligatoires manquants produisent des erreurs**
    - **Valide : Exigence 1.4**

  - [x] 2.7 Écrire le test de propriété P17 — Complétude des erreurs de validation
    - **Propriété 17 : Complétude des erreurs de validation**
    - **Valide : Exigences 12.2, 12.3**

  - [x] 2.8 Écrire le test de propriété P21 — Localisation des erreurs de parsing
    - **Propriété 21 : Localisation des erreurs de parsing**
    - **Valide : Exigences 1.5, 15.1**

- [x] 3. Implémenter le Parseur Config V1 et la migration
  - [x] 3.1 Implémenter le parsing YAML V1 dans `engine/parser/`
    - Ajouter la détection du format V1 (absence du champ `version`) dans `Parse`/`ParseBytes`
    - Mapper `provider` → `destination`, `modules` → structure `app`/`services` du Modèle Normalisé
    - Réutiliser directement le pattern de `engine/src/parser.go` (type `Workspace` avec `yaml:"provider"`, `yaml:"domain"`, `yaml:"modules"`) comme base du parsing V1
    - Utiliser `engine/src/config.yaml` (copié en `engine/parser/testdata/v1_config.yaml`) comme fixture de test de référence — ce fichier contient 3 workspaces, ancres YAML, modules function-php et dynamodb
    - _Exigences : 2.1, 2.2_

  - [x] 3.2 Écrire le test de propriété P4 — Parsing V1 et mapping des champs
    - **Propriété 4 : Parsing V1 et mapping des champs**
    - **Valide : Exigences 2.1, 2.2**

- [x] 4. Implémenter le Pretty Printer et le round-trip
  - [x] 4.1 Implémenter le Pretty Printer dans `engine/parser/`
    - Créer la fonction `PrettyPrint(model) ([]byte, error)` dans `engine/parser/prettyprint.go`
    - Ordonner les clés YAML de manière déterministe : version, workspaces, puis chaque workspace par ordre alphabétique
    - Émettre le champ `inherits` pour les workspaces héritants et omettre les champs identiques au parent
    - _Exigences : 13.1, 13.2, 13.3_

  - [x] 4.2 Écrire le test de propriété P1 — Round-trip sérialisation/parsing
    - **Propriété 1 : Aller-retour sérialisation/parsing**
    - **Valide : Exigences 2.5, 13.4**

  - [x] 4.3 Écrire le test de propriété P19 — Déterminisme du Pretty Printer
    - **Propriété 19 : Déterminisme du Pretty Printer**
    - **Valide : Exigences 13.1, 13.2**

  - [x] 4.4 Écrire le test de propriété P20 — Optimisation de l'héritage dans la sérialisation
    - **Propriété 20 : Optimisation de l'héritage dans la sérialisation**
    - **Valide : Exigence 13.3**

  - [x] 4.5 Écrire le test de propriété P5 — Équivalence de migration V1 → V2
    - **Propriété 5 : Équivalence de migration V1 → V2**
    - **Valide : Exigence 2.3**

- [x] 5. Checkpoint — Vérifier le parsing et la sérialisation
  - S'assurer que tous les tests passent, demander à l'utilisateur si des questions se posent.

- [x] 6. Implémenter le Catalogue (stacks et modules)
  - [x] 6.1 Créer les manifestes YAML MVP dans `catalog/`
    - Créer `catalog/stacks/symfony-web/stack.yaml` et `catalog/stacks/php-api-lambda/stack.yaml`
    - Créer `catalog/modules/web-php/module.yaml`, `catalog/modules/postgres/module.yaml`, `catalog/modules/redis/module.yaml`, `catalog/modules/network/module.yaml`, `catalog/modules/traefik/module.yaml`
    - _Exigences : 3.1, 4.1, 4.2_

  - [x] 6.2 Implémenter le chargement du catalogue dans `engine/catalog/`
    - Créer `engine/catalog/catalog.go` avec le type `Catalog` et la fonction `Load(catalogDir) (*Catalog, error)`
    - Implémenter `GetStack(name)` et `GetModule(name)` avec erreurs listant les éléments disponibles
    - Valider la cohérence au chargement : destinations supportées par les stacks vs modules
    - _Exigences : 3.1, 3.5, 4.1_

  - [x] 6.3 Écrire le test de propriété P6 — Chargement du catalogue
    - **Propriété 6 : Chargement du catalogue**
    - **Valide : Exigences 3.1, 4.1**

- [x] 7. Implémenter le Résolveur (stack + modules)
  - [x] 7.1 Implémenter la résolution de stack dans `engine/resolver/`
    - Créer `engine/resolver/resolver.go` avec `ResolveStack(catalog, workspace) (*ResolvedStack, error)`
    - Résoudre le type de stack en liste de modules de base + services optionnels activés
    - Retourner une erreur avec la liste des stacks disponibles si le type est inconnu
    - _Exigences : 3.2, 3.3, 3.4, 3.5_

  - [x] 7.2 Implémenter la résolution de modules dans `engine/resolver/`
    - Créer `ResolveModules(catalog, modules, destination) ([]*ResolvedModule, error)`
    - Résoudre chaque module en source Terraform concrète selon la destination
    - Vérifier les dépendances `requires`/`provides` entre modules
    - Retourner une erreur si un module ne supporte pas la destination demandée
    - _Exigences : 4.3, 4.4, 4.5, 4.6_

  - [x] 7.3 Écrire le test de propriété P7 — Résolution de stack et services
    - **Propriété 7 : Résolution de stack — présence des services selon leur état**
    - **Valide : Exigences 3.2, 3.3, 3.4**

  - [x] 7.4 Écrire le test de propriété P8 — Source Terraform par destination
    - **Propriété 8 : Résolution de module — source Terraform par destination**
    - **Valide : Exigence 4.3**

  - [x] 7.5 Écrire le test de propriété P9 — Satisfaction des dépendances
    - **Propriété 9 : Satisfaction des dépendances entre modules**
    - **Valide : Exigence 4.5**

  - [x] 7.6 Écrire le test de propriété P15 — Filtrage des modules par destination
    - **Propriété 15 : Filtrage des modules par destination**
    - **Valide : Exigence 10.5**

- [x] 8. Implémenter le Planificateur (graphe DAG + plan)
  - [x] 8.1 Implémenter la construction du graphe de dépendances dans `engine/planner/`
    - Créer `engine/planner/planner.go` avec `BuildGraph(modules) (*DependencyGraph, error)`
    - Implémenter la détection de cycles de dépendances avec message descriptif
    - _Exigences : 5.2, 5.3_

  - [x] 8.2 Implémenter la génération du plan de composition
    - Créer `Plan(graph, workspace) (*CompositionPlan, error)` avec tri topologique
    - Inclure les providers selon la destination (Docker → kreuzwerker/docker, AWS → hashicorp/aws)
    - Propager les variables utilisateur et les variables d'environnement dans les modules planifiés
    - _Exigences : 5.1, 5.2, 5.4, 5.5_

  - [x] 8.3 Écrire le test de propriété P10 — Ordre topologique respecte les dépendances
    - **Propriété 10 : Ordre topologique respecte les dépendances**
    - **Valide : Exigence 5.2**

- [x] 9. Checkpoint — Vérifier le pipeline jusqu'au plan de composition
  - S'assurer que tous les tests passent, demander à l'utilisateur si des questions se posent.

- [x] 10. Implémenter le Générateur Terraform
  - [x] 10.1 Implémenter la génération des fichiers Terraform dans `engine/generator/`
    - Créer `engine/generator/generator.go` avec `Generate(plan, outputDir) error` et `GenerateToBytes(plan) (map[string][]byte, error)`
    - Générer les fichiers : `main.tf`, `versions.tf`, `providers.tf`, `variables.tf`, `outputs.tf` et le sous-répertoire `modules/`
    - Inclure le commentaire d'en-tête `# Generated by Yoimachi — do not edit manually` dans chaque fichier `.tf`
    - Configurer le provider Docker (kreuzwerker/docker) pour la destination `docker`
    - Configurer le provider AWS (hashicorp/aws) pour la destination `aws-lambda`
    - S'inspirer des patterns de `engine/src/templates/modules.tf.tmpl` pour la génération des blocs module (itération variables, source, output par module) et de `locals.tf.tmpl` pour le pattern yamldecode
    - _Exigences : 6.1, 6.2, 6.3, 6.4, 6.6, 6.7_

  - [x] 10.2 Implémenter la propagation des variables et l'injection des env vars de service
    - Propager les variables utilisateur (php_version, document_root, entrypoint, domain) dans les blocs `module` Terraform
    - Injecter les variables d'environnement de connexion des services (postgres, redis) dans le module applicatif (web-php)
    - _Exigences : 6.5, 10.6, 11.4_

  - [x] 10.3 Écrire le test de propriété P12 — Structure des fichiers générés
    - **Propriété 12 : Structure des fichiers générés**
    - **Valide : Exigence 6.1**

  - [x] 10.4 Écrire le test de propriété P13 — En-tête de fichier généré
    - **Propriété 13 : En-tête de fichier généré**
    - **Valide : Exigence 6.4**

  - [x] 10.5 Écrire le test de propriété P14 — Propagation des variables utilisateur
    - **Propriété 14 : Propagation des variables utilisateur**
    - **Valide : Exigences 6.5, 10.6**

  - [x] 10.6 Écrire le test de propriété P16 — Injection des variables d'environnement de service
    - **Propriété 16 : Injection des variables d'environnement de service**
    - **Valide : Exigence 11.4**

- [x] 11. Implémenter les modules Terraform MVP
  - [x] 11.1 Créer les modules Terraform Docker (network, web-php, traefik, postgres, redis)
    - Migrer `modules/network/` (resource.tf + variables.tf + output.tf) vers `modules/network/terraform/docker/` — le module est complet et fonctionnel, déplacer tel quel
    - Migrer `modules/function-php/docker/` vers `modules/web-php/terraform/docker/` — renommer function-php → web-php, harmoniser les variables (name/network/php_version/domain sont déjà cohérentes)
    - Migrer `modules/traefik/` vers `modules/traefik/terraform/docker/` — déplacer avec l'intégralité du répertoire `image/` (Dockerfile Traefik v2.2, traefik.yaml, dynamic_conf.yaml, SSL certs, generate-ssl.sh, openssl.cnf)
    - Créer `modules/postgres/terraform/docker/` en s'inspirant du bloc postgres dans `templates/symfony/terraform/docker/resources.tf` (docker_image postgres, docker_container avec env POSTGRES_USER/PASSWORD, volume postgres-data)
    - Créer `modules/redis/terraform/docker/` en s'inspirant du cookbook Redis dans `templates/symfony/README.md` (docker_image redis:6.2, docker_container avec volume redis-data)
    - _Exigences : 10.1, 10.2, 10.3, 11.1, 11.2_

  - [x] 11.2 Créer les modules Terraform AWS Lambda (web-php, postgres, redis)
    - Migrer `modules/function-php/aws/` vers `modules/web-php/terraform/aws-lambda/` — moderniser les API dépréciées : remplacer `aws_s3_bucket_object` par `aws_s3_object`, supprimer `acl = "private"` inline et utiliser `aws_s3_bucket_acl` séparé, mettre à jour la version du provider AWS
    - Créer `modules/postgres/terraform/aws/` avec les ressources RDS (pas d'existant à migrer)
    - Créer `modules/redis/terraform/aws/` avec les ressources ElastiCache (pas d'existant à migrer)
    - _Exigences : 10.4, 10.5, 11.3_

- [x] 12. Implémenter l'Exécuteur Terraform dans `engine/runner/`
  - [x] 12.1 Implémenter le Runner Terraform
    - Créer `engine/runner/runner.go` avec le type `Runner` et les méthodes `Init()`, `Plan()`, `Apply()`, `Destroy()`
    - Détecter automatiquement `terraform` ou `tofu` disponible sur le système
    - Capturer et formater la sortie d'erreur Terraform pour l'affichage utilisateur
    - _Exigences : 7.4, 7.5, 8.1, 15.3_

- [x] 13. Checkpoint — Vérifier le pipeline complet de génération
  - S'assurer que tous les tests passent, demander à l'utilisateur si des questions se posent.

- [x] 14. Implémenter le CLI Yoimachi
  - [x] 14.1 Créer le point d'entrée CLI et le framework de commandes
    - Créer `cli/cmd/yoimachi/main.go` comme point d'entrée
    - Créer `cli/internal/commands/root.go` avec le parsing des commandes et le flag `--workspace`
    - Implémenter l'affichage de l'aide quand aucune commande n'est fournie
    - Implémenter la suggestion de commandes similaires pour les commandes inconnues
    - _Exigences : 7.7, 7.8, 9.1, 9.2, 9.3, 9.4_

  - [x] 14.2 Implémenter les commandes principales (validate, generate, plan, up, down)
    - Implémenter `ValidateCommand` : valider la configuration et afficher le rapport (nombre de workspaces et modules validés)
    - Implémenter `GenerateCommand` : exécuter le Moteur_Composition et écrire les fichiers Terraform
    - Implémenter `PlanCommand` : générer puis invoquer `terraform plan`
    - Implémenter `UpCommand` : générer puis invoquer `terraform apply`
    - Implémenter `DownCommand` : invoquer `terraform destroy`
    - _Exigences : 7.2, 7.3, 7.4, 7.5, 8.1, 12.4_

  - [x] 14.3 Implémenter les commandes secondaires (new, migrate, doctor, logs, status)
    - Implémenter `NewCommand` : créer un répertoire projet avec config v2 pré-remplie depuis `templates/`
    - Implémenter `MigrateCommand` : parser V1, convertir via Pretty Printer en V2, écrire le résultat
    - Implémenter `DoctorCommand` : vérifier Terraform/OpenTofu, Docker, credentials cloud et afficher le rapport
    - Implémenter `LogsCommand` : afficher les logs agrégés des conteneurs Docker du workspace
    - Implémenter `StatusCommand` : afficher l'état courant de l'infrastructure
    - _Exigences : 7.1, 7.6, 2.3, 2.4, 8.2, 8.3, 8.4, 15.4_

  - [x] 14.4 Implémenter le formatage de sortie CLI dans `cli/internal/ui/`
    - Créer le package `cli/internal/ui/` pour le formatage des erreurs avec couleurs et indentation
    - Formater les erreurs `YoimachiError` avec contexte (fichier, ligne, chemin YAML, suggestion)
    - Formater les rapports de validation et les résultats de commandes
    - _Exigences : 15.1, 15.2, 15.3, 15.4_

  - [x] 14.5 Écrire le test de propriété P22 — Sélection de workspace par flag
    - **Propriété 22 : Sélection de workspace par flag**
    - **Valide : Exigence 9.1**

- [x] 15. Créer les templates de projet et les exemples de régression
  - [x] 15.1 Créer les templates de projet dans `templates/`
    - Restructurer `templates/symfony/` : conserver les Docker images existantes (php-base, frontend, builder, postgres, router, worker issues du JoliCode Docker Starter), supprimer le Terraform inline (`terraform/docker/resources.tf`, `terraform/aws-lambda/`), ajouter un `yoimachi.yaml` v2 pré-rempli
    - Conserver `templates/symfony/application/public/index.php` comme squelette PHP minimal
    - S'inspirer du `templates/symfony/Makefile` existant pour les commandes d'installation de frameworks (install-symfony, install-laravel, install-apip) à intégrer dans `yoimachi new`
    - Créer `templates/laravel/` avec un fichier `yoimachi.yaml` v2 pré-rempli pour une stack Laravel (placeholder)
    - _Exigences : 7.1, 14.5_

  - [x] 15.2 Créer les fixtures de régression dans `examples/`
    - Créer `examples/symfony-docker/` avec une configuration v2 complète et la sortie Terraform attendue
    - Créer `examples/php-api-lambda/` avec une configuration v2 complète et la sortie Terraform attendue
    - Créer `examples/v1-migration/` avec une configuration v1 et la sortie v2 attendue après migration
    - _Exigences : 14.6_

- [x] 16. Test d'intégration bout en bout et déterminisme
  - [x] 16.1 Écrire le test de propriété P11 — Déterminisme bout en bout
    - **Propriété 11 : Déterminisme bout en bout**
    - Créer `engine/integration_test.go` vérifiant que deux exécutions du pipeline complet produisent des résultats identiques
    - **Valide : Exigences 5.4, 6.3**

  - [x] 16.2 Implémenter les tests de snapshot
    - Comparer la sortie générée pour les exemples `examples/symfony-docker/` et `examples/php-api-lambda/` avec les fichiers de référence
    - Supporter le flag `--update-snapshots` pour mettre à jour les références
    - _Exigences : 6.2, 6.3_

- [x] 17. Checkpoint final — Validation complète
  - S'assurer que tous les tests passent, demander à l'utilisateur si des questions se posent.

## Notes

- Toutes les tâches sont obligatoires, y compris les tests de propriétés
- Chaque tâche référence les exigences spécifiques pour la traçabilité
- Les checkpoints permettent une validation incrémentale
- Les tests de propriétés valident les propriétés universelles de correction via rapid
- Les tests unitaires et de snapshot valident les cas spécifiques et la régression
- Langage d'implémentation : Go (continuité avec le codebase existant)
- Bibliothèque PBT : github.com/flyingmutant/rapid
