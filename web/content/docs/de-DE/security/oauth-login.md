---
title: Drittanbieteranmeldung
order: 7
category: Sicherheit
description: Microsoft, Google, GitLab, Cloudflare, Stack Exchange und eigene OAuth-Anbieter konfigurieren
---

# Drittanbieteranmeldung

## Anbieter konfigurieren

Öffnen Sie in den Administratoreinstellungen **Drittanbieteranmeldung**, um GitHub und weitere Anbieter einzurichten.
GitHub ist der eingebaute Eintrag mit fester ID `github`; aktivieren oder deaktivieren Sie ihn dort. Höchstens
12 weitere Clients haben eindeutige kleingeschriebene IDs mit maximal 32 Zeichen, beginnend mit einem Buchstaben
und bestehend aus Buchstaben, Ziffern, Unterstrichen oder Bindestrichen. Gespeicherte IDs identifizieren Bindungen
und sind nicht bearbeitbar. Jedes Konto unterstützt eine GitHub- und bis zu 12 weitere Anbieterbindungen.

GitHub behält `server.github_oauth` und `/api/auth/github/callback` zur Kompatibilität. Vorhandene Einstellungen
und Bindungen erscheinen automatisch in der einheitlichen Oberfläche. Client-ID ist auf 128 Byte, Geheimnis auf
512 Byte begrenzt; leeres Geheimnis bleibt nur bei derselben Client-ID erhalten. Benutzer- und
Organisationsautorisierung, verifizierte E-Mail und manuelle Avatar-Synchronisierung bleiben verfügbar.

Die folgenden Konfigurations- und Protokolldetails betreffen zusätzliche OAuth-Clients. GitHub behält seinen
bestehenden Autorisierungsablauf und Kompatibilitätsrückruf.

Registrieren Sie beim Anbieter eine Webanwendung mit exakt dem Rückruf
`https://renop.example/api/auth/oauth/<provider-id>/callback`. OAuth-Endpunkte und Rückrufe benötigen HTTPS,
ausgenommen HTTP-Loopback für Entwicklung. Neue Autorisierungen nutzen gespeicherte Einstellungen sofort;
Änderungen entwerten bereits laufende Autorisierungen.

