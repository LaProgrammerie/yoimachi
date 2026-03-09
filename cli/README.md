# Yoimachi CLI

Interface en ligne de commande Yoimachi.

**Module Go :** `github.com/yoimachi/cli`

## Commandes

| Commande | Description |
|---|---|
| `validate` | Valider la configuration |
| `generate` | Générer les fichiers Terraform |
| `plan` | Afficher le plan d'exécution |
| `up` | Déployer l'infrastructure |
| `down` | Détruire l'infrastructure |
| `new` | Créer un nouveau projet à partir d'un template |
| `migrate` | Migrer une configuration v1 |
| `doctor` | Vérifier les prérequis système |
| `logs` | Afficher les logs des services |
| `status` | Afficher l'état de l'infrastructure |

## Build

```bash
cd cli && go build -o yoimachi ./cmd/yoimachi
```

## Tests

```bash
cd cli && go test ./...
```
