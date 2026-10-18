---
title: Quotas de trafic et cartes de réinitialisation
order: 20
category: Référence API
description: Quotas de téléchargement, sanctions IP, journaux et cartes des comptes
---

# Quotas de trafic et cartes de réinitialisation

Les interfaces utilisent le protobuf binaire de `proto/api/v1/api.proto`. Les requêtes et réponses utilisent
`application/x-protobuf`. Les cartes et journaux exigent un cookie de session du navigateur. Les administrateurs créent
les cartes et consultent les journaux ; les utilisateurs reçoivent et utilisent uniquement les cartes de leur compte.

## Quotas et informations IP

Définissez les quotas limités des comptes et visiteurs dans Paramètres → Services et réseau → Trafic.
Le service IP propose les modes désactivé, MMDB et API externe. Les clés API sont uniquement accessibles en écriture.
Le délai sans activité est configurable en secondes et vaut 30 par défaut.
Un changement de capacité conserve la consommation : le solde vaut `max(0, nouvelle capacité - consommation)`.

La limitation renforcée est facultative et exige le service IP activé et des quotas globaux limités.
Les comptes illimités sont exemptés. Désactiver le service IP ou rendre les deux catégories illimitées désactive cette
option.
Les indicateurs de mandataire ou d’abus réduisent durablement le quota IP anonyme à 20 %, même après réinitialisation.
Ce pourcentage est configurable.

Pour les comptes, sept jours sur des IP à risque appliquent un facteur de 60 %. Continuer pendant 31 jours après
la première sanction ajoute un facteur de 50 %. Chaque période de 18 jours sur des IP propres retire une sanction.
Le retour après inactivité applique au plus un retrait en attente, sans cumuler plusieurs retraits.
Le dernier retrait est suivi de 14 jours supplémentaires de surveillance. Une IP à risque pendant la récupération
ou la surveillance rétablit les sanctions retirées et ajoute 30 %, avec trois sanctions au maximum :
`200 GB × 60% × 50% × 30% = 18 GB`.

Les IP d’hébergement partagent un quota supplémentaire avec le réseau déclaré par le fournisseur si son préfixe est
accepté.
Les multiplicateurs IPv4 /24, /23 et /16 valent 120, 200 et 1200 par défaut et sont configurables.
Les multiplicateurs IPv6 /64, /56, /48 et /32 sont fixés à 2, 28, 48 et 300.
Les autres préfixes ne créent pas de quota partagé. La multiplication est saturée pour éviter les dépassements.

## Journaux de déduction

Les administrateurs consultent les déductions conservées pendant 14 jours. Elles indiquent le compte authentifié, l’IP,
le fichier, le dépôt, le chemin demandé, les octets déduits, les connexions actives et la reprise du téléchargement.
Les remboursements mettent à jour la même entrée. La pagination renvoie un `next_cursor` opaque.

| Méthode | Interface                            | Usage                                           |
|:--------|:-------------------------------------|:------------------------------------------------|
| GET     | `/api/traffic-quota`                 | Quota du compte ou de l’IP anonyme              |
| GET     | `/api/traffic-quota/logs`            | Journal administrateur avec `cursor` facultatif |
| GET     | `/api/settings/ip-database`          | Paramètres IP administrateur                    |
| PUT     | `/api/settings/ip-database`          | Modifier `IPDatabaseConfig`                     |
| POST    | `/api/settings/ip-database/mmdb`     | Envoyer MMDB par formulaire multipart           |
| GET     | `/api/settings/domain/traffic_limit` | Paramètres de trafic administrateur             |
| PUT     | `/api/settings/domain/traffic_limit` | Modifier `TrafficLimitConfig`                   |

## Cartes de réinitialisation

Un administrateur crée un CDKEY ou distribue une carte à un compte ou à tous les comptes admissibles. La
prévisualisation
exige une confirmation pour recevoir la carte et ne la réserve pas. Une carte bancaire reste conservée jusqu’à
utilisation ou expiration.
Une carte immédiate s’active atomiquement à réception. Une expiration nulle signifie aucune échéance.
Le trafic global illimité interdit création, distribution, réception et utilisation. Aucun compte illimité ne peut
recevoir de carte.
Les CDKEY sont stockés sous forme de hachages ; des réceptions concurrentes ne peuvent pas distribuer une carte deux
fois.

| Type                    | Effet                                                                            |
|:------------------------|:---------------------------------------------------------------------------------|
| `penalty`               | Retirer une à trois sanctions ; le dernier retrait termine la surveillance       |
| `hourly`                | Réinitialiser le quota horaire                                                   |
| `daily`                 | Réinitialiser les quotas horaire et quotidien                                    |
| `monthly`               | Réinitialiser les quotas horaire, quotidien et mensuel                           |
| `complete`              | Réinitialiser tous les quotas, sanctions et surveillance                         |
| `traffic_credit`        | Ajouter des octets horaires, quotidiens et mensuels cumulables                   |
| `publication_reset`     | Réinitialiser la consommation de publication du compte, sans toucher aux équipes |
| `publication_credit`    | Ajouter des limites cumulables de fichiers, stockage et publications             |
| `publication_unlimited` | Publication du compte illimitée ; non cumulable                                  |
| `unlimited`             | Trafic illimité et retrait des sanctions ; non cumulable                         |

Les avantages utilisent `extra_validity_seconds` ; zéro signifie permanent. L’expiration conserve la consommation.
Les avantages de publication appartiennent à l’identifiant immuable du compte, sans modifier les quotas distincts des
équipes.

| Méthode | Interface                             | Usage                                                                 |
|:--------|:--------------------------------------|:----------------------------------------------------------------------|
| GET     | `/api/traffic-quota/cards`            | Cartes bancaires disponibles du compte                                |
| POST    | `/api/traffic-quota/cards`            | Création ou distribution administrateur via `TrafficResetCardRequest` |
| POST    | `/api/traffic-quota/cards/claim`      | Prévisualiser ou confirmer `TrafficResetCardClaim`                    |
| POST    | `/api/traffic-quota/cards/{card}/use` | Consommer une carte bancaire une seule fois                           |

Une carte invalide, expirée, utilisée ou incompatible renvoie `409` et `X-Renop-Error-Code: traffic_card_unavailable`.
Les corps de création et réception sont limités à 4096 octets. Un échec ne consomme pas la carte et ne modifie pas
partiellement les quotas.
