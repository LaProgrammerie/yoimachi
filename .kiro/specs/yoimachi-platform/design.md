# Document de Conception — Yoimachi Platform

## Vue d'ensemble

Yoimachi est un compositeur d'infrastructure orienté application pour les applications web. Ce document décrit la conception technique de la plateforme, couvrant l'architecture du monorepo, le pipeline de composition, le catalogue de stacks/modules, la génération Terraform et le CLI.

Le système transforme une description YAML de haut niveau (configuration v1 ou v2) en fichiers Terraform/OpenTofu déterministes, en passant par un pipeline interne : parsing → modèle normalisé → résolution de stack → résolution de modules → graphe de dépendances → plan de composition → génération de fichiers → exécution Terraform.

Le périmètre MVP couvre :
- Destinations : `docker`, `aws-lambda`
- Stacks : `symfony-web`, `php-api-lambda`
- Modules : `network`, `web-php`, `postgres`, `redis`, `traefik`
- CLI : `new`, `validate`, `generate`, `plan`, `up`, `down`, `logs`, `status`, `migrate`, `doctor`

### Décisions de conception clés

| Décision | Choix | Justification |
|---|---|---|
| Langage | Go | Continuité avec le codebase existant (tf-compose), binaire unique, performance |
| IaC | Terraform/OpenTofu externe | Pas d'embedding, licensing propre, maintenance simplifiée |
| Config | YAML v1 + v2 | Rétrocompatibilité tf-compose + nouveau format expressif |
| Monorepo | cli/ + engine/ + catalog/ + modules/ + templates/ + examples/ | Source de vérité unique, versioning cohérent |
| Génération | Répertoire par workspace, fichiers déterministes | Lisibilité, diffs stables, convention Terraform |

## Architecture

### Architecture globale

```mermaid
graph TB
    subgraph CLI["cli/ — Interface utilisateur"]
        CMD[Commands<br/>new, validate, generate, plan, up, down, logs, status, migrate, doctor]
        UI[UI / Output formatting]
    end

    subgraph ENGINE["engine/ — Moteur de composition"]
        PARSER[parser/<br/>Config V1 + V2 → Modèle Normalisé]
        CATALOG[catalog/<br/>Chargement manifestes stacks + modules]
        RESOLVER[resolver/<br/>Résolution stack → modules → dépendances]
        PLANNER[planner/<br/>Graphe DAG → Plan de composition]
        GENERATOR[generator/<br/>Plan → Fichiers Terraform]
        RUNNER[runner/<br/>Invocation terraform/tofu]
    end

    subgraph DATA["catalog/ + modules/"]
        STACKS[catalog/stacks/<br/>Manifestes YAML]
        MODULES_META[catalog/modules/<br/>Manifestes YAML]
        MODULES_TF[modules/<br/>Implémentations Terraform par destination]
    end

    CMD --> PARSER
    PARSER --> CATALOG
    CATALOG --> RESOLVER
    RESOLVER --> PLANNER
    PLANNER --> GENERATOR
    GENERATOR --> RUNNER

    CATALOG --> STACKS
    CATALOG --> MODULES_META
    GENERATOR --> MODULES_TF
```

### Pipeline de composition

```mermaid
flowchart LR
    A[YAML Config] --> B[Parseur Config]
    B --> C[Modèle Normalisé]
    C --> D[Résolveur Stack]
    D --> E[Résolveur Module]
    E --> F[Graphe DAG]
    F --> G[Plan Composition]
    G --> H[Générateur Terraform]
    H --> I[Fichiers .tf]
    I --> J[Exécuteur Terraform]
```

### Structure du monorepo cible

```text
yoimachi/
  cli/
    cmd/yoimachi/main.go
    internal/commands/
    internal/ui/
    go.mod
  engine/
    parser/          # Parsing YAML v1/v2, validation, modèle normalisé
    catalog/         # Chargement et validation des manifestes
    resolver/        # Résolution stack + modules + dépendances
    planner/         # Construction du graphe DAG et plan
    generator/       # Génération fichiers Terraform
    runner/          # Invocation terraform/tofu
    go.mod
  catalog/
    stacks/
      symfony-web/stack.yaml
      php-api-lambda/stack.yaml
    modules/
      web-php/module.yaml
      postgres/module.yaml
      redis/module.yaml
      network/module.yaml
      traefik/module.yaml
  modules/
    web-php/terraform/{docker,aws-lambda}/
    postgres/terraform/{docker,aws}/
    redis/terraform/{docker,aws}/
    network/terraform/{docker}/
    traefik/terraform/{docker}/
  templates/
    symfony/
    laravel/
  examples/
  docs/
```

## Stratégie de Migration du Code Existant

### Mapping Engine (tf-compose → Yoimachi)

**`engine/src/parser.go` → `engine/parser/`**

