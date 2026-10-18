---
title: OAuth-Autorisierungsserver
description: Clientregistrierung, Genehmigung, Browserzustimmung, PKCE und Autorisierungswiderruf.
category: API
order: 90
---

# OAuth-Autorisierungsserver

## Einrichtung und Genehmigung

Diese Funktion ist von der Anmeldung über externe Anbieter getrennt. Administratoren aktivieren sie unter
**OAuth-Anwendungen**
und konfigurieren den öffentlichen Aussteller-Ursprung. Außer bei lokaler Loopback-Entwicklung ist HTTPS nötig.
Standardmäßig ist sie deaktiviert.
Benutzer registrieren Name, Beschreibung, HTTPS-Website und Datenschutzerklärung, exakte Rückleitungsadressen und
Berechtigungsbereiche.
Öffentliche Clients haben kein Geheimnis. Vertrauliche Clients erhalten es einmalig und speichern es ausschließlich auf
ihrem Server.
Registrierung und Metadatenänderungen benötigen Administratorgenehmigung. Neue Adressen und Bereiche eines Antrags
werden nicht sofort aktiv.
Bearbeitung, Prüfung, Deaktivierung, Löschung oder Geheimniserneuerung machen vorhandene Codes und Zugriffstoken
ungültig.

| Browser-Vorgang            | Endpunkt                                                           |
|----------------------------|--------------------------------------------------------------------|
| Verfügbarkeit              | `GET /api/oauth/status`                                            |
| Eigene Anwendungen         | `GET /api/oauth/applications`                                      |
| Registrierung              | `POST /api/oauth/applications`                                     |
| Metadaten einreichen       | `PUT /api/oauth/applications/{id}`                                 |
| Prüfung oder Lebenszyklus  | `POST /api/oauth/applications/{id}/actions`                        |
| Zustimmung vorbereiten     | `GET /api/oauth/authorization`                                     |
| Zustimmung beantworten     | `POST /api/oauth/consent`                                          |
| Eigene Autorisierungen     | `GET /api/oauth/grants`                                            |
| Autorisierung widerrufen   | `DELETE /api/oauth/grants/{id}`                                    |
| Administratoreinstellungen | `GET /api/settings/oauth-server`, `PUT /api/settings/oauth-server` |

Browser-Vorgänge nutzen binäres `application/x-protobuf` und das Sitzungscookie, keine API-Token oder Passwörter.
Bei aktiviertem MFA nutzen Anwendungs- und Einstellungsänderungen die bestehende einmalige Sicherheitsprüfung.
Prüfungen sind an die aktuelle Anwendungsrevision gebunden und überprüfen die aktuelle Berechtigung des Prüfers erneut.

## Protokoll und Zustimmung

Die Erkennung erfolgt über `GET /.well-known/oauth-authorization-server`. Beginnen Sie mit `GET /oauth/authorize` und
`response_type=code`,
registrierter `client_id`, exakter `redirect_uri`, `scope`, nichtleerem unvorhersehbarem `state`, `code_challenge` sowie
`code_challenge_method=S256`. Fragmente, Platzhaltermuster und doppelte Parameter werden abgewiesen.
Nach lokaler Anmeldung zeigt der Browser genehmigte Anwendung, Datenschutzlink, genaues Ziel und angeforderte Daten an.
Die Zustimmung läuft nach fünf Minuten ab, ist an diese Browsersitzung gebunden und kann einmal beantwortet werden.
Ablehnung liefert
`error=access_denied`. Prüfen Sie im Rückruf sowohl `state` als auch `iss`, bevor Sie den Code akzeptieren.

Tauschen Sie den zwei Minuten gültigen Code mit Formularcodierung und ursprünglichem PKCE-Prüfwert bei
`POST /oauth/token` ein:

```sh
curl --request POST "$RENOP_URL/oauth/token" \
  --data-urlencode "grant_type=authorization_code" \
  --data-urlencode "client_id=$CLIENT_ID" \
  --data-urlencode "code=$CODE" \
  --data-urlencode "redirect_uri=$REDIRECT_URI" \
  --data-urlencode "code_verifier=$CODE_VERIFIER"
```

Vertrauliche Clients authentifizieren sich zusätzlich mit `client_secret_basic` oder `client_secret_post`, niemals
gleichzeitig.
Zugriffstoken gelten 15 Minuten. `GET /oauth/userinfo` akzeptiert ausschließlich ihren Bearer-Autorisierungsheader.
Der paarweise `sub` ist clientspezifisch. `profile` teilt nur Benutzername und Anzeigename; `email` teilt, sofern
vorhanden,
die bestätigte primäre E-Mail-Adresse. Rollen, Repository-Rechte, Anbieterautorisierungen und Zugangsdaten werden
niemals geteilt.
Dies ist ein OAuth-Autorisierungscode-Dienst, nicht OpenID Connect: keine ID-Token, impliziten oder Passwort-Flows und
keine Aktualisierungstoken.

## Widerruf und Grenzen

`POST /oauth/revoke` verwendet Formularcodierung, Token und dieselbe Client-Authentifizierung. Unbekannte oder
widerrufene
Token liefern ebenfalls Erfolg, ohne die Eigentümerschaft offenzulegen. Code-Wiederverwendung widerruft das dazu
ausgegebene Zugriffstoken.
Kontosicherheitsänderungen, aktive Sperren, Kontolöschung, Ablauf und Sperrung des Anwendungseigentümers verhindern den
Zugriff.
Deaktivierung oder Ausstellerwechsel machen alte Autorisierungen ungültig. Erneutes Aktivieren stellt sie nicht wieder
her.
Öffentliche Protokollendpunkte erlauben CORS ohne Browser-Anmeldedaten; die Browserverwaltung behält die
Instanz-Ursprungsrichtlinie.
Jedes Konto kann 32 Anwendungen registrieren, die Instanz insgesamt 2.048. Zustimmungen, Codes und Token besitzen
getrennte
Konto- und Gesamtgrenzen, Ablaufbereinigung und eine begrenzte Netzwerkzulassung. Zugangsdaten werden nicht
protokolliert.
