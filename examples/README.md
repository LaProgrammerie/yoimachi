# Exemples Yoimachi

Exemples et fixtures de régression. Chaque exemple contient une configuration d'entrée et la sortie Terraform attendue.

## Structure

```
examples/<nom>/
├── input/       # yoimachi.yaml (configuration source)
└── expected/    # Fichiers Terraform générés attendus
```

## Exemples disponibles

| Exemple | Description |
|---|---|
| `symfony-docker` | Application Symfony déployée en Docker local |
| `php-api-lambda` | API PHP déployée sur AWS Lambda |
| `v1-migration` | Migration depuis le format de configuration v1 |