Le parseur existant définit les types `Configuration` et `Workspace` avec le pattern `map[string]Workspace` pour les workspaces. Ce pattern est conservé pour le parsing V1. Le nouveau parseur V2 étend ce modèle avec les champs `version`, `inherits`, `app`, `services`, `workers`.

Code réutilisable :
- Pattern `yaml.Unmarshal` vers `map[string]Workspace` pour V1
- Fonction `readConfigurationFile` (lecture fichier → []byte)
- Structure `Workspace` comme base du type V1

Code à réécrire :
- Ajout de la détection de version (V1 vs V2)
- Ajout de la résolution d'héritage (`inherits`)
- Ajout de la validation structurelle
- Remplacement de `log.Fatal` par des erreurs retournées

**`engine/src/compose.go` → `engine/` (pipeline)**

Le main actuel montre le squelette du pipeline : charger config → itérer workspaces → itérer modules → générer via templates. Ce flow est conservé mais décomposé en packages séparés (parser → catalog → resolver → planner → generator → runner).

Code réutilisable :
- Pattern `embed.FS` pour les templates Go
- Boucle workspace → modules → variables comme squelette du pipeline

Code à réécrire :
- Décomposition en packages séparés au lieu d'un seul `main`
- Écriture dans des fichiers au lieu de stdout
- Ajout du graphe de dépendances et du tri topologique

**`engine/src/templates/*.tmpl` → `engine/generator/`**

Les templates Go existants montrent les patterns de génération Terraform :
- `modules.tf.tmpl` : Génération de blocs `module` avec itération sur les variables, source conditionnelle, output par module
- `locals.tf.tmpl` : Pattern `yamldecode` + sélection par workspace
- `main.tf.tmpl` : Composition de templates via `{{ template }}`

Ces patterns sont la base de la stratégie de génération. Dans Yoimachi, les templates sont remplacés par une génération programmatique (Go code) pour un meilleur contrôle du déterminisme, mais les patterns de sortie (structure des blocs module, propagation des variables) sont conservés.

### Mapping Modules (tf-web-modules → Yoimachi)

| Source existante | Destination Yoimachi | Action |
|---|---|---|
| `modules/network/resource.tf` + `variables.tf` + `output.tf` | `modules/network/terraform/docker/` | Déplacer tel quel, le module est complet et fonctionnel |
| `modules/function-php/docker/resource.tf` + `variables.tf` + `output.tf` | `modules/web-php/terraform/docker/` | Renommer function-php → web-php, harmoniser les noms de variables (name/network/php_version/domain) |
| `modules/function-php/aws/main.tf` + `resources.tf` + `variables.tf` + `output.tf` | `modules/web-php/terraform/aws-lambda/` | Renommer, moderniser les API dépréciées (aws_s3_bucket_object → aws_s3_object, supprimer acl inline) |
| `modules/traefik/resource.tf` + `variables.tf` + `output.tf` + `image/` | `modules/traefik/terraform/docker/` | Déplacer avec l'intégralité du répertoire `image/` (Dockerfile, traefik.yaml, dynamic_conf.yaml, SSL certs, generate-ssl.sh) |
| `modules/notifications/` | Non inclus dans le MVP | Clone de function-php, à évaluer post-MVP comme module distinct |

**Pattern de provider-switching à supprimer :**

Le pattern `count = var.current_provider == "docker" ? 1 : 0` dans `modules/function-php/resource.tf` est remplacé par la résolution de destination au niveau du catalogue. Les fichiers `resource.tf` racine des modules (qui font le conditional loading) ne sont plus nécessaires — chaque destination a son propre répertoire Terraform.

**Harmonisation des variables :**

Les modules existants utilisent des noms de variables incohérents :
- `project_name` (AWS) vs `name` (Docker) → standardiser sur `name`
- `domain` (modules) vs `project_domain` (templates) → standardiser sur `domain`
- `handler` (config V1) vs `entrypoint` (modules AWS) → standardiser sur `entrypoint`

### Mapping Template (tf-starter → Yoimachi)

**`templates/symfony/` → `templates/symfony/`**

Le template Symfony existant contient des assets précieux à préserver :

Assets à conserver dans le template (pas dans les modules Terraform) :
- `application/public/index.php` : Squelette PHP minimal
- `terraform/docker/images/php-base/Dockerfile` : Image PHP base avec Sury repo et extensions
- `terraform/docker/images/frontend/Dockerfile` + `etc/nginx/nginx.conf` : Nginx + PHP-FPM + runit
- `terraform/docker/images/builder/Dockerfile` : Image de build (Node.js, Composer, PHPStan, PHP-CS-Fixer)
- `terraform/docker/images/postgres/Dockerfile` : PostgreSQL 12
- `terraform/docker/images/router/Dockerfile` + SSL config : Traefik v2.2
- `terraform/docker/images/worker/Dockerfile` + `entrypoint.sh` : Worker conditionnel

