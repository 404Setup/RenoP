---
title: API de mise à jour intégrée
order: 13
category: Référence API
description: Vérification, téléchargement, installation hors ligne et redémarrage
---

# API de mise à jour sur place

Les paquets en ligne doivent provenir de l’hôte officiel RenoP ou du chemin de publication GitHub via des URL HTTPS
canoniques et des redirections fiables. Chaque exécutable RenoP embarque un bloc de signature de type Android APK
Signature Scheme v2 à la fin du binaire. Le démarrage et les mises à jour vérifient directement cette signature sur
l’exécutable ; les fichiers `.br.sig` séparés et les contournements manuels ont été supprimés.

Les mutations exigent une session gestionnaire ou un jeton avec `admin:updates`. Les erreurs renvoient du JSON et
l’en-tête `X-Renop-Error-Code`. Les réponses réussies sont en protobuf binaire `UpdateState` (`application/x-protobuf`)
défini dans `proto/api/v1/api.proto`.

## Lire l’état

`GET /api/updater/status` renvoie `UpdateState` avec un état parmi `idle`, `checking`, `available`, `downloading`,
`ready_to_restart`, `restarting`, `disabled` ou `error`. En conteneur, les mutations renvoient `409` avec
`container_managed`.

## Vérifier le canal configuré

`POST /api/updater/check?channel=release|nightly` renvoie `UpdateState` binaire. Le paramètre facultatif remplace le
canal pour cette requête.

## Lancer une installation en ligne

`POST /api/updater/install` télécharge le paquet, vérifie le SHA-256, extrait l’exécutable (`.br` ou `.zip`), contrôle
le système et l’architecture, extrait la signature embarquée, vérifie la concordance avec le programme en cours puis
contrôle le format, l’expiration, la signature et le hachage.

## Installer un paquet hors ligne

`POST /api/updater/upload` accepte le champ multipart `file` ou `package` (`.br` ou `.zip`). Les gros paquets passent
par l’API par morceaux avec `purpose=updater` et `POST /api/upload/chunked/{upload_id}/complete`.
Les paquets hors ligne subissent exactement les mêmes contrôles. Toute signature absente, invalide, expirée ou
différente est rejetée avec `400` et `signature_verification_failed`.

## Redémarrer

`POST /api/updater/restart` revérifie l’exécutable préparé par rapport à la signature active, l’applique puis redémarre
RenoP. En cas d’échec, le fichier temporaire est supprimé et le lancement est refusé.

## Codes d’erreur stables

`X-Renop-Error-Code` peut contenir `forbidden`, `insufficient_space`, `missing_file`, `install_busy`,
`invalid_package`, `incompatible_binary`, `signature_verification_failed`, `package_too_large`,
`package_processing_failed`, `check_failed`, `notification_failed`, `restart_failed` ou `container_managed`.
