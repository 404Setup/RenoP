---
title: E-Mail-Versand
order: 6
category: Konfiguration
description: E-Mail-Anbieter, dauerhafte Zustellung, Kontingente, Abrechnung, Vorlagen und Administrator-APIs
---

# E-Mail-Versand

Konfigurieren Sie E-Mail unter **Einstellungen → Dienst**. Fügen Sie ein Sendekonto hinzu, wählen Sie eine
Anbietervoreinstellung,
tragen Sie die Zugangsdaten ein und speichern Sie.
Aktivieren Sie E-Mail nach dem Festlegen der öffentlichen HTTPS-URL. Änderungen gelten ohne Neustart für nachfolgende
Warteschlangenoperationen.

## Konfiguration

```yaml
mail:
  enabled: false
  public_url: https://packages.example.com
  site_name: RenoP
  template_style: card
  delay: {value: 5, unit: second}
  manual_rate: {limit: 1, interval: {value: 2, unit: minute}}
  account_rate: {limit: 50, interval: {value: 1, unit: minute}}
  calibration: {value: 5, unit: minute}
  list_mode: blacklist
  use_disposable_blacklist: false
  addresses: []
  accounts:
    - id: primary
      name: Main mailbox
      enabled: true
      provider: smtp
      preset: smtp-custom
      scenes: ["*"]
      from: noreply@example.com
      from_name: RenoP
      smtp_host: smtp.example.com
      smtp_port: 587
      smtp_security: starttls
      username: noreply@example.com
      password: ""
      quota: {limit: 0, period: month}
      force_send: false
      overage: {limit: -1, period: month}
      balance_micros: null
      fetch_balance: false
      pricing:
        currency: USD
        rounding: proportional
        tiers:
          - {up_to: 0, amount_micros: 100000, batch_size: 1000}
```

Ein aktiviertes Konto übernimmt alle Szenarien. Bei mehreren aktivierten Konten haben ausdrückliche Szenariozuweisungen
Vorrang vor
dem einzigen `*`-Rückfallkonto.
Zwei aktivierte Konten können dasselbe Szenario nicht beanspruchen. Ein nicht zugewiesenes Szenario hat keinen Absender;
RenoP wählt
nicht stillschweigend ein anderes Konto.
Jedes Konto hat eine stabile `id`; Änderungen des Anzeigenamens erhalten die Zähler. Beim Entfernen eines Kontos werden
seine noch
nicht versendeten Nachrichten abgebrochen, sobald der Worker sie als Nächstes verarbeitet.
Das Deaktivieren von E-Mail oder eines Kontos pausiert den Versand. Vorhandene Nachrichten behalten ihre
Ablaufzeitpunkte.

`delay` akzeptiert Sekunden, Minuten oder Stunden; null entfernt die Verzögerung, ohne den seriellen Versand aufzuheben.
`manual_rate` teilt das konfigurierte Kontingent szenarioübergreifend je IP, IPv6-/64-Netz, unveränderlichem Konto und
Empfänger,
einschließlich Test-E-Mails. Das Intervall akzeptiert Minuten, Stunden oder Tage. Empfängerschlüssel sind
schlüsselgebundene Hashes;
Kontingentabbuchungen werden atomar mit der eingereihten Nachricht festgeschrieben und bei Fehlern zurückgerollt.
`account_rate` umfasst manuelle und automatische Versuche je Sendekonto; das Intervall akzeptiert auch Sekunden.
Beide Ratenbegrenzungen und ihre Intervallwerte müssen positiv sein. Standardmäßig sind eine manuelle Anfrage je zwei
Minuten und 50
Versuche je Konto und Minute erlaubt.

`list_mode` ist `blacklist` oder `whitelist`. Die Richtlinie wird vor dem Einreihen und unmittelbar vor dem Versand
geprüft.
Internationalisierte Domains verwenden dieselben Regeln für Unicode- und Punycode-Schreibweisen; ein abschließender
Domainpunkt wird ignoriert.

| Regel                      | Übereinstimmung                                                       |
|----------------------------|-----------------------------------------------------------------------|
| `person@example.com`       | Diese vollständige Postfachadresse                                    |
| `@example.com`             | Diese exakte Anbieterdomain, ohne Subdomains                          |
| `.com` oder `.example.com` | Das vollständige DNS-Suffix einschließlich Basisdomain und Subdomains |