Ce qui change :
- Le template ne contient plus de Terraform inline (`terraform/docker/resources.tf`, `terraform/aws-lambda/`) — c'est le moteur qui génère le Terraform
- Le template fournit un `yoimachi.yaml` v2 pré-rempli au lieu d'un `Makefile` avec des commandes terraform
- Les Docker images restent dans le template car elles sont spécifiques au projet (build context, PHP config, nginx config)

**Commandes Makefile → CLI Yoimachi :**

| Commande Makefile existante | Commande Yoimachi |
|---|---|
| `make start` | `yoimachi up --workspace=local` |
| `make stop` | `yoimachi down --workspace=local` |
| `make destroy` | `yoimachi down --workspace=local` |
| `make logs` | `yoimachi logs --workspace=local` |
| `make lambda-deploy` | `yoimachi up --workspace=prod` |
| `make install-symfony` | `yoimachi new symfony` |
| `make install-laravel` | `yoimachi new laravel` |

### Fichier de test V1 existant

Le fichier `engine/src/config.yaml` est la fixture de référence pour valider la rétrocompatibilité du parseur V1. Il contient :
- 3 workspaces : default (docker), dev (aws), prod (aws)
- Ancres YAML (`&modules` / `*modules`) pour la réutilisation de config
- Module `function-php` avec variables : name, application-path, document-root, handler, php-version, subdomain
- Module `dynamodb` (workspace dev uniquement)

Ce fichier doit être copié dans `engine/parser/testdata/v1_config.yaml` comme fixture de test.

### Build system

Le script `engine/scripts/compile.sh` (cross-compilation darwin/linux × 386/amd64) et le `engine/Makefile` (Docker-based Go build) sont la base du build system Yoimachi, à adapter pour le monorepo (deux modules Go : cli/ et engine/).

## Composants et Interfaces

### 1. Parseur Config (`engine/parser/`)

Responsable du parsing des fichiers YAML v1 et v2, de la validation structurelle, de la résolution de l'héritage entre workspaces, et de la production du Modèle Normalisé.

```go
package parser

// Parse lit un fichier YAML et retourne un Modèle Normalisé.
// Détecte automatiquement v1 (pas de champ version) ou v2 (version: 2).
func Parse(filePath string) (*NormalizedModel, error)

// ParseBytes parse du contenu YAML brut.
func ParseBytes(content []byte) (*NormalizedModel, error)

// Validate vérifie la cohérence structurelle du modèle normalisé
// (champs obligatoires, références valides, pas de cycles d'héritage).
// Retourne toutes les erreurs en une seule passe.
func Validate(model *NormalizedModel) []ValidationError

// PrettyPrint sérialise un Modèle Normalisé en YAML Configuration V2.
// Clés ordonnées de manière déterministe.
func PrettyPrint(model *NormalizedModel) ([]byte, error)
```

**Détection de format** : si le champ `version` est absent, le parseur traite le fichier comme v1 et mappe `provider` → `destination`, `modules` → structure `app`/`services`.

**Résolution d'héritage** : parcours de la chaîne `inherits` avec détection de cycles (ensemble de workspaces visités). Fusion profonde avec priorité au workspace enfant.

### 2. Catalogue (`engine/catalog/`)

Charge et valide les manifestes de stacks et modules depuis le système de fichiers.

```go
package catalog

// Catalog contient les stacks et modules chargés.
type Catalog struct {
    Stacks  map[string]*StackManifest
    Modules map[string]*ModuleManifest
}

// Load charge tous les manifestes depuis les répertoires stacks/ et modules/.
// Valide la cohérence (destinations supportées, dépendances déclarées).
func Load(catalogDir string) (*Catalog, error)

// GetStack retourne un manifeste de stack par nom, ou une erreur
// listant les stacks disponibles.
func (c *Catalog) GetStack(name string) (*StackManifest, error)

// GetModule retourne un manifeste de module par nom.
func (c *Catalog) GetModule(name string) (*ModuleManifest, error)
```

### 3. Résolveur (`engine/resolver/`)

Résout une configuration normalisée en liste de modules concrets pour un workspace donné.

```go
package resolver

// ResolveStack prend un type de stack et retourne les modules requis,
// optionnels activés et workers.
func ResolveStack(catalog *catalog.Catalog, workspace *NormalizedWorkspace) (*ResolvedStack, error)

// ResolveModules résout chaque module en source Terraform concrète
// selon la destination du workspace. Vérifie les dépendances requires/provides.
func ResolveModules(catalog *catalog.Catalog, modules []string, destination string) ([]*ResolvedModule, error)
```

### 4. Planificateur (`engine/planner/`)

Construit le graphe de dépendances (DAG) et produit le plan de composition.

```go
package planner

// BuildGraph construit un DAG à partir des modules résolus et leurs dépendances.
// Détecte les cycles et retourne une erreur descriptive le cas échéant.
func BuildGraph(modules []*resolver.ResolvedModule) (*DependencyGraph, error)

// Plan produit un Plan de Composition à partir du graphe,
// avec les modules ordonnés par tri topologique.
func Plan(graph *DependencyGraph, workspace *NormalizedWorkspace) (*CompositionPlan, error)
```

