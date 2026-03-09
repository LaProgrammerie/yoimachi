# Catalogue Yoimachi

Catalogue de stacks et modules Yoimachi. Les manifestes YAML décrivent les composants d'infrastructure disponibles et leurs assemblages.

## Structure

```
catalog/
├── stacks/          # Assemblages prédéfinis de modules
│   ├── symfony-web/
│   └── php-api-lambda/
└── modules/         # Définitions de modules individuels
    ├── network/
    ├── web-php/
    ├── postgres/
    ├── redis/
    └── traefik/
```

- **Stacks** — Combinaisons de modules formant une architecture complète (ex : `symfony-web` = network + web-php + postgres + traefik).
- **Modules** — Briques unitaires d'infrastructure. Chaque module déclare ses paramètres, dépendances et destinations supportées.
