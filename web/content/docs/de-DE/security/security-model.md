---
title: Sicherheit und Berechtigungen
order: 1
category: Sicherheit
description: Authentifizierungsgrenzen, Repository-Berechtigungen, Paketteams und mehrschichtiger Schutz
---

# Sicherheit und Berechtigungen

RenoP autorisiert jede Anfrage anhand von Zugangsdatenart, API-Token-Funktion, Kontorolle, Repository-Sichtbarkeit
und dem Team des Zielpakets oder der Zieldomäne. Kein Zugangsmittel behält Rechte, nachdem das zugehörige Konto sie
verliert.

## Konto- und Systemrollen

| Rolle oder Berechtigung                | Wirkung                                                                                                |
|:---------------------------------------|:-------------------------------------------------------------------------------------------------------|
| Anonym                                 | `PUBLIC`-Inhalte und genau bekannte Pfade in `HIDDEN`-Repositories lesen                               |
| `base`                                 | Authentifiziertes Konto ohne implizite Schreibrechte auf Repositories                                  |
| `canview:{repo}` / `canview:*`         | Das genannte oder alle Repositories lesen, einschließlich privater Inhalte                             |
| `canmoderate:{repo}` / `canmoderate:*` | Ausstehende Inhalte im genannten oder allen Repositories prüfen und entscheiden                        |
| `canupdate:{repo}` / `canupdate:*`     | Im genannten oder allen Repositories veröffentlichen, vorbehaltlich Paket- und Domänenregeln           |
| `showing`                              | Frühere Kompatibilitätsberechtigung zur Anzeige verborgener Repositories im Browserkatalog             |
| `allview` / `proview`                  | Frühere globale Aliase für private Lesezugriffe                                                        |
| `manager` / `admin`                    | Systemsuperadministrator für Benutzer, Repositories, Einstellungen, Audit, Updates und alle Paketteams |

Systemadministratorrechte gelten global. Paketteamstufen L0–L4 sind davon getrennt und bleiben die normale
Grundlage für Zusammenarbeit an Paketen und Domänen. Administratoraktionen werden protokolliert und erstellen
nicht unbemerkt angezeigte Teammitglieder. Moderatorrechte erlauben den Einblick in private Prüfungen,
gewähren aber keine Veröffentlichung, Benutzerverwaltung, Repository-Konfiguration oder Systemeinstellungen.

Administratoren und Moderatoren können nicht gesperrt werden, solange sie diese Rollen besitzen.
Entziehen Sie vor einer Kontosperre alle Administrator- und Moderatorrechte. Ein gesperrtes Konto muss vor
Vergabe dieser Rollen entsperrt werden. Die Datenbank prüft beide Vorgänge innerhalb der Kontotransaktion,
einschließlich Berechtigungsänderungen und Umbenennungen. Konflikte liefern `409` mit `ACCOUNT_BAN_PROTECTED`;
abgewiesene Sperren lassen bestehende Sitzungen unverändert.

## Konto- und IP-Sperren

Systemadministratoren können Konten auf der Benutzerseite mit Grund, optionalem Ablauf und **Auch aufgezeichnete
Anmelde-IPs sperren** sperren. Der Server ermittelt höchstens 64 normalisierte Adressen aus aufbewahrten Sitzungen,
den 64 zuletzt aktiven Datensätzen, und den letzten 256 erfolgreichen Anmeldungen der vergangenen 30 Tage.
Bereits von einer aktiven IP-Sperre betroffene Adressen werden ebenfalls beibehalten.
Beliebige vom Browser gelieferte Adressen werden nicht angenommen. Fehlt eine verwendbare Adresse, scheitert
der gesamte Vorgang mit `409 ACCOUNT_BAN_IP_UNKNOWN`; deaktivieren Sie die Option für eine reine Kontosperre.

IP-Einschränkungen, Kontosperre und Sitzungswiderruf werden gemeinsam übernommen. Einschränkungen überstehen
Neustarts und Kontoumbenennungen und laufen mit der Kontosperre ab. Der Start erhält Stilllegungsmarkierungen
von Konten, ohne Zugangsdaten oder Mitgliedschaften neu anzulegen. Das Abwählen der Option entfernt die
IP-Einschränkungen dieses Kontos, erhält aber die Kontosperre; Entsperren entfernt beides.
Eine Adresse bleibt blockiert, solange eine aktive Sperre eines anderen Kontos sie noch abdeckt.
Ein bei der Bearbeitung ausgelassenes `ban_ip` erhält die aktuellen aktiven IP-Einschränkungen.

Eine blockierte Adresse erhält bei HTTP-Anfragen `403` mit `IP_BANNED`, einschließlich Anmeldung, Registrierung,
authentifizierten Anfragen und öffentlichen Downloads. Andere Benutzer derselben Adresse sind ebenfalls betroffen.
Weitergeleitete Clientadressen werden nur von konfigurierten vertrauenswürdigen Proxys angenommen.
Die Administratorstatusantwort zeigt eine Anzahl, nicht gespeicherte Adressen. Sämtliche Sperrendpunkte
verlangen Systemadministratorrechte und liefern private, nicht cachebare Metadaten.
API-Tokens benötigen zusätzlich den Scope `admin:users`.

| Methode | Pfad                    | Anfrage oder Ergebnis                                   |
|---------|-------------------------|---------------------------------------------------------|
| GET     | `/api/tokens/:name/ban` | `{ban,ip_count,protected_role}`                         |
| PUT     | `/api/tokens/:name/ban` | `{reason,expires_at,ban_ip}`; Ablaufzeit darf null sein |
| DELETE  | `/api/tokens/:name/ban` | Kontosperre und ihre IP-Einschränkungen aufheben; `204` |