### 5. Générateur Terraform (`engine/generator/`)

Produit les fichiers Terraform à partir du plan de composition.

```go
package generator

// Generate écrit les fichiers Terraform pour un workspace dans outputDir.
// Fichiers produits : main.tf, versions.tf, providers.tf, variables.tf, outputs.tf, modules/
func Generate(plan *planner.CompositionPlan, outputDir string) error

// GenerateToBytes retourne le contenu des fichiers sans écriture disque.
// Utile pour les tests de déterminisme.
func GenerateToBytes(plan *planner.CompositionPlan) (map[string][]byte, error)
```

### 6. Exécuteur Terraform (`engine/runner/`)

Invoque les commandes Terraform/OpenTofu sur les fichiers générés.

```go
package runner

// Runner encapsule l'invocation de terraform/tofu.
type Runner struct {
    Binary  string // "terraform" ou "tofu"
    WorkDir string
}

// Init exécute terraform init.
func (r *Runner) Init() error

// Plan exécute terraform plan et retourne la sortie.
func (r *Runner) Plan() (string, error)

// Apply exécute terraform apply.
func (r *Runner) Apply() error

// Destroy exécute terraform destroy.
func (r *Runner) Destroy() error
```

### 7. CLI (`cli/`)

Point d'entrée utilisateur, orchestre les commandes via le moteur.

```go
package commands

// NewCommand crée un nouveau projet depuis un template.
func NewCommand(templateName, projectName string) error

// ValidateCommand valide la configuration courante.
func ValidateCommand(configPath string, workspace string) error

// GenerateCommand exécute le pipeline de composition et écrit les fichiers.
func GenerateCommand(configPath string, workspace string) error

// PlanCommand génère puis exécute terraform plan.
func PlanCommand(configPath string, workspace string) error

// UpCommand génère puis exécute terraform apply.
func UpCommand(configPath string, workspace string) error

// DownCommand exécute terraform destroy.
func DownCommand(configPath string, workspace string) error

// MigrateCommand convertit une config v1 en v2.
func MigrateCommand(configPath string) error

// DoctorCommand vérifie les prérequis système.
func DoctorCommand() error
```

## Modèles de Données

### Modèle Normalisé (structure interne)

```go
// NormalizedModel est la représentation interne unifiée,
// indépendante du format source (v1 ou v2).
type NormalizedModel struct {
    SourceVersion int                          // 1 ou 2
    Workspaces    map[string]*NormalizedWorkspace
}

type NormalizedWorkspace struct {
    Name        string
    Inherits    string                // workspace parent (vide si aucun)
    Destination string                // "docker", "aws-lambda"
    Domain      string
    App         AppConfig
    Services    map[string]*ServiceConfig
    Workers     map[string]*WorkerConfig
    Env         map[string]string
}

type AppConfig struct {
    Type            string // "symfony", "laravel", "php-api"
    Runtime         string // "frankenphp", "bref-php"
    ApplicationPath string
    DocumentRoot    string
    Entrypoint      string
    PHPVersion      string
}

type ServiceConfig struct {
    Enabled bool
    Options map[string]string // version, persistence, etc.
}

type WorkerConfig struct {
    Replicas int
    Options  map[string]string
}
```

### Manifeste de Stack

```go
type StackManifest struct {
    Name                  string
    Kind                  string   // "stack"
    Description           string
    SupportedDestinations []string
    Defaults              AppConfig
    BaseModules           []string
    OptionalServices      map[string]OptionalServiceDef
    OptionalWorkers       map[string]OptionalWorkerDef
}

type OptionalServiceDef struct {
    Module string
}

type OptionalWorkerDef struct {
    Module string
}
```

### Manifeste de Module

```go
type ModuleManifest struct {
    Name                  string
    Kind                  string   // "module"
    Description           string
    Inputs                []string
    Requires              []string
    Provides              []string
    SupportedDestinations map[string]DestinationSource
}

type DestinationSource struct {
    TerraformSource string // chemin relatif vers le code Terraform
}
```

### Plan de Composition

```go
type CompositionPlan struct {
    Workspace   string
    Destination string
    Domain      string
    Modules     []PlannedModule // ordonnés par tri topologique
    Providers   []ProviderConfig
    Env         map[string]string
}

type PlannedModule struct {
    Name            string
    TerraformSource string
    Variables       map[string]string
    DependsOn       []string
}

type ProviderConfig struct {
    Name    string // "docker", "aws"
    Source  string // "kreuzwerker/docker", "hashicorp/aws"
    Version string
}
```

### Graphe de Dépendances

