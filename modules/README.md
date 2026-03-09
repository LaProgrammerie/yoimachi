# Modules Terraform Yoimachi

Implémentations Terraform des modules Yoimachi. Chaque module contient un répertoire `terraform/` avec des sous-répertoires par destination.

## Structure

```
modules/<nom>/terraform/
├── docker/        # Implémentation pour Docker (développement local)
├── aws-lambda/    # Implémentation pour AWS Lambda
└── aws/           # Implémentation pour AWS générique
```

## Modules disponibles

| Module | Description |
|---|---|
| `network` | Réseau Docker ou VPC AWS |
| `web-php` | Application PHP (conteneur Docker ou fonction Lambda) |
| `postgres` | Base de données PostgreSQL |
| `redis` | Cache Redis |
| `traefik` | Reverse-proxy Traefik (Docker) |