Setzen Sie `use_disposable_blacklist: true`, um Sperrlistenregeln durch die eingebaute Liste temporärer E-Mail-Anbieter
zu ergänzen.
Dies ist standardmäßig deaktiviert und wird im Erlaubnislistenmodus ignoriert. Der gebündelte Stand kombiniert 75.627
Domains
von [disposable/disposable-email-domains](https://github.com/disposable/disposable-email-domains)
und [disposable-email-domains/disposable-email-domains](https://github.com/disposable-email-domains/disposable-email-domains),
ohne Länder- oder Eigentümereinschränkungen. Aufgeführte Domains und ihre Subdomains werden gesperrt; Abfragen
kontaktieren keinen
externen Dienst.

Die Liste ist ein Veröffentlichungsstand, kein vollständiges Verzeichnis aller neu entstandenen Anbieter. Eigene Regeln
können sie
ergänzen. Builds erzeugen automatisch das ignorierte `internal/mail/data/` anhand der in
`scripts/update-disposable-domains.ps1` festgelegten Revisionen und Prüfsummen; geprüfte lokale Daten werden offline
wiederverwendet.
Quelllizenzen liegen im erzeugten Verzeichnis `licenses/`.

## Anbieter und Endpunkte

| Anbieter                  | Voreinstellungen und Zugangsdaten                                                                                       | Externe Funktionen                                                 |
|---------------------------|-------------------------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------|
| SMTP                      | Unverschlüsseltes SMTP, implizites SSL/TLS oder erforderliches STARTTLS; Benutzername/Passwort oder unterstütztes OAuth | Lokale Schätzungen; SMTP-Annahmeantwort                            |
| Cloudflare Email          | Konto-ID und API-Token; globaler REST-Endpunkt                                                                          | Anfängliches Zustellungs-, Ablehnungs- oder Warteschlangenergebnis |
| Microsoft Graph           | Outlook.com und Microsoft 365/Entra; globale, US-Regierungs-L4/L5- und China-Endpunkte                                  | Status im Ordner „Gesendete Elemente“                              |
| Amazon SES                | Regionale IPv4-, Dual-Stack- und verfügbare FIPS-Endpunkte; Zugriffsschlüssel, Geheimnis, optionaler Sitzungstoken      | Sendekontingent und Nachrichteninformationen                       |
| Twilio SendGrid           | Globale und EU-Endpunkte; API-Schlüssel                                                                                 | Credits und Email-Activity-Status                                  |
| Google Gmail              | Gmail und Workspace; delegierte OAuth-Zugangsdaten                                                                      | Status des Sent-Labels                                             |
| Alibaba Cloud Direct Mail | Hangzhou, Singapur, Virginia, Frankfurt; öffentliche und VPC-Endpunkte; Zugriffsschlüssel und Geheimnis                 | Freikontingent, Kontoguthaben, nicht zuordenbare Zustellstatistik  |
| Tencent Cloud SES         | Chinesische und internationale API-/Abrechnungsendpunkte; Zugriffsschlüssel und Geheimnis                               | Kontoguthaben und empfängerbezogener Zustellungsstatus             |
| Feishu / Lark Mail        | Feishu- und Lark-Endpunkte; delegierte Benutzer-OAuth-Zugangsdaten                                                      | Empfängerbezogener Zustellungsstatus                               |

Der [SES-Endpunktkatalog](https://docs.aws.amazon.com/general/latest/gr/ses.html)
und der [Direct-Mail-Endpunktkatalog](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint) legen
die
regionale Verfügbarkeit fest.
Direct-Mail-VPC-Endpunkte erfordern eine Verbindung innerhalb der entsprechenden Region. Stillgelegte Sydney-Endpunkte
sind
nicht enthalten.
SMTP-Voreinstellungen umfassen Gmail, Outlook.com, Microsoft 365, QQ, NetEase 163/126, Cloudflare, SendGrid, SES, Direct
Mail,
Tencent und Feishu.
Endpunkt- und Preisfelder bleiben bearbeitbar. Ein Wechsel der Voreinstellung lädt ihre Endpunkt- und Preisvorgaben; ein
Anbieterwechsel
verwendet nicht die gespeicherten Zugangsdaten eines anderen Anbieters.

Manuelle Kontingent- und Mehrverbrauchsgrenzen bleiben konfiguriert. Eine Währungsänderung durch die Voreinstellung
löscht das manuelle
Guthaben, statt dessen Einheiten neu zu interpretieren.

## Zugangsdaten und Berechtigungen

Siehe [E-Mail-API-Berechtigungen](mail-api-permissions.md) für exakte Scopes, IAM-/CAM-/RAM-Aktionen, Token-Einrichtung,
Anbietervoraussetzungen und geprüfte Anfrageverträge.
Tencent-API-Konten benötigen normalerweise eine freigegebene Vorlage unter `tencent_template_id`; eigene `Simple`
-Inhalte
sind eine historische, eingeschränkte Funktion.

SMTP `smtp_security` ist `plain`, `tls` oder `starttls`; `smtp_port` ist standardmäßig 465 für implizites TLS und
ansonsten 587.
TLS prüft Zertifikat und Servernamen. Bei ausgewähltem STARTTLS ist die TLS-Aufrüstung erforderlich. Unverschlüsseltes
SMTP muss
ausdrücklich ausgewählt werden.
Verwenden Sie ein Anwendungspasswort, wenn der Postfachanbieter es verlangt. OAuth-SMTP unterstützt Gmail- und
Microsoft-Refresh-
Zugangsdaten; reine Access-Token-Konfigurationen benötigen eine Erneuerung durch den Administrator.

Delegierte Graph-Konten verwenden `client_id`, optional `client_secret` und `refresh_token`; persönliche Konten können
den
Mandanten `common` verwenden.
Anwendungszugriff verwendet eine Entra-Mandanten-ID und Client-Zugangsdaten. Setzen Sie `mailbox` dafür auf Benutzer-ID
oder
E-Mail-Adresse; delegierter Zugriff kann `me` verwenden.
Erteilen Sie `Mail.Send` für den Versand und die erforderliche Berechtigung `Mail.Read` für Abfragen gesendeter
Nachrichten;
Anwendungsberechtigungen benötigen Administratorzustimmung.
Siehe [Graph sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail)
und [nationale Cloud-Bereitstellungen](https://learn.microsoft.com/en-us/graph/deployments).

Gmail benötigt delegierten Versand und Zugriff auf Nachrichtenmetadaten. Feishu/Lark benötigt einen
Benutzer-Access-Token mit
Sende- und Leseberechtigungen für Nachrichten.
RenoP erneuert unterstützte OAuth-Token seriell und speichert rotierte Refresh-Token vor dem Versand.
API-spezifische Felder sind `api_key`, `api_secret`, optional `session_token`, `account_id`, `region`, `endpoint` und
optional
`billing_endpoint`.
Der konfigurierte Absender muss beim Anbieter autorisiert sein. Konto- und Postfach-IDs sind nicht mit API-Schlüsseln
austauschbar.

## Kontingente und Abrechnung

`quota.limit` ist das lokale Sendekontingent: negativ bedeutet unbegrenzt, null oder fehlend bedeutet automatische
Ermittlung und ein
positiver Wert wählt ein manuelles Kontingent.
Ist kein externes Kontingent verfügbar, startet der automatische Modus ohne Kontingentgrenze. Eine fehlgeschlagene
Kalibrierung
behält zuvor bekannte Grenzen bei, statt neue Credits zu gewähren.
Manuelle Kontingentzeiträume sind UTC-Kalenderstunden, -tage, -wochen ab Montag oder -monate. Die Nutzung wird für alle
vier
Zeiträume unabhängig erhalten.

Aktivieren Sie `force_send`, um nach Ausschöpfen des regulären Kontingents das Mehrverbrauchskontingent zu nutzen.
`overage.limit` ist negativ für unbegrenzten Mehrverbrauch und null für dessen Verbot; der Zeitraum akzeptiert ebenfalls
`hour`,
`day`, `week` oder `month`.
Harte Anbietergrenzen gelten weiterhin. SES-Sendegrenzen sind technische Grenzen und lassen sich nicht durch Bezahlung
von Mehrverbrauch umgehen.
Fehlen Kontingent-APIs, tragen Sie das in Ihrem gekauften Tarif enthaltene Kontingent manuell ein.

`pricing.tiers` enthält aufsteigende kumulative `up_to`-Grenzen. Nur die letzte Grenze darf null sein und bedeutet dann
unbegrenztes
Volumen.
Jede Stufe berechnet `amount_micros` für `batch_size` Nachrichten. Verwenden Sie eine Stapelgröße von eins für
Einzelpreise.
`rounding: proportional` verteilt den Stapelpreis anteilig; `batch` berechnet einen vollständigen Stapel bei Nutzung
seiner ersten Nachricht.
Preise und Guthaben verwenden Millionstel der dreibuchstabigen `currency`: 1000000 bedeutet eine Währungseinheit. Die
Oberfläche
zeigt gewöhnliche Währungsbeträge an.

Die Voreinstellungen stammen vom
2026-09-08: [Cloudflare](https://developers.cloudflare.com/email-service/platform/pricing/) verwendet USD
0,35 je 1000 Mehrverbrauchsnachrichten; [SES](https://aws.amazon.com/ses/pricing/) verwendet USD 0,10 je 1000 ausgehende
Nachrichten.
[SendGrids veröffentlichte Tarife](https://sendgrid.com/content/dam/sendgrid/global/en/other/sendgrid-pricing/twi121--sendgrid-pricing-pdf-st1.pdf)
bieten bearbeitbare Mehrverbrauchsvorgaben für Essentials 50K und Pro 100K; EU-Versand benötigt einen geeigneten Tarif.
[Direct Mail](https://www.alibabacloud.com/help/en/direct-mail/billing-methods) verwendet USD 0,29 je
1000 Nachrichten; [Tencent China](https://cloud.tencent.com/document/product/1288/47930) verwendet CNY 0,0019 je
Nachricht
und [Tencent international](https://www-sg.tencentcloud.com/document/product/1084/39335) USD 0,00028 je Nachricht.
Die Graph-, Gmail- und Feishu/Lark-Vorgaben schätzen marginalen Mehrverbrauch mit null; ihre Tarifgrenzen gelten
weiterhin.
Diese Schätzungen schließen Abonnements, Steuern, Anhangsdaten und optionale Anbieterdienste aus. Passen Sie das
bearbeitbare Modell
an Ihren tatsächlichen Vertrag an.

Ein leeres `balance_micros` bedeutet unbekannt. Ein bekanntes Guthaben von null oder weniger pausiert den Versand;
ebenso ein für die
nächste geschätzte Mehrverbrauchsgebühr unzureichendes Guthaben.
Das optionale `fetch_balance` kalibriert unterstützte Anbieterguthaben in der konfigurierten Währung. Ein nicht
verfügbares Guthaben
erzeugt kein Nullguthaben.
Kontingent und Mehrverbrauchskosten werden vor dem Versand reserviert. Ungültige Zugangsdaten, ungültige
Absenderkonfiguration und
Verbindungsfehler vor der Einreichung verbrauchen kein Kontingent.
Andere Sendeversuche verbrauchen Kontingent, einschließlich Empfängerablehnungen und unbestimmter Einreichungen.
Bekannte nicht
berechenbare Fehler werden einmal erstattet; Versuchsratenbegrenzungen zählen sie weiterhin.
Spätere Zustellungsprüfungen schreiben externe Credits nicht erneut gut, wenn eine neuere Kalibrierung die
Anbieteranpassung bereits
berücksichtigt hat.

`calibration` beträgt standardmäßig fünf Minuten und akzeptiert Minuten, Stunden oder Tage. Leer, null oder negativ
deaktiviert
externe Kontingent- und Guthabenabfragen.
RenoP bucht zwischen Kalibrierungen lokal ab. Aktivierte externe Kalibrierung führt vor dem ersten Versand des Kontos
eine anfängliche
Abfrage aus.
Für Anbieter ohne solche Schnittstellen wird keine nicht unterstützte öffentliche Guthaben- oder Kontingent-API
erfunden.

## Warteschlange und Zustellungsstatus

Versand, OAuth-Erneuerung, externe Kalibrierung und Zustellungsabfragen teilen einen seriellen Worker. Die
Standardverzögerung beträgt fünf
Sekunden zwischen abgeschlossenen Sendeversuchen.
Warteschlange und Kontozähler überstehen einen Neustart. Eine Datenbank-Lease verhindert gleichzeitige Einreichungen
durch
konkurrierende Worker.
Eine Einreichung, die vor dem Speichern ihres endgültigen Ergebnisses unterbrochen wird, erhält `unknown` und wird nie
automatisch erneut versendet.

`accepted` bedeutet, dass der Anbieter die Anfrage angenommen hat. `sent` bedeutet, dass eine Prüfung des Ordners für
gesendete Nachrichten oder des Nachrichtenstatus erfolgreich war.
`delivered` erfordert ein ausdrückliches Zustellungsergebnis. Eingereiht, pausiert, in Prüfung, fehlgeschlagen,
abgelaufen, abgebrochen
und unbekannt bleiben getrennte Ergebnisse.
SES- und SendGrid-Statusabfragen benötigen die entsprechende Anbieterfunktion und Berechtigungen. Der Sent-Status von
Graph und Gmail
beweist keine Zustellung beim Empfänger.
Feishu/Lark verwendet die empfängerbezogene API `send_status`, um Zustellung, Ablehnung und ausstehende Verarbeitung zu
unterscheiden.
Die öffentliche Direct-Mail-Statistik enthält keine Nachrichten-IDs; RenoP fragt sie nicht für einzelne Nachrichten ab
und belässt
angenommene Einreichungen bei `accepted`, statt das Ergebnis einer anderen Nachricht zuzuordnen.
Cloudflare liefert sein anfängliches Ergebnis direkt; ein ausdrückliches Zustellungsergebnis bleibt erhalten. Es wird
kein nicht unterstützter Einzelabfrage-Endpunkt angenommen.

Nach der Einreichung erfolgen Abfragen mit begrenztem Backoff. Wiederholte Abfragefehler oder Ablauf führen zu einem
unbekannten Ergebnis
und einem globalen Protokolleintrag.
Anbieterfehlercodes bleiben in Administratorprotokollen erhalten. Öffentlicher Auftragsstatus enthält weder Empfänger
noch
Nachrichteninhalte, Zugangsdaten oder rohe Diagnosen.

## Vorlagen und Benachrichtigungen

`template_style` wählt `card`, `compact` oder `notice`. Vorlagen verwenden die neutralen Flächen, abgerundeten Karten,
Pillenschaltflächen und helle/dunkle Palette des Dienstes. E-Mail folgt der gespeicherten Kontosprache des Empfängers;
neue Registrierungen und
Empfänger ohne Präferenz verwenden `Accept-Language` der auslösenden Seite, mit Rückfall auf `en-US`. Alle zehn
Frontendsprachen
werden unterstützt. Die Sprache wird beim Einreihen einer Nachricht erfasst. Die alte globale Einstellung `locale` wird
ignoriert und
nicht mehr in den Einstellungen angezeigt.
Alle Stile enthalten passenden Klartext, maskierte Platzhalterwerte und HTTPS-Aktionslinks, die auf die konfigurierte
Instanz
beschränkt sind.

```text
registration_verify, registration_success, password_reset, password_changed,
email_verify, email_changed, account_banned, account_unbanned,
collaboration_invitation, super_team_invitation, unusual_login,
security_changed, account_retired, test
```

Passwort- und Passkey-Änderungen, Berechtigungsänderungen, Sperrungen und Entsperrungen, benutzerspezifische
Kontingente, Prüfereignisse,
Einladungen und Posteingangsbenachrichtigungen verwenden dauerhafte Ereignisse.
Benachrichtigungen werden dedupliziert; beim erstmaligen Aktivieren von E-Mail wird die alte Prüfprotokollhistorie nicht
erneut abgespielt.
Anmeldemitteilungen bei neuem Netzwerk vergleichen das IPv4-/24- oder IPv6-/56-Netz der vorherigen Anmeldung; dies
signalisiert eine
Netzwerkänderung, keinen geografischen Ort.
Kontobezogene Nachrichten prüfen vor dem Versand das aktuelle Konto und die aktuelle Sicherheits-E-Mail erneut. Eine
Stilllegung entfernt
die eingereihten Nachrichten dieses Kontos.

## Administrator-API

```http
GET /api/settings/mail
PUT /api/settings/mail
GET /api/settings/mail/presets
POST /api/settings/mail/test
GET /api/settings/mail/accounts/:id
GET /api/settings/mail/jobs?limit=20&offset=0&status=failed
GET /api/settings/mail/templates/:scene?style=card
GET /api/auth/mail/:id
```

Einstellungsendpunkte benötigen Administratorrechte. JSON ersetzt die E-Mail-Konfiguration; der Anfragetext ist auf
1 MiB begrenzt.
GET und erfolgreiches PUT lassen Zugangsdatenwerte aus und liefern `secrets_configured`, das Konto-IDs den Namen
konfigurierter
Zugangsdatenfelder zuordnet.
Beim selben Anbieter erhalten leere Zugangsdatenzeichenfolgen die gespeicherten Werte. Verwenden Sie
`clear_secrets: {"primary":["password"]}`,
um gespeicherte Zugangsdaten ausdrücklich zu löschen.
Die sieben nur schreibbaren Felder sind `password`, `api_key`, `api_secret`, `session_token`, `client_secret`,
`access_token`
und `refresh_token`.
Der dauerhafte Verschlüsselungsschlüssel wird über diese API weder angenommen noch zurückgegeben.

Der Testendpunkt verwendet gespeicherte Einstellungen und akzeptiert folgendes JSON:

```json
{"account_id": "primary", "to": "receiver@example.com"}
```

Erfolgreiches Einreihen liefert HTTP 202; dies beweist keine Zustellung:

```json
{"id": "opaque-job-id", "status": "queued", "ticket": "private-status-capability"}
```

Fragen Sie den Auth-Statusendpunkt mit dem zurückgegebenen Header `X-Renop-Mail-Ticket` ab oder verwenden Sie die
authentifizierte
Sitzung des zugehörigen Kontos.
Halten Sie das Ticket vertraulich und aus URLs heraus. Ungültige Eigentümerschaft oder Tickets liefern 404; nicht
verfügbarer Speicher liefert 503.
Der Kontostatus enthält periodische Nutzung, Versuchszähler, Kontingentschätzungen, Guthaben, geschätzte
Mehrverbrauchskosten und das
letzte Kalibrierungsergebnis.
Aufträge unterstützen `limit` 1–50 und `offset` 0–10000 sowie einen optionalen exakten Filter `status`.
Vorlagenvorschauen liefern
Betreff, HTML und Text.

Bei SMTP bleiben gespeicherte Zugangsdaten nur erhalten, solange Host und Benutzername unverändert bleiben.

## Speicherung und Grenzen

Es werden höchstens 64 Konten, 1000 Empfängerlisteneinträge und 20 Preisstufen je Konto akzeptiert.
Intervalle sind auf ein Jahr begrenzt; Kontingente und Stufenvolumen auf eine Milliarde Nachrichten.
Gerenderter Text plus HTML und jede Anbieterantwort sind auf 128 KiB begrenzt; jeder Auftrag hat genau einen Empfänger
und höchstens
24 Stunden Lebensdauer.
Die Warteschlange erlaubt 2048 aktive Aufträge und höchstens 12048 Datensätze insgesamt. Wartung reduziert
abgeschlossene Historie in Richtung
8000 Zeilen und entfernt Datensätze, die älter als sieben Tage sind.
Ungenutzte IP-Zähler laufen ab; Zustand entfernter Sendekonten wird nach 24 Stunden bereinigt.

Warteschlangenpayloads und rotierende Zugangsdaten werden mit dem dauerhaften `mail.encryption_key` aus der privaten
Einstellungsdatenbank `renop-settings.db` verschlüsselt.
Sichern Sie diesen Schlüssel gemeinsam mit der Datenbank. Verlust oder Ersetzung verhindert die Entschlüsselung
ausstehender Nachrichten und des
Kontozustands.
Vom Worker abgeschlossene Aufträge verwerfen HTML- und Textinhalte. Unterbrochene Einreichungen behalten ihre
verschlüsselten Payloads bis zur
Historienbereinigung.
Protokolle und Status-APIs veröffentlichen weder Nachrichteninhalte noch Empfängeradressen.

Nach erfolgreicher Einreichung ohne anfängliches Zustellungsergebnis speichert RenoP `accepted` und beendet
Statusabfragen bei Anbindungen
ohne unterstützte Einzelnachrichtenabfrage. Dazu gehören Cloudflare und Alibaba Direct Mail; Annahme beweist keine
Zustellung. Vorhandene
`queued_provider`-Einträge erscheinen als `accepted` und werden nicht erneut versendet.