```go
type DependencyGraph struct {
    Nodes map[string]*GraphNode
}

type GraphNode struct {
    Module   string
    Requires []string // noms des modules dont ce module dépend
    Provides []string // capacités fournies par ce module
}
```

### Erreurs de Validation

```go
type ValidationError struct {
    File      string // fichier source
    Line      int    // numéro de ligne (0 si non applicable)
    Path      string // chemin YAML (ex: "workspaces.prod.app.type")
    Message   string // description de l'erreur
    Expected  string // valeur attendue (optionnel)
    Got       string // valeur fournie (optionnel)
    Workspace string // workspace concerné (optionnel)
}
```

### Configuration YAML V2 (format fichier)

```yaml
version: 2

workspaces:
  local:
    destination: docker
    domain: app.local
    app:
      type: symfony
      runtime: frankenphp
      application_path: ../application
      document_root: public
      entrypoint: public/index.php
      php_version: "8.3"
    services:
      postgres:
        enabled: true
      redis:
        enabled: true
    workers:
      messenger:
        replicas: 1
    env:
      APP_ENV: dev

  prod:
    inherits: local
    destination: aws-lambda
    domain: app.example.com
    app:
      runtime: bref-php
    env:
      APP_ENV: prod
```

### Configuration YAML V1 (format hérité)

```yaml
default:
  provider: docker
  domain: app.local
  modules:
    function-php:
      name: myapp
      application-path: ../application
      document-root: public
      handler: public/index.php
      php-version: "8.1"

prod:
  provider: aws
  domain: app.example.com
  modules:
    function-php:
      name: myapp
      application-path: ../application
```

### Manifeste Stack YAML (format fichier)

```yaml
name: symfony-web
kind: stack
description: Symfony web application with optional cache, database and workers.

supported_destinations:
  - docker
  - aws-lambda

defaults:
  app:
    runtime: frankenphp
    document_root: public
    entrypoint: public/index.php

base_modules:
  - network
  - web-php

optional_services:
  postgres:
    module: postgres
  redis:
    module: redis

optional_workers:
  messenger:
    module: worker-messenger
```

### Manifeste Module YAML (format fichier)

```yaml
name: web-php
kind: module
description: PHP web runtime with HTTP entrypoint.

inputs:
  - application_path
  - document_root
  - entrypoint
  - php_version

requires:
  - network

provides:
  - http_endpoint

supported_destinations:
  docker:
    terraform_source: ./terraform/docker
  aws-lambda:
    terraform_source: ./terraform/aws-lambda
```


## Propriétés de Correction

*Une propriété de correction est une caractéristique ou un comportement qui doit rester vrai pour toutes les exécutions valides d'un système — essentiellement, une déclaration formelle sur ce que le système doit faire. Les propriétés servent de pont entre les spécifications lisibles par l'humain et les garanties de correction vérifiables par la machine.*

### Propriété 1 : Aller-retour sérialisation/parsing (Round-trip)

*Pour tout* Modèle_Normalisé valide, sérialiser via le Pretty_Printer_Config en YAML v2 puis re-parser via le Parseur_Config doit produire un Modèle_Normalisé équivalent à l'original.

**Valide : Exigences 2.5, 13.4**

### Propriété 2 : Complétude du parsing V2

*Pour tout* fichier YAML v2 valide contenant N workspaces avec des configurations app, services et workers, le Parseur_Config doit produire un Modèle_Normalisé contenant exactement ces N workspaces avec toutes les données app, services et workers préservées.

**Valide : Exigence 1.1**

### Propriété 3 : Fusion par héritage avec priorité enfant

*Pour tout* couple de workspaces (parent, enfant) où l'enfant déclare `inherits: parent`, le Modèle_Normalisé résultant pour l'enfant doit contenir les valeurs du parent pour les champs non surchargés, et les valeurs de l'enfant pour les champs surchargés.

**Valide : Exigences 1.2, 1.3**

### Propriété 4 : Parsing V1 et mapping des champs

*Pour tout* fichier YAML v1 valide (sans champ `version`), le Parseur_Config doit produire un Modèle_Normalisé où chaque workspace a `provider` mappé vers `destination` et `modules` mappé vers la structure `app`/`services`.

**Valide : Exigences 2.1, 2.2**

### Propriété 5 : Équivalence de migration V1 → V2

*Pour tout* fichier Configuration_V1 valide, le migrer en Configuration_V2 puis parser le résultat doit produire un Modèle_Normalisé équivalent à celui obtenu en parsant directement le fichier V1 original.

**Valide : Exigence 2.3**

### Propriété 6 : Chargement du catalogue

*Pour tout* ensemble de fichiers manifestes YAML valides (stacks et modules) placés dans les répertoires `catalog/stacks/` et `catalog/modules/`, le Catalogue chargé doit contenir exactement un manifeste par fichier, avec toutes les métadonnées préservées.

**Valide : Exigences 3.1, 4.1**

### Propriété 7 : Résolution de stack — présence des services selon leur état

