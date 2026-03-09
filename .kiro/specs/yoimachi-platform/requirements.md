# Document d'Exigences — Yoimachi Platform

## Introduction

Yoimachi est un compositeur d'infrastructure orienté application pour les applications web. Il permet aux développeurs de décrire leur stack applicative en YAML, de générer un environnement Terraform/OpenTofu reproductible, de tourner en local et de déployer vers des destinations cloud avec la même intention.

Ce document couvre l'évolution du codebase existant (tf-compose, tf-web-modules, tf-starter) vers la plateforme Yoimachi, en se concentrant sur le périmètre MVP : destinations docker et aws-lambda, stacks symfony-web et php-api-lambda, et les modules fondamentaux.

## Inventaire du Code Existant et Réutilisation

Cette section documente précisément ce qui existe dans le codebase actuel (tf-compose, tf-web-modules, tf-starter) et comment chaque élément se mappe vers Yoimachi. Toute implémentation doit partir de cet inventaire pour maximiser la réutilisation et minimiser les régressions.

### 1. Engine (tf-compose) — `engine/src/`

**Réutilisable :**

- `parser.go` : Structure `Configuration` et `Workspace` (Provider/Domain/Modules `map[string]map[string]string`), fonctions `NewConfiguration`, `importWorkspaces`, `readConfigurationFile` — base du parseur V1. Le pattern YAML → Go struct via `yaml.v3` est directement réutilisable.
- `compose.go` : Pattern de composition workspace → template → output. L'approche `embed.FS` pour les templates Go est réutilisable. La boucle workspace → modules → variables est le squelette du pipeline.
- `config.yaml` : Fichier de test V1 réel avec 3 workspaces (default/dev/prod), ancres YAML (`&modules`/`*modules`), modules function-php et dynamodb — sert de fixture de test pour le parseur V1.
- `templates/*.tmpl` : `modules.tf.tmpl` montre le pattern de génération de blocs module Terraform avec variables itérées, source conditionnelle, et output par module. `locals.tf.tmpl` montre le pattern `yamldecode` + workspace selection. Ces templates sont la base de la stratégie de génération.

**À refactorer :**

