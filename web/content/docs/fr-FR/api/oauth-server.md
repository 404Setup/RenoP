---
title: Serveur d’autorisation OAuth
description: Enregistrement, approbation, consentement du navigateur, PKCE et révocation des autorisations.
category: API
order: 90
---

# Serveur d’autorisation OAuth

## Configuration et approbation

Cette fonction est distincte de la connexion par un fournisseur externe. Les administrateurs l’activent dans
**Applications OAuth**
et configurent l’origine publique de l’émetteur. HTTPS est obligatoire sauf en développement local sur l’interface de
bouclage. Elle est désactivée par défaut.
Les utilisateurs enregistrent un nom, une description, un site HTTPS, une politique de confidentialité, des retours
exacts et des permissions.
Les clients publics n’ont pas de secret. Les clients confidentiels le reçoivent une seule fois et le conservent
exclusivement côté serveur.
L’enregistrement et les changements de métadonnées nécessitent l’approbation d’un administrateur. Les nouveaux retours
et permissions proposés ne sont pas actifs.
Modifier, examiner, désactiver, supprimer ou renouveler un secret invalide les codes et jetons existants de
l’application.

| Opération du navigateur    | Point d’entrée                                                     |
|----------------------------|--------------------------------------------------------------------|
| Disponibilité              | `GET /api/oauth/status`                                            |
| Applications personnelles  | `GET /api/oauth/applications`                                      |
| Enregistrement             | `POST /api/oauth/applications`                                     |
| Soumettre les métadonnées  | `PUT /api/oauth/applications/{id}`                                 |
| Examen ou cycle de vie     | `POST /api/oauth/applications/{id}/actions`                        |
| Préparer le consentement   | `GET /api/oauth/authorization`                                     |
| Répondre au consentement   | `POST /api/oauth/consent`                                          |
| Autorisations personnelles | `GET /api/oauth/grants`                                            |
| Révoquer une autorisation  | `DELETE /api/oauth/grants/{id}`                                    |
| Paramètres administratifs  | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

Ces opérations utilisent le format binaire `application/x-protobuf` et le cookie de session, pas de jetons API ni de
mots de passe.
Lorsque MFA est actif, les changements d’application et de paramètres utilisent la vérification de sécurité existante à
usage unique.
L’examen est lié à la révision actuelle de l’application et revérifie les droits effectifs de l’administrateur.

## Protocole et consentement

La découverte utilise `GET /.well-known/oauth-authorization-server`. Appelez `GET /oauth/authorize` avec
`response_type=code`,
le `client_id` enregistré, le `redirect_uri` exact, `scope`, un `state` imprévisible et non vide, `code_challenge` et
`code_challenge_method=S256`. Les fragments, correspondances génériques et paramètres répétés sont refusés.
Après connexion locale, le navigateur affiche l’application approuvée, sa confidentialité, la destination exacte et les
données demandées.
Le consentement expire après cinq minutes, est lié à cette session et ne peut recevoir qu’une réponse. Un refus renvoie
`error=access_denied`. Vérifiez `state` et `iss` dans le retour avant d’accepter le code.

Échangez le code valable deux minutes à `POST /oauth/token` au format formulaire, avec le vérificateur PKCE d’origine :

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

Les clients confidentiels s’authentifient aussi avec `client_secret_basic` ou `client_secret_post`, jamais les deux
ensemble.
Les jetons durent quinze minutes. `GET /oauth/userinfo` accepte uniquement leur en-tête d’autorisation Bearer.
Le `sub` par paire est propre au client. `profile` partage seulement l’identifiant et le nom affiché ; `email` partage,
si disponible,
l’adresse principale vérifiée. Rôles, droits sur les dépôts, autorisations externes et identifiants secrets ne sont
jamais partagés.
Ce service fournit des codes d’autorisation OAuth, pas OpenID Connect : aucun jeton d’identité, flux implicite ou par
mot de passe, ni jeton de renouvellement.

## Révocation et limites

`POST /oauth/revoke` utilise un formulaire, le jeton et la même authentification client. Les jetons inconnus ou déjà
révoqués
renvoient aussi un succès sans révéler leur propriétaire. Réutiliser un code valide révoque le jeton qu’il a produit.
Les changements de sécurité, blocages actifs, suppression, expiration et suspension du propriétaire de l’application
invalident l’accès.
Désactiver le service ou changer l’émetteur invalide également les anciennes autorisations. Les réactiver ne les
restaure pas.
Les points d’entrée publics autorisent CORS sans identifiants du navigateur ; la gestion garde la politique d’origine de
l’instance.
Chaque compte peut enregistrer 32 applications, et l’instance 2 048. Consentements, codes et jetons ont des limites
distinctes
par compte et globales, un nettoyage à expiration et une admission réseau bornée. Aucun secret n’est journalisé.
