---
title: API de cryptographie GPG
order: 11
category: Référence API
description: Gestion des clés publiques OpenPGP et suivi des validations de signatures
---

# API de cryptographie GPG

Ces routes de profil exigent une session par cookie du navigateur ; les identifiants Basic et les jetons API ne sont pas
acceptés.
Les requêtes et les réponses réussies utilisent le protobuf binaire (`application/x-protobuf`), jamais JSON.
Encodez les messages de `proto/api/v1/api.proto` ; le schéma ci-dessous décrit les champs, pas un corps textuel.
Les corps de contrôle sont limités à 1 MiB. Les lectures de clés et d’historique renvoient `Cache-Control: no-store`.

## Points de terminaison

| Méthode et chemin                           | Succès           | Message ou effet                                 |
|:--------------------------------------------|:-----------------|:-------------------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                                     |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto`           |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | Supprimer l’association de clé du compte courant |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                                 |

## Lister les clés enregistrées

`GpgKeyList.keys` contient des `GpgKeyDto` avec `fingerprint`, `key_id`, `primary_identity`, `key_created_at`,
`key_expires_at`, `added_at` et `refreshed_at`. Les dates sont en millisecondes Unix ; une expiration absente vaut zéro.
Sans paramètre `username`, la lecture concerne le compte courant. Lire un autre compte exige des droits de gestion
actifs ;
un compte ordinaire reçoit `403 Forbidden` et ne peut consulter les clés ou l’historique d’un autre utilisateur.

## Enregistrer une référence de clé publique

Fournissez un identifiant de clé ou une empreinte complète, pas une clé armurée téléversée. RenoP résout la clé publique
via ses serveurs HTTPS configurés ou son cache vérifié. Les clés privées ne lui sont jamais transmises.
Préférez une empreinte complète pour éviter les identifiants ambigus.

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

Sérialisez ce message dans un fichier binaire avant de l’envoyer :

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

Le succès renvoie `201 Created` avec `GpgKeyDto` et inscrit un événement d’audit. Une référence ou un message invalide
renvoie `400` ; la limite de dix clés par compte renvoie `409` ; une référence ambiguë ou introuvable renvoie `422`.
Un corps trop volumineux renvoie `413`. Une panne d’infrastructure n’est jamais présentée comme un enregistrement
réussi.

## Supprimer une association de clé

Utilisez l’empreinte complète dans `DELETE /api/auth/profile/gpg/:fingerprint`. Seule l’association du compte
authentifié
est modifiée, avec un événement d’audit ; aucun nom cible ne permet de supprimer la clé d’un autre compte.
La mutation exige une preuve de sécurité récente si la MFA est active, ou une authentification primaire suffisamment
récente sinon. Voir la [sécurité des connexions et jetons](./login-security.md) pour la preuve liée au navigateur.

## Historique des publications

`GpgReleaseList` contient `releases`, `total`, `limit` et `offset`. `limit` vaut 20 par défaut et reste entre 1 et 100 ;
`offset` vaut zéro par défaut et ne peut être négatif. Le paramètre facultatif `username` suit la même règle de gestion.
L’historique inclut `queued`, `validating`, `success` et `failed`, pas seulement les téléversements encore en
quarantaine.
Chaque entrée contient dépôt/chemin, état et motif d’échec, indicateurs de signature et dates en millisecondes Unix.
Les artefacts en attente restent invisibles jusqu’au succès des contrôles existants de publication et de signature.
