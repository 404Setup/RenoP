---
title: Vue d’ensemble de l’API
order: 1
category: Référence API
description: Routes, identifiants, protobuf binaire et traitement des réponses
---

# API HTTP de RenoP

RenoP expose des API de gestion, des protocoles de paquets et une API d’autorisation OAuth. L’adresse locale par défaut
est `http://localhost:3000`.

Consultez l’[intégration client](./client-integration.md) pour choisir les identifiants et l’encodage.
La [référence API](/api) répertorie les points de terminaison ; la [spécification OpenAPI](/assets/openapi.yaml) est
téléchargeable.

## Structure des routes

| Préfixe                         | Usage                                                                 |
|:--------------------------------|:----------------------------------------------------------------------|
| `/api/*`                        | Gestion : authentification, comptes, paramètres, état et messages     |
| `/{repo}/*`                     | Téléversement, téléchargement et suppression selon le format du dépôt |
| `/{npm-repo}/*`                 | Packuments npm, tarballs, publication, dist-tags et recherche         |
| `/index/*` ou `/{repo}/index/*` | Index clairsemé Cargo                                                 |
| `/v2/*`                         | Distribution Docker et OCI v2                                         |
| `/javadoc/*`                    | Consultation sécurisée des Javadocs                                   |
| `/cargodoc/*`                   | Consultation sécurisée des Cargodocs                                  |

## Formats et Protobuf

### Convention documentaire

Chaque interface indique méthode/chemin, authentification, permissions, messages bornés, statuts et effets persistants.
Les exemples utilisent `http Request`, `http Response`, `protobuf`, `json Decoded protobuf` ou `bash`.
Le JSON décodé ne change pas le format protobuf transmis. Ne publiez jamais de vrais secrets ou cookies de session.
Les exceptions des protocoles de paquets indiquent leur format.
Voir [sécurité des connexions et jetons](./login-security.md).

Les API de gestion avec schéma utilisent protobuf binaire. Envoyez `Content-Type: application/x-protobuf` ; les requêtes
acceptent aussi `application/protobuf` et `application/octet-stream`. Sans Content-Type, protobuf reste le défaut.
Un corps JSON est rejeté avec une erreur `400` ou `415` selon l’endpoint. Les réponses utilisent toujours
`application/x-protobuf` ; `Accept`
n’active pas JSON. Utilisez `proto/api/v1/api.proto` de la version déployée.

Les requêtes restent limitées à 1 MiB, avec les limites plus basses propres aux endpoints. Les exemples JSON associés
aux messages protobuf montrent les champs décodés, pas un format de transport JSON. Les endpoints exclusivement JSON,
protocoles natifs, parties binaires, texte de santé et erreurs conservent leurs formats déclarés.

Le contrôle vérifie le corps avant sa mise en mémoire par le gestionnaire, même sans `Content-Length` ; un dépassement
renvoie `413`. Les documents juridiques conservent leurs budgets plus élevés. Les avatars, mises à jour, MMDB et parties
binaires appliquent leurs propres limites. Les blobs Docker sont écrits en flux dans des fichiers temporaires ; un
échec de lecture ou d’écriture supprime le transfert incomplet sans annoncer un succès.

## Transports d’authentification

- **Cookie navigateur** : `renop_session=<session_id>`. Ce secret HttpOnly n’est accepté ni dans les en-têtes ni dans
  les URL.
- **Jeton API Bearer** : `Authorization: Bearer <token>`. Les capacités du jeton sont toujours croisées avec les
  autorisations actuelles du compte.
- **Basic Auth pour les protocoles de paquets** : `Authorization: Basic <base64(user:api_token)>`.

Basic Auth ne peut pas appeler les API de gestion. Les identifiants dans les paramètres d’URL et
`Authorization: Session` sont refusés.

## Codes HTTP usuels

| Code                      | Signification    | Usage                                                         |
|:--------------------------|:-----------------|:--------------------------------------------------------------|
| `200 OK`                  | Réussite         | Requête traitée avec un corps de réponse                      |
| `201 Created`             | Créé             | Ressource ou téléversement initialisé                         |
| `204 No Content`          | Réussite         | Requête traitée sans corps                                    |
| `400 Bad Request`         | Requête invalide | Paramètres ou corps invalides                                 |
| `401 Unauthorized`        | Non authentifié  | Identifiants absents ou invalides                             |
| `403 Forbidden`           | Interdit         | Autorisation insuffisante ou adresse IP temporairement bannie |
| `404 Not Found`           | Introuvable      | Ressource absente                                             |
| `409 Conflict`            | Conflit          | État incompatible ou ressource déjà existante                 |
| `429 Too Many Requests`   | Limite atteinte  | Débit autorisé dépassé                                        |
| `503 Service Unavailable` | Indisponible     | Service surchargé ou dépendance temporairement indisponible   |

## Index de référence

### Premiers pas

- [Intégration de l’API HTTP](./client-integration.md)

### Identité et sécurité

- [API d’authentification](./authentication.md)
- [Jetons d'API et utilisateurs](./tokens.md)
- [Sécurité des connexions et jetons](./login-security.md)
- [Serveur d’autorisation OAuth](./oauth-server.md)

### Protocoles de paquets

- [API de stockage et téléversement](./storage.md)
- [API du registre Maven](./maven.md)
- [API du registre Cargo](./cargo.md)
- [API du registre npm](./npm.md)
- [API Docker / OCI Registry v2](./docker.md)
- [API de cryptographie GPG](./gpg.md)

### Gestion du serveur

- [API des paramètres](./settings.md)
- [API d’état et de télémétrie](./status.md)
- [API de mise à jour intégrée](./updater.md)
- [Journaux globaux et activité](./logs.md)
- [API des statistiques de téléchargement](./statistics.md)
- [Limitation de débit et défense](./rate-limit.md)

### Équipes, messages et quotas

- [Équipes globales](./global-teams.md)
- [API des tickets](./tickets.md)
- [API du centre de messages](./messages.md)
- [Quotas de trafic et cartes de réinitialisation](./traffic.md)
- [Quotas de publication](./publication-quotas.md)
