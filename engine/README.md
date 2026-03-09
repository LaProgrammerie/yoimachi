# Yoimachi Engine

Moteur de composition Yoimachi. Ce module Go implémente le pipeline complet de transformation d'une configuration YAML en fichiers Terraform.

**Module Go :** `github.com/yoimachi/engine`

## Pipeline

```
parser → catalog → resolver → planner → generator → runner
```

## Packages

| Package | Rôle |
|---|---|
| `parser` | Lecture et validation des fichiers `yoimachi.yaml` |
| `catalog` | Chargement des manifestes de stacks et modules |
| `resolver` | Résolution des dépendances entre modules |
| `planner` | Construction du plan d'exécution |
| `generator` | Génération des fichiers Terraform |
| `runner` | Exécution de Terraform/OpenTofu |
| `testutil` | Générateurs pour les tests property-based |

## Tests

```bash
cd engine && go test ./...
```

Les tests property-based utilisent [pgregory.net/rapid](https://pgregory.net/rapid) pour vérifier les invariants du pipeline (idempotence du parser, cohérence du planner, etc.).