- Le parseur actuel ne supporte que V1 (pas de champ version, pas d'héritage, pas de structure app/services)
- La génération actuelle écrit sur stdout, pas dans des fichiers
- Pas de validation, pas de graphe de dépendances
- `go 1.18` à upgrader

### 2. Modules Terraform — `modules/`

**Directement réutilisables (à déplacer dans la nouvelle structure) :**

- `modules/network/` → `modules/network/terraform/docker/` : Module réseau Docker complet et fonctionnel (docker_network, variables name, outputs id/name)
- `modules/function-php/docker/` → `modules/web-php/terraform/docker/` : Module PHP Docker avec Bref FPM (gateway + PHP-FPM containers, Traefik labels, volume mounts, variables name/network/php_version/domain)
- `modules/function-php/aws/` → `modules/web-php/terraform/aws-lambda/` : Module Lambda complet (S3 bucket, archive_file, Lambda function avec Bref layers, API Gateway v2, CloudWatch, IAM roles, variables project_name/php_layer/entrypoint/aws_region/env)
- `modules/traefik/` → `modules/traefik/terraform/docker/` : Module Traefik complet avec image custom (Dockerfile, traefik.yaml, dynamic_conf.yaml, SSL certs, generate-ssl.sh, openssl.cnf)

**Pattern de provider-switching existant :**

- `modules/function-php/resource.tf` montre le pattern `count = var.current_provider == "docker" ? 1 : 0` pour le conditional loading par provider. Ce pattern est remplacé dans Yoimachi par la résolution de destination au niveau du catalogue, mais il documente l'intention originale.

**À moderniser :**

- Les modules AWS utilisent des API dépréciées (`aws_s3_bucket.acl`, `aws_s3_bucket_object`)
- Les noms de variables ne sont pas cohérents entre modules (`project_name` vs `name`, `domain` vs `project_domain`)
- Le module `notifications/` est un clone de `function-php/` — à évaluer si c'est un module distinct ou un pattern à généraliser

### 3. Template Symfony — `templates/symfony/`

**Directement réutilisable comme base du template `yoimachi new symfony` :**

- `application/public/index.php` : Squelette PHP minimal
- `terraform/docker/` : Stack Docker complète inspirée JoliCode Docker Starter :
  - `images/php-base/Dockerfile` : Image PHP base Debian avec Sury repo, PHP extensions (apcu, bcmath, cli, curl, fpm, intl, mbstring, pgsql, uuid, xml, zip), user mapping
  - `images/frontend/Dockerfile` : Nginx + PHP-FPM + runit, config nginx.conf avec fastcgi
  - `images/builder/Dockerfile` : Image de build avec Node.js, Composer, PHPStan, PHP-CS-Fixer, sudo
  - `images/postgres/Dockerfile` : PostgreSQL 12
  - `images/router/Dockerfile` : Traefik v2.2 avec SSL config
  - `images/worker/Dockerfile` : Worker avec entrypoint conditionnel (PROJECT_START_WORKERS)
  - `resources.tf` : Terraform complet (network, router, php-base, builder, frontend, postgres) avec labels Traefik, volumes, env vars
  - `variables.tf` : project_name, project_domain, php_version, env
  - `output.tf` : Frontend URL, Postgres info
- `terraform/aws-lambda/` : Stack Lambda complète (identique à `modules/function-php/aws/`)
- `Makefile` : Commandes start/stop/restart/destroy/logs + installers Symfony/Laravel/APIP + lambda-deploy — le pattern de commandes est la base de la CLI Yoimachi

**À adapter :**

- Le template actuel est autonome (tout le Terraform est inline), dans Yoimachi il doit générer un `yoimachi.yaml` et laisser le moteur composer les modules
- Les Docker images (php-base, frontend, builder, worker) sont des assets précieux à conserver dans le template, pas dans les modules Terraform
- Le Makefile est remplacé par la CLI Yoimachi mais les commandes d'installation de frameworks (install-symfony, install-laravel, install-apip) pourraient être intégrées dans `yoimachi new`

### 4. Build system — `engine/Makefile` + `engine/scripts/compile.sh`

**Réutilisable :**

- `compile.sh` : Cross-compilation Go (darwin/linux × 386/amd64) — base du build system Yoimachi
- `Makefile` : Pattern Docker-based Go build (golang:1.18 image, volume mounts) — à adapter pour le monorepo

## Glossaire

- **Yoimachi_CLI** : Interface en ligne de commande Go, point d'entrée utilisateur pour toutes les opérations (new, init, validate, generate, plan, up, down, logs, status, migrate, doctor)
- **Moteur_Composition** : Cœur du système qui orchestre le pipeline complet : parsing → modèle normalisé → résolution de stack → résolution de modules → graphe de dépendances → plan → génération de fichiers
- **Parseur_Config** : Composant qui lit et valide les fichiers de configuration YAML (v1 et v2) et produit un modèle normalisé interne
- **Résolveur_Stack** : Composant qui résout un type de stack (ex: symfony-web) en liste de modules requis, optionnels et workers à partir du manifeste de stack
- **Résolveur_Module** : Composant qui résout chaque module en source Terraform concrète selon la destination choisie, à partir du manifeste de module
- **Générateur_Terraform** : Composant qui produit les fichiers Terraform/OpenTofu déterministes à partir du plan de composition
- **Exécuteur_Terraform** : Composant qui invoque les commandes Terraform/OpenTofu (init, plan, apply, destroy) sur les fichiers générés
- **Catalogue** : Ensemble des manifestes de stacks et de modules, avec métadonnées, défauts et règles de validation
- **Manifeste_Stack** : Fichier YAML décrivant l'identité d'une stack, ses modules de base, services optionnels, workers, défauts et destinations supportées
- **Manifeste_Module** : Fichier YAML décrivant ce qu'un module fait, ses dépendances, ce qu'il fournit, et les chemins Terraform par destination
- **Destination** : Cible d'exécution de l'infrastructure (docker, aws-lambda, aws-ecs, etc.)
- **Workspace** : Environnement nommé (local, dev, preprod, prod) avec sa propre destination, domaine et configuration
- **Configuration_V1** : Format YAML hérité de tf-compose (clés de premier niveau = workspaces, avec provider/domain/modules)
- **Configuration_V2** : Nouveau format YAML Yoimachi avec version: 2, structure app/services/workers, héritage entre workspaces
- **Modèle_Normalisé** : Représentation interne unifiée produite par le Parseur_Config, indépendante du format de configuration source
- **Plan_Composition** : Structure de données décrivant l'ensemble des fichiers Terraform à générer pour un workspace donné
- **Pretty_Printer_Config** : Composant qui sérialise un Modèle_Normalisé en fichier YAML Configuration_V2 valide

## Exigences

### Exigence 1 : Parsing de la Configuration V2

**User Story :** En tant que développeur web, je veux décrire ma stack applicative dans un fichier YAML v2, afin que Yoimachi comprenne mon application et génère l'infrastructure correspondante.

#### Critères d'acceptation

1. WHEN un fichier YAML avec `version: 2` est fourni, THE Parseur_Config SHALL parser le fichier et produire un Modèle_Normalisé contenant les workspaces, la configuration app, les services et les workers
2. WHEN un workspace déclare `inherits: <autre_workspace>`, THE Parseur_Config SHALL fusionner la configuration du workspace parent avec les surcharges du workspace enfant
3. WHEN la fusion par héritage est appliquée, THE Parseur_Config SHALL donner priorité aux valeurs du workspace enfant sur celles du workspace parent pour chaque champ surchargé
4. WHEN un champ obligatoire (destination, app.type) est absent d'un workspace sans héritage, THE Parseur_Config SHALL retourner une erreur de validation indiquant le champ manquant et le workspace concerné
5. IF le fichier YAML contient une erreur de syntaxe, THEN THE Parseur_Config SHALL retourner une erreur descriptive incluant le numéro de ligne et la nature de l'erreur
6. IF un workspace référence un workspace parent inexistant via `inherits`, THEN THE Parseur_Config SHALL retourner une erreur indiquant le workspace parent introuvable
7. IF une référence circulaire est détectée dans la chaîne `inherits`, THEN THE Parseur_Config SHALL retourner une erreur indiquant le cycle détecté

### Exigence 2 : Compatibilité Configuration V1 et Migration

**User Story :** En tant qu'utilisateur existant de tf-compose, je veux que Yoimachi comprenne mon fichier de configuration actuel et me propose une migration vers le format v2, afin de ne pas perdre mon travail existant.

#### Critères d'acceptation

1. WHEN un fichier YAML sans champ `version` est fourni, THE Parseur_Config SHALL détecter le format Configuration_V1 et le parser en Modèle_Normalisé
2. WHEN le format Configuration_V1 est détecté, THE Parseur_Config SHALL mapper le champ `provider` vers `destination` et le champ `modules` vers la structure `app`/`services` du Modèle_Normalisé
3. WHEN la commande `yoimachi migrate` est exécutée avec un fichier Configuration_V1, THE Yoimachi_CLI SHALL générer un fichier Configuration_V2 équivalent
4. WHEN la migration est effectuée, THE Yoimachi_CLI SHALL préserver les ancres YAML et les relations entre workspaces sous forme d'héritage `inherits`
5. FOR ALL Modèle_Normalisé valides, parser puis sérialiser via le Pretty_Printer_Config puis re-parser SHALL produire un Modèle_Normalisé équivalent à l'original (propriété aller-retour)
6. WHEN le parseur V1 est implémenté, THE Parseur_Config SHALL utiliser le fichier `engine/src/config.yaml` existant comme fixture de test de référence pour valider la rétrocompatibilité

### Exigence 3 : Catalogue de Stacks

**User Story :** En tant que développeur PHP, je veux choisir une stack prédéfinie (symfony-web, php-api-lambda), afin d'obtenir une infrastructure complète sans configurer chaque module individuellement.

#### Critères d'acceptation

1. THE Catalogue SHALL charger les Manifeste_Stack depuis le répertoire `catalog/stacks/` au démarrage
2. WHEN un workspace déclare `app.type: symfony`, THE Résolveur_Stack SHALL résoudre le Manifeste_Stack correspondant et retourner la liste des modules de base, services optionnels et workers supportés
3. WHEN un service optionnel (postgres, redis) est activé dans la configuration, THE Résolveur_Stack SHALL inclure le module correspondant dans la liste des modules à résoudre
4. WHEN un service optionnel est désactivé ou absent, THE Résolveur_Stack SHALL exclure le module correspondant de la liste des modules à résoudre
5. IF un `app.type` référence une stack inexistante dans le Catalogue, THEN THE Résolveur_Stack SHALL retourner une erreur listant les stacks disponibles
6. IF un Manifeste_Stack déclare une destination non supportée par un de ses modules requis, THEN THE Catalogue SHALL signaler une erreur de cohérence au chargement

### Exigence 4 : Catalogue de Modules

**User Story :** En tant que développeur, je veux que chaque module soit décrit par un manifeste déclarant ses capacités et dépendances, afin que le moteur de composition puisse construire un graphe de dépendances correct.

#### Critères d'acceptation

1. THE Catalogue SHALL charger les Manifeste_Module depuis le répertoire `catalog/modules/` au démarrage
2. THE Manifeste_Module SHALL déclarer pour chaque destination supportée le chemin vers la source Terraform correspondante dans `modules/`
3. WHEN le Résolveur_Module résout un module pour une destination donnée, THE Résolveur_Module SHALL retourner le chemin Terraform correspondant à cette destination depuis le Manifeste_Module
4. IF un module est requis pour une destination non supportée par son Manifeste_Module, THEN THE Résolveur_Module SHALL retourner une erreur indiquant le module, la destination demandée et les destinations supportées
5. WHEN un Manifeste_Module déclare des dépendances (`requires`), THE Résolveur_Module SHALL vérifier que chaque dépendance est présente dans la liste des modules résolus
6. IF une dépendance déclarée dans `requires` est absente, THEN THE Résolveur_Module SHALL retourner une erreur indiquant la dépendance manquante

### Exigence 5 : Moteur de Composition

**User Story :** En tant que développeur, je veux que Yoimachi transforme ma configuration en un plan de composition complet, afin que la génération Terraform soit déterministe et prévisible.

#### Critères d'acceptation

1. WHEN une configuration valide est fournie, THE Moteur_Composition SHALL exécuter le pipeline dans l'ordre : parsing → résolution de stack → résolution de modules → construction du graphe de dépendances → génération du Plan_Composition
2. WHEN le graphe de dépendances est construit, THE Moteur_Composition SHALL ordonner les modules selon un tri topologique respectant les relations `requires`/`provides`
3. IF une dépendance circulaire est détectée entre modules, THEN THE Moteur_Composition SHALL retourner une erreur décrivant le cycle
4. WHEN deux configurations identiques sont fournies, THE Moteur_Composition SHALL produire deux Plan_Composition identiques (déterminisme)
5. WHEN un workspace hérite d'un autre, THE Moteur_Composition SHALL produire un Plan_Composition qui reflète la configuration fusionnée complète

### Exigence 6 : Génération Terraform

**User Story :** En tant que développeur, je veux que Yoimachi génère des fichiers Terraform/OpenTofu standards, lisibles et conventionnels, afin de pouvoir les inspecter, les versionner et les modifier si nécessaire.

#### Critères d'acceptation

1. WHEN un Plan_Composition est fourni, THE Générateur_Terraform SHALL produire un répertoire par workspace contenant les fichiers : main.tf, versions.tf, providers.tf, variables.tf, outputs.tf et un sous-répertoire modules/
2. WHEN les fichiers sont générés, THE Générateur_Terraform SHALL produire du code Terraform syntaxiquement valide vérifiable par `terraform validate`
3. WHEN la génération est exécutée plusieurs fois avec le même Plan_Composition, THE Générateur_Terraform SHALL produire des fichiers identiques octet par octet (déterminisme)
4. THE Générateur_Terraform SHALL inclure un commentaire d'en-tête `# Generated by Yoimachi — do not edit manually` dans chaque fichier généré
5. WHEN un module a des variables configurées par l'utilisateur, THE Générateur_Terraform SHALL propager ces variables dans le bloc module Terraform correspondant
6. WHEN la destination est `docker`, THE Générateur_Terraform SHALL configurer le provider Docker (kreuzwerker/docker) dans providers.tf
7. WHEN la destination est `aws-lambda`, THE Générateur_Terraform SHALL configurer le provider AWS dans providers.tf

### Exigence 7 : CLI — Commandes Principales

**User Story :** En tant que développeur, je veux interagir avec Yoimachi via des commandes CLI claires, afin de gérer le cycle de vie complet de mon infrastructure.

#### Critères d'acceptation

1. WHEN la commande `yoimachi new <nom>` est exécutée, THE Yoimachi_CLI SHALL créer un répertoire projet avec un fichier de configuration v2 pré-rempli basé sur le template choisi
2. WHEN la commande `yoimachi validate` est exécutée, THE Yoimachi_CLI SHALL valider la configuration, les manifestes et la cohérence du graphe de dépendances, puis afficher un rapport de validation
3. WHEN la commande `yoimachi generate` est exécutée, THE Yoimachi_CLI SHALL exécuter le Moteur_Composition et écrire les fichiers Terraform générés dans le répertoire de sortie
4. WHEN la commande `yoimachi plan` est exécutée, THE Yoimachi_CLI SHALL exécuter `yoimachi generate` puis invoquer `terraform plan` sur les fichiers générés et afficher le résultat
5. WHEN la commande `yoimachi up` est exécutée, THE Yoimachi_CLI SHALL exécuter `yoimachi generate` puis invoquer `terraform apply` sur les fichiers générés
6. WHEN la commande `yoimachi migrate` est exécutée, THE Yoimachi_CLI SHALL convertir un fichier Configuration_V1 en Configuration_V2 et écrire le résultat
7. WHEN aucune commande n'est fournie, THE Yoimachi_CLI SHALL afficher l'aide listant toutes les commandes disponibles avec leur description
8. IF une commande inconnue est fournie, THEN THE Yoimachi_CLI SHALL retourner une erreur indiquant la commande invalide et suggérer les commandes similaires

### Exigence 8 : CLI — Commandes Opérationnelles

**User Story :** En tant que développeur, je veux pouvoir arrêter mon infrastructure, consulter les logs et vérifier l'état, afin de gérer mon environnement au quotidien.

#### Critères d'acceptation

1. WHEN la commande `yoimachi down` est exécutée, THE Yoimachi_CLI SHALL invoquer `terraform destroy` sur les fichiers générés du workspace courant
2. WHEN la commande `yoimachi logs` est exécutée avec la destination `docker`, THE Yoimachi_CLI SHALL afficher les logs agrégés des conteneurs du workspace courant
3. WHEN la commande `yoimachi status` est exécutée, THE Yoimachi_CLI SHALL afficher l'état courant de l'infrastructure (ressources actives, workspace, destination)
4. WHEN la commande `yoimachi doctor` est exécutée, THE Yoimachi_CLI SHALL vérifier les prérequis système (Terraform/OpenTofu installé, Docker disponible, credentials cloud configurés) et afficher un rapport

### Exigence 9 : Sélection de Workspace

**User Story :** En tant que développeur, je veux cibler un workspace spécifique pour chaque opération, afin de gérer indépendamment mes environnements local, dev et prod.

#### Critères d'acceptation

1. WHEN un flag `--workspace <nom>` est fourni, THE Yoimachi_CLI SHALL appliquer la commande au workspace spécifié
2. WHEN aucun flag `--workspace` n'est fourni et qu'un seul workspace existe, THE Yoimachi_CLI SHALL utiliser ce workspace par défaut
3. WHEN aucun flag `--workspace` n'est fourni et que plusieurs workspaces existent, THE Yoimachi_CLI SHALL afficher la liste des workspaces disponibles et demander une sélection
4. IF le workspace spécifié n'existe pas dans la configuration, THEN THE Yoimachi_CLI SHALL retourner une erreur listant les workspaces disponibles

### Exigence 10 : Modules MVP — Network, Web-PHP, Traefik

**User Story :** En tant que développeur PHP, je veux que les modules fondamentaux (réseau, application web PHP, reverse proxy) fonctionnent pour les destinations docker et aws-lambda, afin de faire tourner mon application localement et la déployer en production.

#### Critères d'acceptation

1. WHEN la destination est `docker`, THE Générateur_Terraform SHALL produire un module network créant un réseau Docker dédié au projet
2. WHEN la destination est `docker`, THE Générateur_Terraform SHALL produire un module web-php déployant l'application PHP via des conteneurs Bref FPM avec les labels Traefik configurés
3. WHEN la destination est `docker`, THE Générateur_Terraform SHALL produire un module traefik configurant un reverse proxy avec support SSL et montage du socket Docker
4. WHEN la destination est `aws-lambda`, THE Générateur_Terraform SHALL produire un module web-php déployant l'application PHP via Lambda, API Gateway, S3 et les rôles IAM associés
5. WHEN la destination est `aws-lambda`, THE Générateur_Terraform SHALL omettre les modules traefik et network qui sont spécifiques à Docker
6. THE Générateur_Terraform SHALL propager les variables utilisateur (php_version, document_root, entrypoint, domain) vers les modules Terraform correspondants
7. THE modules Terraform Docker existants (`modules/network/`, `modules/function-php/docker/`, `modules/traefik/`) SHALL être migrés vers la nouvelle structure `modules/*/terraform/docker/` en modernisant les noms de variables pour la cohérence
8. THE module Terraform AWS existant (`modules/function-php/aws/`) SHALL être migré vers `modules/web-php/terraform/aws-lambda/` en modernisant les API dépréciées (`aws_s3_bucket_object` → `aws_s3_object`, `acl` → `aws_s3_bucket_acl`)

### Exigence 11 : Modules MVP — Services (Postgres, Redis)

**User Story :** En tant que développeur, je veux activer des services complémentaires (base de données, cache) dans ma configuration, afin que l'infrastructure correspondante soit générée automatiquement.

#### Critères d'acceptation

1. WHEN le service `postgres` est activé et la destination est `docker`, THE Générateur_Terraform SHALL produire un module postgres déployant un conteneur PostgreSQL connecté au réseau du projet
2. WHEN le service `redis` est activé et la destination est `docker`, THE Générateur_Terraform SHALL produire un module redis déployant un conteneur Redis connecté au réseau du projet
3. WHEN un service est activé et la destination est `aws-lambda`, THE Générateur_Terraform SHALL produire le module correspondant avec les ressources cloud appropriées (RDS pour postgres, ElastiCache pour redis)
4. WHEN un service déclare des variables d'environnement de connexion, THE Générateur_Terraform SHALL injecter ces variables dans le module applicatif (web-php)

### Exigence 12 : Validation de la Configuration

**User Story :** En tant que développeur, je veux que Yoimachi valide ma configuration avant toute génération, afin de détecter les erreurs tôt et obtenir des messages clairs.

#### Critères d'acceptation

1. WHEN la commande `yoimachi validate` est exécutée, THE Moteur_Composition SHALL valider la structure YAML, les types de champs, les références entre workspaces et la cohérence stack/modules/destination
2. WHEN une erreur de validation est détectée, THE Moteur_Composition SHALL retourner un message incluant le chemin YAML du champ en erreur, la valeur fournie et la valeur attendue
3. WHEN plusieurs erreurs de validation existent, THE Moteur_Composition SHALL collecter et retourner toutes les erreurs en une seule passe plutôt que de s'arrêter à la première
4. WHEN la configuration est valide, THE Yoimachi_CLI SHALL afficher un message de confirmation indiquant le nombre de workspaces et modules validés

### Exigence 13 : Sérialisation de la Configuration (Pretty Printer)

**User Story :** En tant que développeur, je veux que Yoimachi puisse sérialiser un modèle normalisé en YAML v2 valide, afin de supporter la migration et le round-trip de configuration.

#### Critères d'acceptation

1. THE Pretty_Printer_Config SHALL formater un Modèle_Normalisé en fichier YAML Configuration_V2 syntaxiquement valide
2. THE Pretty_Printer_Config SHALL ordonner les clés YAML de manière cohérente et déterministe (version, workspaces, puis chaque workspace par ordre alphabétique)
3. WHEN un workspace hérite d'un autre, THE Pretty_Printer_Config SHALL émettre le champ `inherits` et omettre les champs identiques au parent
4. FOR ALL Modèle_Normalisé valides, sérialiser via le Pretty_Printer_Config puis re-parser via le Parseur_Config SHALL produire un Modèle_Normalisé équivalent à l'original (propriété aller-retour)

### Exigence 14 : Structure Monorepo et Organisation du Code

**User Story :** En tant que contributeur, je veux que le projet soit organisé en monorepo avec des responsabilités claires par répertoire, afin de faciliter la navigation, les contributions et la maintenance.

#### Critères d'acceptation

1. THE Yoimachi_CLI SHALL résider dans le répertoire `cli/` avec son propre module Go
2. THE Moteur_Composition SHALL résider dans le répertoire `engine/` avec les sous-packages : parser, catalog, resolver, planner, generator, runner
3. THE Catalogue SHALL résider dans le répertoire `catalog/` avec les sous-répertoires `stacks/` et `modules/` contenant les manifestes YAML
4. THE Générateur_Terraform SHALL lire les implémentations Terraform depuis le répertoire `modules/` organisé par module puis par destination
5. THE Yoimachi_CLI SHALL fournir un répertoire `templates/` contenant les starters de projet (symfony, laravel)
6. THE Yoimachi_CLI SHALL fournir un répertoire `examples/` contenant des fixtures de régression avec configurations et sorties attendues
7. THE répertoire `templates/symfony/` SHALL préserver les Docker images existantes (php-base, frontend, builder, postgres, router, worker) issues du JoliCode Docker Starter comme assets du template, distinctes des modules Terraform

### Exigence 15 : Gestion des Erreurs et Expérience Développeur

**User Story :** En tant que développeur, je veux que Yoimachi fournisse des messages d'erreur clairs et actionnables, afin de résoudre rapidement les problèmes de configuration ou d'exécution.

#### Critères d'acceptation

1. WHEN une erreur survient pendant le parsing, THE Parseur_Config SHALL inclure dans le message d'erreur : le fichier source, le numéro de ligne et une description de l'erreur
2. WHEN une erreur survient pendant la résolution, THE Résolveur_Stack SHALL inclure dans le message d'erreur : le workspace concerné, le module en cause et une suggestion de correction
3. WHEN une erreur Terraform survient pendant l'exécution, THE Exécuteur_Terraform SHALL capturer la sortie d'erreur Terraform et l'afficher de manière formatée à l'utilisateur
4. WHEN la commande `yoimachi doctor` détecte un prérequis manquant, THE Yoimachi_CLI SHALL afficher le prérequis manquant et les instructions d'installation correspondantes