*Pour toute* configuration de workspace avec un type de stack valide et un ensemble de services optionnels, la liste des modules résolus par le Résolveur_Stack doit inclure les modules de base de la stack, plus exactement les modules correspondant aux services dont `enabled` est `true`, et aucun module de service dont `enabled` est `false` ou absent.

**Valide : Exigences 3.2, 3.3, 3.4**

### Propriété 8 : Résolution de module — source Terraform par destination

*Pour tout* module et toute destination supportée par ce module, le Résolveur_Module doit retourner le chemin `terraform_source` déclaré dans le Manifeste_Module pour cette destination.

**Valide : Exigence 4.3**

### Propriété 9 : Satisfaction des dépendances entre modules

*Pour tout* ensemble de modules résolus, chaque dépendance déclarée dans `requires` d'un module doit être présente dans la liste des modules résolus (soit directement, soit via les `provides` d'un autre module).

**Valide : Exigence 4.5**

### Propriété 10 : Ordre topologique respecte les dépendances

*Pour tout* graphe de dépendances acyclique de modules, l'ordre produit par le tri topologique doit garantir que pour chaque module M, tous les modules dont M dépend (via `requires`) apparaissent avant M dans la liste ordonnée.

**Valide : Exigence 5.2**

### Propriété 11 : Déterminisme bout en bout

*Pour toute* configuration valide, exécuter le pipeline de composition deux fois doit produire des Plan_Composition identiques, et la génération Terraform à partir de ces plans doit produire des fichiers identiques octet par octet.

**Valide : Exigences 5.4, 6.3**

### Propriété 12 : Structure des fichiers générés

*Pour tout* Plan_Composition valide, le Générateur_Terraform doit produire exactement les fichiers `main.tf`, `versions.tf`, `providers.tf`, `variables.tf`, `outputs.tf` et un sous-répertoire `modules/` dans le répertoire de sortie du workspace.

**Valide : Exigence 6.1**

### Propriété 13 : En-tête de fichier généré

*Pour tout* fichier `.tf` généré par le Générateur_Terraform, le fichier doit commencer par le commentaire `# Generated by Yoimachi — do not edit manually`.

**Valide : Exigence 6.4**

### Propriété 14 : Propagation des variables utilisateur

*Pour tout* module ayant des variables configurées par l'utilisateur dans la configuration, le bloc `module` Terraform généré correspondant doit contenir ces variables avec leurs valeurs.

**Valide : Exigences 6.5, 10.6**

### Propriété 15 : Filtrage des modules par destination

*Pour toute* configuration avec destination `aws-lambda`, les modules `traefik` et `network` (spécifiques à Docker) ne doivent pas apparaître dans le Plan_Composition ni dans les fichiers générés.

**Valide : Exigence 10.5**

### Propriété 16 : Injection des variables d'environnement de service

*Pour tout* service activé déclarant des variables d'environnement de connexion, ces variables doivent être injectées dans le module applicatif (`web-php`) dans les fichiers Terraform générés.

**Valide : Exigence 11.4**

### Propriété 17 : Complétude des erreurs de validation

*Pour toute* configuration contenant N erreurs de validation distinctes, le validateur doit retourner exactement N erreurs, chacune incluant le chemin YAML du champ en erreur, la valeur fournie et la valeur attendue.

**Valide : Exigences 12.2, 12.3**

### Propriété 18 : Champs obligatoires manquants produisent des erreurs

*Pour tout* workspace sans héritage auquel il manque un champ obligatoire (`destination`, `app.type`), le Parseur_Config doit retourner une erreur de validation indiquant le champ manquant et le workspace concerné.

**Valide : Exigence 1.4**

### Propriété 19 : Déterminisme du Pretty Printer

*Pour tout* Modèle_Normalisé valide, sérialiser deux fois via le Pretty_Printer_Config doit produire un résultat YAML identique octet par octet, avec les clés ordonnées de manière cohérente (version, workspaces, puis chaque workspace par ordre alphabétique).

**Valide : Exigences 13.1, 13.2**

### Propriété 20 : Optimisation de l'héritage dans la sérialisation

*Pour tout* workspace héritant d'un autre, le Pretty_Printer_Config doit émettre le champ `inherits` et omettre les champs dont la valeur est identique à celle du workspace parent.

**Valide : Exigence 13.3**

### Propriété 21 : Localisation des erreurs de parsing

*Pour tout* fichier YAML contenant une erreur de syntaxe, le message d'erreur retourné par le Parseur_Config doit inclure le fichier source, le numéro de ligne et une description de l'erreur.

**Valide : Exigences 1.5, 15.1**

### Propriété 22 : Sélection de workspace par flag

*Pour tout* workspace existant dans la configuration et tout flag `--workspace <nom>` correspondant, la commande CLI doit s'appliquer exactement à ce workspace.

**Valide : Exigence 9.1**


## Gestion des Erreurs

