---
title: Sécurité des connexions et jetons
order: 23
category: Référence API
description: Environnement de session, confirmation de connexion et règles IP des jetons
---

# Sécurité des connexions et jetons

## Environnement de session navigateur

Les sessions lient la langue affichée, la liste de langues, le User-Agent et l’IP issue des proxys approuvés.
Les en-têtes `X-Renop-Display-Language` et `X-Renop-Languages` portent ces préférences ; un Cookie les conserve
pendant les redirections. Un changement révoque la session et tente d’envoyer un avertissement avant
`401 SESSION_ENVIRONMENT_CHANGED`. Ni les en-têtes ni l’estimation IP ne prouvent l’identité d’un appareil.

## Confirmation de connexion inhabituelle

Après vérification des identifiants et du MFA requis, une localisation nouvelle ou dangereuse bloque la connexion
avec `LOGIN_APPROVAL_REQUIRED`. Le fragment du lien contient un défi aléatoire de 256 bits à usage unique.
Ouvrir la page ne l’approuve pas : il faut choisir Autoriser ou Refuser. L’échec de mise en file du courrier refuse
la session et renvoie `503 LOGIN_APPROVAL_DELIVERY_FAILED`.

| Méthode et chemin                                    | Autorité                            | Message et limites                                         |
|:-----------------------------------------------------|:------------------------------------|:-----------------------------------------------------------|
| `POST /api/auth/login-approval`                      | Défi à usage unique reçu par e-mail | `LoginApprovalRequest`, 4 KiB ; `204`, `400`, `429`        |
| `GET /api/auth/profile/login-security`               | Session navigateur du compte        | `LoginSecurityStatus` ; `200`, `401`, `503`                |
| `GET /api/auth/profile/login-security?account=alice` | Administrateur système              | Même message ; autre compte interdit sans autorité (`403`) |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

La langue affichée, la liste de langues, le User-Agent et l’IP extraite via les seuls proxys approuvés sont liés à la
session. Un changement révoque la session, tente d’envoyer un e-mail et renvoie `401 SESSION_ENVIRONMENT_CHANGED`.
Une connexion inhabituelle ne crée aucune session avant validation des identifiants/MFA et confirmation par e-mail.
L’accord vaut 30 jours pour cet environnement exact, le refus 24 heures ; le défi expire après 30 minutes.
Un échec d’envoi bloque la connexion (`503 LOGIN_APPROVAL_DELIVERY_FAILED`).

Trois jours distincts de connexion établissent une adresse habituelle ; elle expire après 90 jours inutilisés.
Les adresses distantes ou les opérateurs différents restent inhabituels. Les IP proxy/VPN, hébergement ou abus ne sont
pas apprises. Les coordonnées et les candidats de localisation inférés sont réservés aux administrateurs et ne prouvent
pas une localisation physique ni une véritable IP derrière un proxy.

## Liste IP autorisée des jetons API

`GET` et `PUT /api/auth/profile/api-tokens/:id/ip-policy` exigent la session navigateur du propriétaire du jeton.
Le message `APITokenIPPolicy` est limité à 32 KiB et 128 règles. `404` indique l’absence de jeton détenu,
`400` une règle invalide, `403` une autorité insuffisante, `503` une recherche ou persistance indisponible.

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

Les règles OR acceptent `ip`, `cidr`, `range`, `country` (ISO), `region`, `city`, `district`, `asn` et `geo`.
`common_nearby` couvre 100 km autour des adresses habituelles sûres, ou la même ville/région sans coordonnées.
Un champ absent n’accorde rien ; une politique activée vide refuse tout. Bearer, Basic des paquets et jetons Docker
appliquent la même politique (`403 API_TOKEN_IP_DENIED`), avec contrôle des révocations et rotations.

Une IP/CIDR/plage explicite fonctionne sans fournisseur géographique. Les champs géographiques doivent correspondre
à la base configurée ; un champ absent ne donne aucun accès. Une recherche nécessaire indisponible renvoie `503`.
Docker vérifie aussi les portées, cibles, désactivations, expirations, rotations et règles actuelles du jeton.

## Fermeture et nettoyage des journaux

`GET /api/auth/profile/retirement` renvoie `AccountRetirementPlan`, DELETE accepte `AccountRetirementRequest`
(1 KiB). La confirmation égale le nom du compte ; `409` renvoie le plan, `204` indique le succès.
La classification IP européenne déclenche l’effacement immédiat des données privées et journaux liés ; les tombstones
et historiques publics restent conservés. Les sauvegardes et fournisseurs externes relèvent de l’exploitant.
Le nettoyage administratif comprend les journaux de plus de 30 jours et signale les erreurs partielles.

La classification IP ne vérifie pas la résidence et ne remplace pas l’examen des droits d’effacement par l’exploitant.
Les fenêtres de conservation de la fermeture ordinaire et les journaux récents restent protégés.

## Extensions des fournisseurs

Les paramètres OAuth `perms`, `logout_url` et `reuse_authorization` dépendent du fournisseur. OIDC tente `prompt=none`
puis au plus une reprise interactive ; le fournisseur décide du consentement.
`POST /api/auth/oauth/:provider/logout` exige la session Cookie correspondante et renvoie `LogoutResponse`, ou `204`
sans preuve externe. Un URL de fermeture navigateur n’est pas un endpoint POST/Bearer serveur.
`POST /api/auth/oauth/:provider/disconnect` exige également cette session. La déconnexion locale précède les requêtes
externes ; retirer
une liaison conserve la protection du dernier moyen de connexion et n’est pas une révocation globale du fournisseur.
La reprise interactive utilise un nouvel état et PKCE sans rejouer l’autorisation préalable. Les rappels signés et
backchannel conservent leurs vérifications indépendantes.
