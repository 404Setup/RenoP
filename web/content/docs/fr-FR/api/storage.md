---
title: API de stockage et téléversement
order: 10
category: Référence API
description: Opérations directes et téléversements repris et bornés
---

# API de stockage et téléversement

Les routes directes concernent Maven, `files` et les dépôts natifs gérés. npm, Cargo et Docker utilisent leurs
protocoles natifs. Chaque mutation
vérifie la capacité du Token, les droits du dépôt, son format et, pour Maven, la politique du domaine.

## Opérations directes

Le chemin canonique est `/{repo}/{path...}`. Les lectures prennent en charge validateurs HTTP et plages d’octets. Un
dépôt `HIDDEN` est absent des listes mais reste lisible par chemin exact ; un dépôt `PRIVATE` exige une autorisation.

### Télécharger

- **Requête** : `GET /{repo}/{path}` ou `HEAD /{repo}/{path}`
- Un fichier absent peut être résolu par un miroir activé et mis en cache selon la politique configurée.

### Téléverser

- **Requête** : `PUT /{repo}/{path}`
- **Authentification** : jeton API avec `repository:publish` et droits actuels d’écriture ou du domaine ; Basic refuse
  les mots de passe de compte.
- Maven n’accepte que des coordonnées et métadonnées valides sous un domaine vérifié. `files` accepte les chemins
  arbitraires assainis et leur remplacement.

### Supprimer

- **Requête** : `DELETE /{repo}/{path}`
- **Authentification** : API Token avec `repository:delete` ou autre identifiant autorisé, plus le droit de suppression.

## Téléversements découpés et repris

Les métadonnées sont en protobuf et les parties sont binaires. Le serveur contrôle la destination finale, borne taille
et sessions, puis supprime les fichiers temporaires abandonnés.

### Initialiser

- **Chemin** : `POST /api/upload/chunked/`
- **Content-Type** : `application/x-protobuf` avec `ChunkedUploadInitRequest` binaire ; JSON n’est pas accepté.
- `purpose` vaut `storage` ou `updater`. Pour le stockage, `path` commence par le nom du dépôt.

Cet exemple présente les champs décodés, pas une requête JSON. Le succès renvoie `ChunkedUploadInitResponse` binaire
avec `upload_id`, `chunk_size`, `chunk_count` et `purpose`.

```json
{
  "purpose": "storage",
  "filename": "app-1.0.0.jar",
  "size": 524288000,
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "generate_checksums": true,
  "chunk_size": 4194304,
  "gpg_signature_expected": false
}
```

### Envoyer une partie

- **Chemin** : `PUT /api/upload/chunked/{upload_id}/{index}`
- **Content-Type** : `application/octet-stream`.
- Les parties peuvent être parallèles. Renvoyer un index accepté est idempotent ; une longueur incorrecte est refusée.

### Terminer ou annuler

- **Terminer** : `POST /api/upload/chunked/{upload_id}/complete`
- **Annuler** : `DELETE /api/upload/chunked/{upload_id}`
- Une seule finalisation gagne. Elle vérifie les parties et droits, puis valide via le verrou du dépôt.

Le succès renvoie `ChunkedUploadCompleteResponse` binaire ; l’exemple suivant présente les champs décodés.
L’annulation renvoie `204 No Content`.

```json
{
  "status": "created",
  "message": "",
  "path": "releases/com/example/app/1.0.0/app-1.0.0.jar",
  "release_id": ""
}
```

Avec GPG obligatoire, la réponse peut être `202 Accepted` avec `release_id` pendant la quarantaine.

Pour `purpose=updater`, un candidat vérifié renvoie `ready_to_restart` sans chemin de dépôt. Une signature exécutable
absente, invalide, expirée ou différente renvoie `400` avec `signature_verification_failed` et rejette le candidat ;
consultez `UpdateState` avec `GET /api/updater/status` et voir [l’API de mise à jour](./updater.md).

## API des ressources natives gérées

Ces endpoints JSON gèrent les ressources APK, apt, Conan, Conda/Conda native et rpm/yum. Les mutations exigent une
session Cookie du navigateur. Les clients utilisent leurs chemins natifs ; les scopes du Token sont croisés avec les
droits actuels sur la ressource.