### Stratégie générale

Yoimachi adopte une approche « fail-fast avec collecte complète » : chaque phase du pipeline valide ses entrées et collecte toutes les erreurs avant de les remonter, plutôt que de s'arrêter à la première.

### Catégories d'erreurs

| Phase | Type d'erreur | Contenu du message |
|---|---|---|
| Parsing YAML | Syntaxe YAML invalide | Fichier, numéro de ligne, description |
| Parsing Config | Champ obligatoire manquant | Workspace, chemin YAML, champ attendu |
| Parsing Config | Héritage invalide (parent inexistant) | Workspace enfant, workspace parent référencé |
| Parsing Config | Cycle d'héritage | Liste des workspaces formant le cycle |
| Catalogue | Manifeste invalide | Fichier manifeste, champ en erreur |
| Catalogue | Incohérence destination stack/module | Stack, module, destination non supportée |
| Résolution Stack | Stack inexistante | Type demandé, liste des stacks disponibles |
| Résolution Module | Destination non supportée | Module, destination demandée, destinations supportées |
| Résolution Module | Dépendance manquante | Module, dépendance `requires` absente |
| Graphe | Cycle de dépendances | Liste des modules formant le cycle |
| Génération | Erreur d'écriture fichier | Chemin du fichier, erreur système |
| Exécution | Erreur Terraform | Sortie stderr de terraform, formatée |
| Doctor | Prérequis manquant | Outil manquant, instructions d'installation |

### Type d'erreur Go

```go
// YoimachiError est l'erreur structurée utilisée dans tout le pipeline.
type YoimachiError struct {
    Phase     string // "parsing", "catalog", "resolution", "planning", "generation", "execution"
    Code      string // code d'erreur machine (ex: "MISSING_FIELD", "CYCLE_DETECTED")
    File      string // fichier source (optionnel)
    Line      int    // numéro de ligne (optionnel)
    Path      string // chemin YAML (optionnel)
    Workspace string // workspace concerné (optionnel)
    Message   string // message humain
    Hint      string // suggestion de correction (optionnel)
}

// ValidationResult collecte toutes les erreurs d'une passe de validation.
type ValidationResult struct {
    Errors   []YoimachiError
    Warnings []YoimachiError
}

func (vr *ValidationResult) HasErrors() bool
func (vr *ValidationResult) Add(err YoimachiError)
```

### Principes de gestion d'erreurs

1. **Collecte complète** : le validateur ne s'arrête pas à la première erreur, il collecte toutes les erreurs détectables en une passe
2. **Messages actionnables** : chaque erreur inclut suffisamment de contexte pour que l'utilisateur puisse corriger sans chercher
3. **Suggestions** : quand c'est possible, le champ `Hint` propose une correction (ex: « stack 'symfonny' introuvable, vouliez-vous dire 'symfony-web' ? »)
4. **Pas de panic** : aucune erreur ne doit provoquer un crash non contrôlé ; toutes les erreurs sont retournées via le type `error` de Go
5. **Formatage CLI** : le package `cli/internal/ui` formate les erreurs avec couleurs et indentation pour la sortie terminal

## Stratégie de Tests

### Approche duale

La stratégie de tests combine deux approches complémentaires :

- **Tests unitaires** : vérifient des exemples spécifiques, des cas limites et des conditions d'erreur
- **Tests de propriétés (property-based testing)** : vérifient des propriétés universelles sur des entrées générées aléatoirement

Les deux sont nécessaires : les tests unitaires attrapent des bugs concrets sur des cas connus, les tests de propriétés vérifient la correction générale sur un large espace d'entrées.

### Bibliothèque de tests de propriétés

