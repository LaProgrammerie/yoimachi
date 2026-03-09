# Yoimachi

**Compositeur d'infrastructure orienté application pour applications web.**

Yoimachi transforme une configuration YAML décrivant votre application web en fichiers Terraform/OpenTofu prêts à déployer. Décrivez vos services (PHP, base de données, cache, reverse-proxy…), choisissez une destination (Docker local ou AWS Lambda), et Yoimachi génère l'infrastructure correspondante.

## Pipeline

```
yoimachi.yaml → parser → catalog → resolver → planner → generator → runner (terraform/tofu)
```

## Structure du monorepo

| Répertoire | Description |
|---|---|
| `engine/` | Moteur de composition — module Go `github.com/yoimachi/engine` |
| `cli/` | Interface en ligne de commande — module Go `github.com/yoimachi/cli` |
| `catalog/` | Manifestes YAML des stacks et modules |
| `modules/` | Implémentations Terraform par destination |
| `templates/` | Templates de projets (Symfony, Laravel) |
| `examples/` | Fixtures de régression |
| `tools/` | Scripts de build |

## Démarrage rapide

```bash
# Créer un nouveau projet Symfony
yoimachi new symfony

# Valider la configuration
yoimachi validate

# Générer les fichiers Terraform
yoimachi generate

# Déployer l'infrastructure
yoimachi up
```

## Concepts clés

- **Workspaces** — Environnements de déploiement (default, prod…). Chaque workspace cible une destination.
- **Destinations** — `docker` pour le développement local, `aws-lambda` pour le cloud.
- **Stacks** — Assemblages prédéfinis de modules (ex : `symfony-web`, `php-api-lambda`).
- **Modules** — Briques d'infrastructure réutilisables (network, web-php, postgres, redis, traefik).

## Spécification

La spécification complète du projet se trouve dans `.kiro/specs/yoimachi-platform/`.

## Licence

Voir les fichiers `LICENSE` dans chaque module.