## Repository- und Teamebenen

- **Repository-Sichtbarkeit** steuert Auffindbarkeit und grundlegenden Lesezugriff: `PUBLIC`,
  berechtigungsabhängige Anzeige für `HIDDEN` oder autorisiertes `PRIVATE`.
- **Repository-Berechtigungen** gewähren breite Lese- und Schreibmöglichkeiten, erstellen aber weder
  ein npm-/Cargo-/Docker-Paket noch verifizieren sie automatisch eine Maven-Domäne.
- **npm-/Cargo-/Docker-Teams** verwenden L0 zum Lesen, L1 zum Veröffentlichen, L2 für Lebenszyklus und Metadaten,
  L3 für Mitgliederverwaltung und L4 für Eigentümerschaft.
- **Maven-Teams** gehören zu einer verifizierten globalen Domäne und gelten in jedem Maven-Repository.
- **Private Docker-Images** haben kein implizites öffentliches L0; Blob-Zugriff ist auf lesbare Images beschränkt.
- **Private npm-Pakete** benötigen einen Scope sowie ausdrückliche Paketmitgliedschaft oder Administratorrechte.

## Transport von Zugangsdaten

- **Browsersitzung**: HttpOnly-Cookie `renop_session`, erforderlich für private Kontosicherheit und Tokenverwaltung.
- **Basic**: Benutzername mit API-Token, ausschließlich für Standardpaketprotokolle; Kontopasswörter werden abgelehnt.
- **Bearer-API-Token**: Funktionsscopes und genaue Zielrichtlinien für API- und Paketautomatisierung.
- **Docker Bearer**: Kurzlebiges Registry-Token, dessen Aktionen durch Quellzugangsdaten und Image eingeschränkt sind.

`Authorization: Session`, Sitzungsgeheimnisse in URLs und Zugangsdaten in Abfrageparametern werden abgewiesen.
API-Token-Scopes und Ziele werden stets mit den aktuellen Kontoberechtigungen geschnitten.

Ein `403` bei der Sitzungswiederherstellung meldet den Browser nicht ab: Eine IP- oder Berechtigungsbeschränkung
kann eine ansonsten gültige Sitzung betreffen. Bei `401` ist eine erneute Anmeldung erforderlich.

## Mehrschichtiger Schutz

Cookie-authentifizierte Änderungen weisen fremde oder fehlerhafte Browser-Origins mit `403` und
`X-Renop-Error-Code: REQUEST_ORIGIN_DENIED` ab. Anfragen derselben Origin und ausdrücklich konfigurierte CORS-Origins
bleiben zulässig. Anfragen mit ausdrücklichen Authorization-Zugangsdaten hängen nicht von Cookie-Origin-Prüfungen ab.
Passkey-Authentifizierung prüft Browser-Origins ebenfalls gegen die Instanzkonfiguration und ignoriert
weitergeleitete Hosts von nicht vertrauenswürdigen Proxys. Konfigurieren Sie bei einem getrennten Frontend
den öffentlichen UI-Origin und vertrauenswürdige Proxy-Netze ausdrücklich.

- Passwörter und Wiederherstellungscodes verwenden gesalzene Einwegprüfung; API-Token-Klartext wird niemals gespeichert.
- Sitzungen laufen nach Inaktivität ab und sind pro Gerät widerrufbar. Wiederherstellung widerruft atomar alle
  bestehenden Sitzungen.
- Ratenlimits, fortschreitende IP-Sperren, Grenzen aktiver Anfragen und Proxy-Prüfung schützen Netzwerkgrenzen.
- Uploads, Archivextraktion, Spiegel und Updatepakete verwenden begrenztes Streaming, Pfadprüfung, Hashes und
  temporären Speicher. Javadoc und Cargodoc laufen in isolierten Ansichten.
- Audit und dauerhafte Nachrichten dokumentieren sicherheitsrelevante Ergebnisse, ohne ausführende Identitäten
  offenzulegen, wenn die Produktrichtlinie neutrale Benachrichtigungen verlangt.

Repository-GET/HEAD-Anfragen einschließlich Metadaten, Range-Anfragen und Spiegelzugriffen teilen ein Limit
von 20 Anfragen pro Sekunde mit einem Burst von 240 pro Clientnetz. Authentifizierung nimmt Downloads nicht aus.
IPv4-gemappte Adressen werden normalisiert; IPv6-Privacy-Adressen teilen ein /64-Budget.
Ablehnungen liefern `429`, `Retry-After` und `Cache-Control: no-store`; Docker verwendet `TOOMANYREQUESTS`.

## Profilprivatsphäre

Kontoinhaber können **Privates Profil** in ihren Profileinstellungen aktivieren. Dann dürfen nur Eigentümer,
Systemadministratoren und Moderatoren eines beliebigen Repositorys (`canmoderate:<repository>` oder `canmoderate:*`)
Profil, Avatar und Profilmitgliedschaften lesen. Private Konten erscheinen nicht in Einladungsvorschlägen anderer
Benutzer; Einladungen an ihren vollständigen Benutzernamen funktionieren weiterhin.
Avatare prüfen aktuelle Sichtbarkeit auch bei unverändertem Inhaltshash erneut.

Der nur dem Eigentümer erlaubte Endpunkt `PUT /api/auth/profile/privacy` akzeptiert
`{"user_id":"<immutable account ID>","private":true}` und verlangt das aktuelle Browsersitzungs-Cookie.
Er liefert das aktualisierte eigene Profil zurück. Profilantworten zeigen den booleschen Wert `private`
nur Betrachtern, die zum Lesen dieses Profils berechtigt sind.