**Choix : [rapid](https://github.com/flyingmutant/rapid)** — bibliothèque de property-based testing pour Go, mature et activement maintenue. Alternative à `testing/quick` (limité) et compatible avec `go test`.

### Configuration des tests de propriétés

- Minimum **100 itérations** par test de propriété (configurable via `rapid.MakeCheck` avec `rapid.Settings`)
- Chaque test de propriété doit référencer la propriété de conception correspondante via un commentaire de tag
- Format du tag : `// Feature: yoimachi-platform, Property {N}: {titre}`

### Mapping propriétés → tests

| Propriété | Type de test | Package cible |
|---|---|---|
| P1 : Round-trip sérialisation/parsing | Property test | `engine/parser/` |
| P2 : Complétude parsing V2 | Property test | `engine/parser/` |
| P3 : Fusion héritage | Property test | `engine/parser/` |
| P4 : Parsing V1 + mapping | Property test | `engine/parser/` |
| P5 : Migration V1→V2 | Property test | `engine/parser/` |
| P6 : Chargement catalogue | Property test | `engine/catalog/` |
| P7 : Résolution stack/services | Property test | `engine/resolver/` |
| P8 : Source Terraform par destination | Property test | `engine/resolver/` |
| P9 : Satisfaction dépendances | Property test | `engine/resolver/` |
| P10 : Ordre topologique | Property test | `engine/planner/` |
| P11 : Déterminisme bout en bout | Property test | `engine/` (intégration) |
| P12 : Structure fichiers générés | Property test | `engine/generator/` |
| P13 : En-tête fichier généré | Property test | `engine/generator/` |
| P14 : Propagation variables | Property test | `engine/generator/` |
| P15 : Filtrage modules par destination | Property test | `engine/resolver/` |
| P16 : Injection env vars service | Property test | `engine/generator/` |
| P17 : Complétude erreurs validation | Property test | `engine/parser/` |
| P18 : Champs obligatoires manquants | Property test | `engine/parser/` |
| P19 : Déterminisme Pretty Printer | Property test | `engine/parser/` |
| P20 : Optimisation héritage sérialisation | Property test | `engine/parser/` |
| P21 : Localisation erreurs parsing | Property test | `engine/parser/` |
| P22 : Sélection workspace par flag | Property test | `cli/` |

### Tests unitaires (exemples et cas limites)

Les tests unitaires couvrent les cas spécifiques non couverts par les propriétés :

- **Parsing** : fichier v1 existant (`engine/src/config.yaml`), fichier v2 exemple de la spec, héritage circulaire (2 workspaces, 3 workspaces), workspace parent inexistant
- **Catalogue** : stack `symfony-web` avec manifeste réel, module `web-php` avec manifeste réel, stack référençant une destination non supportée par un module
- **Résolution** : stack inexistante retourne erreur avec liste, module pour destination non supportée retourne erreur avec alternatives
- **Génération** : snapshot tests comparant la sortie générée pour `symfony-web` + `docker` et `php-api-lambda` + `aws-lambda` avec des fixtures de référence
- **CLI** : commande inconnue suggère des alternatives, aucune commande affiche l'aide, workspace inexistant retourne erreur avec liste, workspace unique sélectionné par défaut
- **Doctor** : prérequis manquant affiche instructions d'installation
- **Modules MVP** : génération docker produit network/web-php/traefik, génération aws-lambda produit web-php sans network/traefik, postgres/redis docker et aws-lambda

### Générateurs pour les tests de propriétés

Les générateurs `rapid` suivants sont nécessaires :

```go
// Génère un NormalizedModel valide aléatoire
func GenNormalizedModel(t *rapid.T) *NormalizedModel

// Génère un NormalizedWorkspace valide aléatoire
func GenNormalizedWorkspace(t *rapid.T) *NormalizedWorkspace

// Génère une AppConfig valide aléatoire
func GenAppConfig(t *rapid.T) *AppConfig

// Génère un StackManifest valide aléatoire
func GenStackManifest(t *rapid.T) *StackManifest

// Génère un ModuleManifest valide aléatoire
func GenModuleManifest(t *rapid.T) *ModuleManifest

// Génère un CompositionPlan valide aléatoire
func GenCompositionPlan(t *rapid.T) *CompositionPlan

// Génère un DAG acyclique de modules aléatoire
func GenModuleDAG(t *rapid.T) []*ResolvedModule

// Génère un fichier YAML v1 valide aléatoire
func GenV1Config(t *rapid.T) []byte

// Génère un fichier YAML v2 valide aléatoire
func GenV2Config(t *rapid.T) []byte

// Génère une configuration avec N erreurs de validation
func GenInvalidConfig(t *rapid.T, numErrors int) ([]byte, []ValidationError)
```

### Tests d'intégration et snapshots

- Les répertoires `examples/` contiennent des configurations complètes avec les sorties Terraform attendues
- Les tests de snapshot comparent la sortie générée avec les fichiers de référence
- Toute modification de la génération doit mettre à jour les snapshots (via flag `--update-snapshots`)
- Les tests d'intégration CLI exécutent les commandes en sous-processus et vérifient les codes de sortie et la sortie standard

### Structure des tests

```text
engine/
  parser/
    parser_test.go          # Tests unitaires parsing v1/v2
    parser_property_test.go # Tests de propriétés P1-P5, P17-P21
    testdata/               # Fixtures YAML
  catalog/
    catalog_test.go         # Tests unitaires chargement
    catalog_property_test.go # Test de propriété P6
    testdata/               # Manifestes de test
  resolver/
    resolver_test.go        # Tests unitaires résolution
    resolver_property_test.go # Tests de propriétés P7-P9, P15
  planner/
    planner_test.go         # Tests unitaires graphe/tri
    planner_property_test.go # Test de propriété P10
  generator/
    generator_test.go       # Tests unitaires + snapshots
    generator_property_test.go # Tests de propriétés P12-P14, P16
  integration_test.go       # Test de propriété P11 (déterminisme bout en bout)
cli/
  internal/commands/
    commands_test.go        # Tests unitaires CLI
    commands_property_test.go # Test de propriété P22
```