| Vorlage         | Anwendungseinrichtung und Optionen                                                                                                                                                                                                                                                                                                                                            | E-Mail-Verarbeitung                                                                                                                           |
|-----------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| `microsoft`     | [Microsoft-Identitätsplattform](https://learn.microsoft.com/en-us/entra/identity-platform/v2-protocols-oidc); `tenant` ist `common`, `organizations`, `consumers` oder Entra-Mandanten-UUID. Zu unterstützten Kontotypen der App passend wählen. Standardbereiche: `openid profile email`.                                                                                    | [UserInfo](https://learn.microsoft.com/en-us/entra/identity-platform/userinfo) bestätigt keine E-Mail-Verifizierung; RenoP-Code erforderlich. |
| `google`        | [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect); Standardbereiche: `openid profile email`.                                                                                                                                                                                                                                      | Adresse gilt nur bei booleschem `email_verified: true` als verifiziert.                                                                       |
| `gitlab`        | [GitLab OpenID Connect](https://docs.gitlab.com/integration/openid_connect_provider/); `base_url` ist standardmäßig `https://gitlab.com`, kann eine eigene Instanz wählen. Standardbereiche: `openid profile email`.                                                                                                                                                          | Code erforderlich, wenn keine verifizierte Kontaktadresse geliefert wird.                                                                     |
| `cloudflare`    | [OAuth-Client erstellen](https://developers.cloudflare.com/fundamentals/oauth/create-an-oauth-client/) und [integrieren](https://developers.cloudflare.com/fundamentals/oauth/integrate-with-cloudflare/). `/oauth2/userinfo` liefert stabiles Subjekt `sub`. Private Clients sind auf Cloudflare-Kontomitglieder beschränkt; öffentliche verlangen Cloudflare-Domainprüfung. | Bei `user-details.read` wird verifizierte E-Mail automatisch abgerufen, sonst RenoP-Code erforderlich.                                        |
| `stackexchange` | [Stack-Apps-Anwendung](https://stackapps.com/help/api-authentication) registrieren, Zugangsdaten und API-Schlüssel setzen und `site` wählen, standardmäßig `stackoverflow`. RenoP verwendet [Autorisierungscode-Ablauf](https://api.stackexchange.com/docs/authentication) mit PKCE und Netzwerk-`account_id`.                                                                | Keine Kontaktadresse geliefert; RenoP-Code erforderlich.                                                                                      |
| `custom`        | Autorisierungs-, Token- und Benutzerinfo-URLs sowie JSON-Feldpfade konfigurieren. Für OpenID Connect Aussteller und JWKS ergänzen.                                                                                                                                                                                                                                            | Zugeordnete E-Mail nur mit zugeordnetem booleschem Verifizierungswert `true` vertrauen, sonst Code erforderlich.                              |

Microsoft unterstützt persönliche und Entra-ID-Konten entsprechend Mandant und Appregistrierung. Für Cloudflare
und Stack Exchange ist keine erfundene E-Mail-Feldzuordnung nötig. Wenn Benutzer registrieren müssen, aktivieren
Sie zuerst [E-Mail-Versand](../configuration/mail.md).

## Einrichtungsanleitungen für Anbieter

### GitHub

Öffnen Sie in GitHub **Settings** → **Developer settings** → **OAuth Apps** und wählen Sie **New OAuth App**
oder öffnen Sie Developer settings Ihrer Organisation.

Setzen Sie die Anwendungsparameter:

- **Application name**: Anzeigename, etwa `RenoP`.
- **Homepage URL**: Stamm-URL Ihrer Instanz, etwa `https://renop.example`.
- **Authorization callback URL**: Fester GitHub-Rückruf `https://renop.example/api/auth/github/callback`.
  GitHub nutzt diese feste Route statt eines dynamischen Anbieterunterpfads.

Registrieren Sie die App, erzeugen Sie ein **Client Secret** und notieren Sie **Client ID** und **Client Secret**.
Öffnen Sie in RenoP unter **Drittanbieteranmeldung** den eingebauten **GitHub**-Eintrag, tragen Sie die Zugangsdaten
ein und aktivieren Sie den Anbieter.

### Microsoft Entra ID

Melden Sie sich im Entra-Verwaltungszentrum oder Azure-Portal an. Öffnen Sie **Identity** → **Applications** → **App
registrations** und wählen Sie **New registration**.

Konfigurieren Sie die Registrierung:

- **Name**: Anwendungsname, etwa `RenoP`.
- **Supported account types**:
    - Für persönliche Microsoft-Konten und alle Organisationsverzeichnisse wählen Sie "Accounts in any organizational
      directory and personal Microsoft accounts" und setzen `tenant: common` in RenoP.
    - Für Arbeits- und Schulkonten verschiedener Organisationen wählen Sie "Accounts in any organizational directory"
      und setzen `tenant: organizations`.
    - Für nur persönliche Konten wählen Sie "Personal Microsoft accounts only" und setzen `tenant: consumers`.
    - Für nur einen Mandanten wählen Sie "Accounts in this organizational directory only" und setzen `tenant` auf
      dessen Directory- (tenant)-ID-GUID.
- **Redirect URI**: Plattform "Web" wählen und `https://renop.example/api/auth/oauth/microsoft/callback` eintragen.

Erstellen Sie unter **Certificates & secrets** ein Client-Geheimnis und kopieren Sie sofort dessen **Value**.
Prüfen Sie unter **API permissions** delegiertes `User.Read` und die Bereiche `openid`, `profile`, `email`.
Fügen Sie in RenoP einen Anbieter vom Typ `microsoft` mit Client-ID, Client-Geheimnis und Mandant hinzu.

### Google Cloud

Öffnen Sie die Google Cloud Console unter **APIs & Services** → **Credentials**.

Falls der **OAuth consent screen** noch nicht eingerichtet ist:

- Wählen Sie **External** oder für Google Workspace **Internal**, ergänzen Sie Appdetails und die Bereiche
  `openid`, `.../auth/userinfo.email` und `.../auth/userinfo.profile`.

Wählen Sie unter **Credentials** → **Create Credentials** → **OAuth client ID**:

- **Application type**: Webanwendung.
- **Authorized redirect URIs**: `https://renop.example/api/auth/oauth/google/callback` hinzufügen.

Speichern Sie und kopieren Sie **Client ID** und **Client Secret**. Fügen Sie in RenoP einen Anbieter vom Typ
`google` mit diesen Werten hinzu; Standardbereiche sind `openid profile email`.

### GitLab

Erstellen Sie in GitLab.com oder Ihrer eigenen GitLab-Instanz eine OAuth-Anwendung:

- Instanzweiter Zugriff: **Admin Area** → **Applications**.
- Benutzerprofil: **User Settings** → **Applications**.
- Gruppe: **Settings** → **Applications** der Gruppe.

Setzen Sie:

- **Name**: Anwendungsname.
- **Redirect URI**: `https://renop.example/api/auth/oauth/gitlab/callback`.
- **Confidential**: Aktiviert lassen.
- **Scopes**: `openid`, `profile`, `email` und `read_user` auswählen.

Speichern Sie **Application ID** als Client-ID und **Secret**. Fügen Sie in RenoP Typ `gitlab` hinzu. Für eine eigene
Instanz setzen Sie `base_url` auf deren Domain, etwa `https://gitlab.example.com`.

### Cloudflare

Öffnen Sie im Cloudflare-Dashboard **Manage Account** → **OAuth clients**.

Wählen Sie **Create client** und konfigurieren Sie Anwendung und Protokoll:

- **Client name**: Name, etwa `RenoP`.
- **Response type**: Token, ID Token und Code sind mehrfach auswählbar. **`Code` ist erforderlich**, weil RenoP
  Autorisierungscodes verwendet.
- **Grant type**: Authorization Code und Refresh Token sind mehrfach auswählbar. **`Authorization Code` ist
  erforderlich**.
- **Redirect URLs**: Vollständiger Rückruf, etwa `https://renop.example/api/auth/oauth/cloudflare/callback`.
  Ersetzen Sie bei Bedarf `cloudflare` durch Ihre eigene Anbieter-ID.
- **Client URL**, optional: RenoP-Startseite, etwa `https://renop.example`. Für spätere Umstellung auf einen
  öffentlichen Client mit DNS-TXT-Domainprüfung erforderlich; für ausschließlich kontointerne private Clients optional.
- **Token authentication method**: Eine der drei Methoden passend zu RenoP wählen:
    - **Client Secret POST**, Standard und empfohlen: Geheimnis im Token-Anfragekörper. RenoP verwendet standardmäßig
      `client_secret_post`.
    - **Client Secret Basic**: Geheimnis im HTTP-Basic-Authorization-Header. Setzen Sie in RenoP `client_secret_basic`.
      RenoP unterstützt außerdem automatische Aushandlung bei HTTP 401.
    - **PKCE**: Öffentlicher Client ohne Geheimnis. Setzen Sie Token-Anmeldung auf `none`; kein Client-Geheimnis nötig.
- **Post-logout redirect URLs**, optional: Ziel nach Abmeldung, etwa `https://renop.example`.
- **Allowed CORS origins**, optional: Erlaubte Cross-Origin-Ursprünge; können leer bleiben, weil RenoP den
  Token-Austausch serverseitig durchführt.

Wählen Sie **Continue** und konfigurieren Sie Berechtigungsbereiche:

- Mindestens eine nötige API-Berechtigung wie `User Details: Read` auswählen.
- **Scopes Configuration**: RenoP-Scopes leer lassen oder die in Cloudflare gewährten Bereiche eintragen.
  Leerzeichen und Kommas werden unterstützt, etwa `memberships.read, user-details.read, offline_access, openid`.
- **Email & Profile Synchronization**: Mit `user-details.read` ruft RenoP bei Anmeldung und Registrierung die
  Cloudflare-API `/client/v4/user` für verifizierte E-Mail und Benutzername auf und überspringt manuelle
  E-Mail-Prüfung. Ohne dieses Recht dient `sub` aus `/oauth2/userinfo` als Identität; E-Mail wird per RenoP-Code
  geprüft.

Speichern Sie den Client und kopieren Sie **Client ID** sowie das nur einmal angezeigte **Client Secret**.
Verwenden Sie das OAuth-Client-Geheimnis, kein Cloudflare-API-Token und keinen Global API Key. Fügen Sie in RenoP
Typ `cloudflare` mit Client-ID, gegebenenfalls Geheimnis und passender Token-Anmeldemethode hinzu,
standardmäßig `client_secret_post`. Führende und abschließende Leerzeichen werden automatisch entfernt.

### Stack Exchange

Registrieren Sie auf Stack Apps unter `https://stackapps.com/apps/oauth/register` eine Anwendung.

Tragen Sie ein:

- **Application Name**: Anwendungsname.
- **OAuth Domain**: RenoP-Host ohne Schema oder Port, etwa `renop.example`.
- **Enable Client Side Flow**: Deaktiviert lassen.

Senden Sie das Formular und notieren Sie **Client Id**, **Client Secret** und **Key**, den für API-Anfragen und
Kontingente benötigten API-Schlüssel. Fügen Sie in RenoP Typ `stackexchange` mit diesen drei Werten hinzu.
`site` ist standardmäßig `stackoverflow`.

### Eigene Anbieter

Für OpenID-Connect- oder OAuth-2.0-Server wie Keycloak, Authentik, Authelia, Casdoor oder Dex wählen Sie `custom`.

Konfigurieren Sie Endpunkte:

- **Authorize URL**: Autorisierungsweiterleitung.
- **Token URL**: Token-Austausch.
- **UserInfo URL**: Benutzerprofil-Endpunkt.
- **Issuer** und **JWKS URL**: Für OIDC-Signaturprüfung erforderlich.
- **Scopes**: Mit Leerzeichen getrennt; für OIDC einschließlich `openid profile email`.
- **Token Auth**: Nach Anbieter `client_secret_post` oder `client_secret_basic` wählen.

Konfigurieren Sie Feldzuordnungen:

- `subject`: Pfad zur eindeutigen stabilen Kennung, etwa `sub` oder `id`.
- `username` und `name`: Pfade zu Benutzernamen und Anzeigenamen.
- `email` und `email_verified`: Adresse und boolesches Verifizierungsmerkmal.

## Konfiguration und Zugangsdaten

Weitere Anbieter liegen unter `server.oauth_providers`. Das Beispiel hält Clients deaktiviert, bis ihre
Zugangsdaten ersetzt werden:

```yaml
server:
  oauth_providers:
    - id: microsoft
      type: microsoft
      name: Microsoft
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/microsoft/callback
      tenant: common
    - id: example
      type: custom
      name: Example Identity
      enabled: false
      client_id: ""
      client_secret: ""
      callback_url: https://renop.example/api/auth/oauth/example/callback
      authorize_url: https://identity.example/authorize
      token_url: https://identity.example/token
      userinfo_url: https://identity.example/userinfo
      scopes: ""
      token_auth: client_secret_post
      disable_pkce: false
      claims:
        subject: user.id
        username: user.username
        name: user.name
        email: user.email
        email_verified: user.email_verified
        avatar: user.picture
```

`name` erlaubt 80 UTF-8-Byte, `client_id` 512 Byte, Geheimnisse und API-Schlüssel 4096 Byte. `scopes` ist eine
leerzeichengetrennte Zeichenfolge mit höchstens 1024 Byte, Endpunkt-URLs erlauben 2048 Byte. Vorlagen liefern
offizielle Endpunkte und Zuordnungen; verwenden Sie für andere Strukturen `custom`.

Eigene `claims` wählen skalare Werte über punktgetrennte JSON-Pfade und numerische Array-Indizes, etwa `user.id`
oder `items.0.id`. Pfade erlauben 128 Zeichen. `subject` muss ein stabiler Anbieterbezeichner sein; Namen und
E-Mails sind keine Kontoidentität. Numerische Kennungen behalten ihre Genauigkeit. Optionale Profilfelder dürfen
fehlen. Eine Zeichenfolge wie `"true"` verifiziert keine E-Mail.

Eigene `token_auth` akzeptiert `client_secret_post`, `client_secret_basic` oder `none`. PKCE S256 ist standardmäßig
aktiv. `disable_pkce: true` ist nur für eigene Anbieter mit Client-Geheimnis erlaubt. Für OpenID Connect setzen
Sie `issuer`, `jwks_url` und `openid` in `scopes`; RenoP verlangt und prüft dann ein ID-Token. Reine OAuth-Clients
verwenden die authentifizierte Benutzerinfo-Antwort.

Bei eigenen reinen OAuth-Clients gehört der Subjektfeldpfad zur Identitätsgrenze. Änderung erfordert erneute
Kontobindung. Haben Sie einen solchen Client ab Commit `26a1c1a` aktiviert, verbinden Sie ihn nach diesem
Isolationsupdate erneut. OIDC verwendet weiterhin das geprüfte ID-Token-Subjekt. Cloudflare verwendet `sub` als
Identität; seine Vorlage bietet weder Fotoimport noch E-Mail-Importaktion im Profil. Ermöglicht `user-details.read`
einen erfolgreichen Abruf verifizierter E-Mail, kann Registrierung diese ohne RenoP-Code verwenden. Andernfalls
braucht sie manuelle Kontodetails und einen RenoP-E-Mail-Code.

Lesen zeigt `client_secret_configured` und `api_key_configured` mit leeren Geheimnissen. Leeres Schreiben erhält
Zugangsdaten nur für dieselbe ID, Anbieterart, Client-ID und Token-URL. `clear_client_secret` und `clear_api_key`
entfernen sie ausdrücklich. Client- oder Endpunktänderung erfordert erneute Geheimniseingabe. Entfernen eines
Anbieters verhindert neue Autorisierungen, erhält aber Bindungen, damit Benutzer sie trennen können.

## Registrierung und Kontoverwaltung

Anmeldung einer ungebundenen Identität beginnt [Kontoregistrierung](./registration.md). Konto und Sitzung entstehen
erst nach Bestätigung und Passwortsetzung. Die zehnminütige Bestätigungsfrist, Anbieterabkühlung, IP-Kontingente,
Empfängerrichtlinie, lokale Namen-/Spitznamengrenzen und Avatar-Kontingente gelten für alle Anbieter. Bestehende
Konten werden niemals anhand gleicher E-Mail gewählt oder zusammengeführt.

Die offene Antwort enthält `provider`, `provider_name`, `email_required`, `mail_enabled` und `avatar_available`.
Bei `email_required` muss der Benutzer eine Adresse eingeben und verifizieren, auch wenn der Anbieter eine
ungeprüfte vorgeschlagen hat. Senden Sie `provider` und `email` an den Registrierungscode-Endpunkt. Erhalten Sie
bei Endbestätigung dieselbe Anbieter-ID und ergänzen Sie `code`. Codeersatz verlängert weder ursprüngliche Frist
noch setzt er Fehlversuche zurück. Ohne E-Mail kann ein Anbieter mit erforderlicher E-Mail-Prüfung Registrierung
nicht abschließen.

Eine verifizierte Anbieteradresse bleibt während Bestätigung fest und benötigt keinen Code. Import von
Benutzername, Spitzname und Avatar ist optional. Fehlende oder zu große Fotos verhindern Registrierung nicht.
Namen müssen Instanzgrenzen einhalten; doppelte Benutzernamen erfordern manuelle Ersetzung.

Im Profileditor verbinden oder aktualisieren Sie einen Anbieter, importieren sein Foto, verwenden dessen aktuelle
verifizierte E-Mail oder trennen ihn. E-Mail-Verifizierung braucht frische Anbieterautorisierung und verändert
die Anmeldebindung nicht. Anbieter ohne Verifizierungsmerkmal zeigen diese Aktion nicht. Fotoimport erfordert
Bindung der gewählten Identität an das aktuelle Konto. Vor Trennen erhält der Server eine weitere primäre
Anmeldemethode. [Zwei-Schritt-Verifizierung](./two-step-verification.md), Sperren und dauerhafte Kontoschließung
gelten auch bei Anbieteranmeldung.

## API

| Methode | Pfad                                 | Vertrag                                                                                   |
|---------|--------------------------------------|-------------------------------------------------------------------------------------------|
| GET     | `/api/auth/oauth/providers`          | Öffentliche Liste konfigurierter Anbieter-IDs und Namen                                   |
| GET     | `/api/auth/oauth/:provider/start`    | `intent=login`, `register`, `link`, `email` oder `avatar`; optionales lokales `return_to` |
| GET     | `/api/auth/oauth/:provider/callback` | Einmaliger Autorisierungscode und browsergebundener State                                 |
| GET     | `/api/auth/profile/oauth`            | Private Verbindungszustände, Anmeldename, Autorisierungszeit und erlaubte Aktionen        |
| DELETE  | `/api/auth/profile/oauth/:provider`  | Trennen; `204` oder `409` mit `oauth_last_login_method`                                   |
| GET     | `/api/settings/oauth-providers`      | Administratoransicht mit `providers` und `presets`, ohne Geheimnisse                      |
| PUT     | `/api/settings/oauth-providers`      | Binäres protobuf `OAuthSettings`: `providers`, `replace_providers: true`; 128 KiB         |

Profilaktionen benötigen die aktuelle Browsersitzung. Rückrufe setzen einen stabilen Ergebnismarker in `oauth`
und die ID in `provider`; die SPA übersetzt und entfernt beide. Fehler zeigen niemals rohe Anbieterantworten.
Sitzungen nennen die Methode `oauth:<provider-id>`, gegebenenfalls mit `+totp` oder `+passkey`.

## GitLab-Maven-Autorisierung

Eine GitLab.com-Autorisierung der letzten Stunde kann eine neue Domain `io.gitlab.<namespace>` automatisch
verifizieren. RenoP akzeptiert den eigenen Namensraum und oberste Gruppen aus GitLabs Gruppeneigentümeraussage.
Öffentliche Gruppenmitgliedschaft, Untergruppeneigentum und eigene GitLab-Instanzen autorisieren keinen
übergeordneten oder GitLab.com-Namensraum. Aktualisieren Sie die Verbindung für einen neuen Nachweis. Je Identität
bleiben höchstens 1001 Namensräume erhalten. Öffentliche Bio-/Beschreibungsprüfung bleibt verfügbar.

## Sicherheit und Betrieb

OAuth-Rückrufe verwenden ein zehnminütiges HttpOnly-Cookie, einmaligen Serverzustand und PKCE. Höchstens 2048
externe Autorisierungszustände werden gespeichert. Konfigurationsänderungen entwerten offene Rückrufe und
Registrierungen. OIDC prüft Signatur, Aussteller, Empfänger, Subjekt, Nonce, Zeitgrenzen und gegebenenfalls
Token-Hash; unterstützt werden RS256 und ES256. Anbieterantworten sind auf 1 MiB begrenzt, Anfragen haben begrenzte
Zeitlimits. Der konfigurierte ausgehende Proxy gilt.

RenoP bindet ein stabiles Subjekt an Anbieterart, Client, Endpunkte und geprüften Aussteller. Änderung dieser
Identitätsgrenze überträgt keine bestehenden Bindungen. Zugriff- und Aktualisierungstokens für Browseranmeldung
werden mit privatem `mfa_encryption_key` sitzungsspezifisch verschlüsselt und mit der Sitzung gelöscht. Sie
erscheinen nie in öffentlichen Sitzungen, API-Antworten oder Protokollen. Erhalten Sie den Schlüssel bei
Neustarts. Geschützte Registrierungsavatare behalten ihr temporäres verschlüsseltes Token bis Bestätigung oder Ablauf.

Stilllegung gibt sämtliche Drittanbieterbindungen atomar frei. Ein anderes aktives Konto darf die Identität
binden, während der alte Benutzername dauerhaft reserviert bleibt, E-Mail 14 Tage und Aktivitäten 30 Tage
aufbewahrt werden. Verspätete Rückrufe oder Aktualisierung können stillgelegte Bindungen nicht neu erstellen.

Anbieteridentität und alle erfassten Kontaktadressen müssen gemeinsam verfügbar sein, bevor eine Bindung
bestätigt wird. Freigegebene Identität umgeht nicht fremdes reserviertes E-Mail-Eigentum. Siehe
[Anmelde-E-Mail-Aliasse](./email-verification.md) für Verifizierung, Entfernung und Aufbewahrung.

## Anbieterabmeldung und Widerruf

Widerruf bei Abmeldung ist für GitHub-App-Tokens, Google, GitLab einschließlich eigener Instanz, Cloudflare und
Stack Exchange eingebaut. Bei eigenen Clients oder Microsoft setzen Sie `revocation_url` nur, wenn der Dienst
einen RFC-7009-Endpunkt veröffentlicht. Kein Endpunkt wird erraten, keine anbieterweite Administratorabmeldung
verwendet. Einige Anbieter widerrufen die gesamte Autorisierung auch bei einem einzelnen Token. Vor Einführung
der Tokenspeicherung erstellte Sitzungen müssen sich für widerrufbare Autorisierung erneut anmelden.

Optionales `logout_url` unterstützt ausdrücklich kompatible Server-zu-Server-POST-/Bearer-Abmeldung, keine
Browser-End-Session-URL. Lokale Sitzungen werden vor Anbieteranfragen widerrufen. Abmeldefehler überspringen
Token-Widerrufsversuche nicht. `perms` ist ein begrenztes anbieterspezifisches JSON-Objekt, kein Ersatz für `scopes`
und keine Zusicherung der Anbieterunterstützung. `reuse_authorization` fordert stille OIDC-Anmeldung und erlaubt
eine frische interaktive Wiederholung; Anbieter entscheiden weiter über erforderliche Zustimmung.

Öffentliche Anbietererkennung und privater Verbindungsstatus verwenden binäres protobuf. Einheitliche
Einstellungen nutzen `OAuthSettings`; Schreiben benötigt `replace_providers: true`. Siehe
[Anmeldungs-API](../api/authentication.md) für signierte Rückrufformate.