| Opération | Endpoint                                                                | Rôle                                                                                                     |
|-----------|-------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------|
| `GET`     | `/api/native/repositories/{repo}/resources`                             | Lister les ressources ; `name` sélectionne les détails, `limit` vaut 1–100 et `offset` va jusqu’à 10000. |
| `POST`    | `/api/native/repositories/{repo}/resources`                             | Réserver avec `{"name":"example"}` ; exige le droit de publication du dépôt.                             |
| `PUT`     | `/api/native/repositories/{repo}/resources`                             | Modifier `name`, `description` et la clé publique `signing_key` ; exige L3.                              |
| `DELETE`  | `/api/native/repositories/{repo}/resources`                             | Libérer la ressource vide désignée par `name` ; exige L4 et aucune validation en attente.                |
| `PUT`     | `/api/native/repositories/{repo}/resources/members`                     | Définir `name`, `username` et `level` (0–4, ou -1 pour supprimer) ; conserve le dernier propriétaire L4. |
| `GET`     | `/api/native/repositories/{repo}/resources/key?name={name}`             | Télécharger la clé publique en respectant la visibilité des ressources non publiées.                     |
| `GET`     | `/api/native/repositories/{repo}/resources/users?name={name}&q={query}` | Rechercher au plus huit utilisateurs visibles pour l’éditeur de droits L3.                               |

`new_packages` valide la première publication ; `every_version` valide chaque version. Avec `202`, les fichiers restent
masqués en attendant signatures ou validation ; une validation fournit `X-RenoP-Review-ID`. Les noms des paquets doivent
correspondre aux métadonnées. Les index générés ne peuvent pas être téléversés. APK et RPM exigent une signature native
valide liée à la clé configurée. Conan exige le manifeste signé produit par `scripts/conan/sign.py`. APT signe les index
et Conda n’exige pas de signature détachée supplémentaire. Voir
la [configuration des dépôts](/docs/configuration/repositories).

APT vérifie entièrement les TAR de contrôle et de données, les fins des flux compressés et les limites des membres ar.
Le contrôle conserve une limite décodée de 64 MiB, 4 096 entrées et un fichier de contrôle de 1 MiB. Les données sont
limitées à 8 GiB décodés et 100 000 entrées ; les membres ar supplémentaires valides après les données restent acceptés.
Les anciens TAR bzip2 de Conda sont vérifiés jusqu'à la fin. Un conteneur `.conda` exige `metadata.json` au format 2,
un TAR d'informations et un TAR de données ; chaque membre ZIP est lu entièrement avec vérification de sa somme.
Le conteneur admet au plus 16 membres sans sous-répertoire et 8 GiB d'octets membres. Le TAR d'informations est limité
à 64 MiB et 4 096 entrées ; les données et les anciens TAR à 8 GiB et 100 000 entrées. APK conserve ses fragments TAR
gzip indépendants de signature et de contrôle ; les données finales exigent un TAR complet et une fin gzip valide.
Le contrôle APK reste limité à 64 MiB/4 096 entrées, les données à 8 GiB/100 000 entrées. Seul un remplissage nul peut
suivre le TAR, pas une archive cachée. Ces contrôles précèdent la publication sans remplacer la vérification des
signatures.

L’admission RPM lit toute la charge CPIO bornée, et pas seulement ses en-têtes de métadonnées. Elle prend en charge
`070701`, `070702` et `07070X`,
avec les index de fichiers simplifiés et les liens physiques, et vérifie les sommes CPIO ainsi que `TRAILER!!!` ou le
terminateur simplifié obligatoire.
Les charges brutes, gzip, bzip2, XZ, LZMA historique et Zstandard sont limitées à 8 GiB décodés et `100000` entrées ;
les dictionnaires sont limités à 64 MiB.
Seul un remplissage nul peut suivre la terminaison. LZMA historique n’a pas de somme de contrôle ; ces vérifications ne
remplacent pas la signature native ni l’empreinte de la charge brute.
