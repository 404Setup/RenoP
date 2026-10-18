---
title: E-Mail-API-Berechtigungen
order: 7
category: Konfiguration
description: Anbieterautorisierung, geprüfte API-Verträge und Voraussetzungen für die E-Mail-Anbindung
---

# E-Mail-API-Berechtigungen

Dieser Leitfaden behandelt die acht API-Anbieter aus [E-Mail-Versand](mail.md) sowie SMTP OAuth.
Endpunkte und Berechtigungsnamen wurden am 2026-09-08 anhand der verlinkten offiziellen Referenzen geprüft.
RenoP stellt HTTP-Anfragen direkt; ein Anbieter-SDK muss nicht installiert werden.

## Berechtigungsmatrix

Erteilen Sie der konfigurierten Identität die Sendeberechtigung. Ergänzen Sie Abfrageberechtigungen für die benötigten
Funktionen.
Eine erfolgreiche Einreichung beweist keine Zustellung. Leseberechtigungen für den Postfachstatus können dem
Inhaber der Zugangsdaten Zugriff auf Postfachinhalte ermöglichen.

| Anbieter            | Versand                                      | Status                                                   | Kontingent / Guthaben                                                                |
|---------------------|----------------------------------------------|----------------------------------------------------------|--------------------------------------------------------------------------------------|
| Cloudflare          | Kontobezogenes Email Sending: Edit           | Erstes Ergebnis                                          | Keine unterstützte Abfrage in RenoP                                                  |
| Microsoft Graph     | `Mail.Send`                                  | `Mail.Read` für Abfragen erweiterter Eigenschaften       | Keine unterstützte Abfrage                                                           |
| Amazon SES v2       | `ses:SendEmail`                              | `ses:GetMessageInsights`                                 | `ses:GetAccount`; keine Guthabenabfrage                                              |
| SendGrid            | `mail.send`                                  | `messages.read` und Zusatzprodukt Email Activity History | `user.credits.read`; keine Geldguthabenabfrage                                       |
| Gmail               | `https://www.googleapis.com/auth/gmail.send` | `https://www.googleapis.com/auth/gmail.metadata`         | Keine Abfrage von Sendekontingent oder Guthaben                                      |
| Alibaba Direct Mail | `dm:SingleSendMail`                          | —                                                        | `dm:DescAccountSummary`; optional `bss:DescribeAcccount`                             |
| Tencent SES         | `ses:SendEmail`                              | `ses:GetSendEmailStatus`                                 | Optional `finance:DescribeAccountBalance`; keine unterstützte Sendekontingentabfrage |
| Feishu / Lark       | `mail:user_mailbox.message:send`             | `mail:user_mailbox.message:readonly`                     | Keine unterstützte Abfrage                                                           |

OAuth-Konten benötigen außerdem eine anfängliche Benutzerautorisierung und für die automatische Erneuerung einen
Refresh-Token.
RenoP erneuert gespeicherte Zugangsdaten; die E-Mail-Einstellungen bieten keinen interaktiven OAuth-Callback.
Verwenden Sie den Authorization-Code-Ablauf Ihrer registrierten Anwendung und die exakt registrierte Weiterleitungs-URI;
anschließend speichern Sie den erhaltenen Refresh-Token vertraulich.

## Cloudflare Email

Aktivieren Sie Email Sending für das Konto und richten Sie die Absenderdomain mit den erforderlichen DNS-Einträgen ein.
Erstellen Sie einen auf dieses Konto beschränkten Token mit **Email Sending: Edit**; tragen Sie ihn als `api_key` und
das
zugehörige Konto als `account_id` ein.
Berechtigungen für Email Routing allein erlauben keinen ausgehenden Versand. Rechte zur Domain- und DNS-Einrichtung
sind von der im Betrieb benötigten Sendeberechtigung getrennt.

RenoP ruft `POST /accounts/{account_id}/email/sending/send` unter `https://api.cloudflare.com/client/v4` auf.
Es übermittelt strukturierte Adressen sowie Text/HTML und liest `message_id`, `delivered`, `permanent_bounces`, `queued`
und
`suppressed_recipients`.
Nach erfolgreicher Einreichung ohne anfängliches Zustellungsergebnis speichert RenoP `accepted` und beendet
Statusabfragen bei Anbindungen ohne unterstützte
Einzelnachrichtenabfrage. Dazu gehören Cloudflare und Alibaba Direct Mail; Annahme beweist keine Zustellung. Vorhandene
`queued_provider`-Einträge erscheinen als `accepted` und werden nicht erneut versendet.
Siehe [Einrichtung und Token-Berechtigungen](https://developers.cloudflare.com/email-service/get-started/send-emails/)
und
[Versandschema](https://developers.cloudflare.com/api/resources/email_sending/methods/send/).

## Microsoft Graph

Registrieren Sie eine Entra-Anwendung in der Cloud des Postfachs. Persönliche Outlook.com-Konten verwenden delegierte
Autorisierung;
Microsoft-365-Organisationen können delegierte oder Anwendungsberechtigungen nutzen.
Für delegierten Zugriff autorisieren Sie `Mail.Send Mail.Read offline_access`, speichern `client_id`, den gegebenenfalls
benötigten
`client_secret` und `refresh_token` und setzen `mailbox: me`.
Der Mandant `common` funktioniert mit einer kompatiblen globalen Anwendungsregistrierung; Organisationsrichtlinien
können die
Zustimmung eines Administrators verlangen.

Für Anwendungszugriff erteilen Sie die Anwendungsberechtigungen `Mail.Send` und `Mail.Read` mit Administratorzustimmung.
Setzen Sie die tatsächliche Mandanten-ID, Client-ID, das Client-Geheimnis und die Ziel-Benutzer-ID oder Adresse unter
`mailbox`.
RenoP fordert `client_credentials` mit dem `/.default`-Scope der ausgewählten Graph-Ressource an.
Anwendungstoken können `/me` nicht verwenden. Beschränken Sie den Postfachzugriff der Anwendung über die von Exchange
unterstützten Zugriffskontrollen für Anwendungen.

| Cloud                                    | API-Basis                                      | Token-Autorität                     |
|------------------------------------------|------------------------------------------------|-------------------------------------|
| Global / Outlook.com / Microsoft 365 GCC | `https://graph.microsoft.com/v1.0`             | `https://login.microsoftonline.com` |
| US-Regierung L4 / GCC High               | `https://graph.microsoft.us/v1.0`              | `https://login.microsoftonline.us`  |
| US-Regierung L5 / DoD                    | `https://dod-graph.microsoft.us/v1.0`          | `https://login.microsoftonline.us`  |
| China / 21Vianet                         | `https://microsoftgraph.chinacloudapi.cn/v1.0` | `https://login.chinacloudapi.cn`    |

Der Versand verwendet `POST /me/sendMail` oder `POST /users/{mailbox}/sendMail` mit der konfigurierten `from`-Adresse
und einer
im Ordner „Gesendete Elemente“ gespeicherten Kopie.
Statusabfragen filtern diesen Ordner nach RenoPs erweiterter Nachverfolgungseigenschaft; `Mail.ReadBasic` deckt diese
Eigenschaften nicht ab.
Für delegierten Versand aus einem anderen Postfach benötigen Sie `Mail.Send.Shared`, geeignete gemeinsame Leserechte und
Exchange-Berechtigungen für „Senden als“ beziehungsweise „Senden im Auftrag von“; direkter Zugriff auf das Postfach
erfordert außerdem Vollzugriff.
HTTP 202 bedeutet Annahme; eine gefundene gespeicherte Nachricht bedeutet `sent`.
Siehe [sendMail](https://learn.microsoft.com/en-us/graph/api/user-sendmail), [Berechtigungen für erweiterte Eigenschaften](https://learn.microsoft.com/en-us/graph/api/singlevaluelegacyextendedproperty-get?view=graph-rest-1.0),
[gemeinsamen Versand](https://learn.microsoft.com/en-us/graph/outlook-send-mail-from-other-user)
und [Cloud-Endpunkte](https://learn.microsoft.com/en-us/graph/deployments).

## Amazon SES

Verifizieren Sie die Absenderidentität in der ausgewählten Region und beantragen Sie Produktionszugriff für Versand
außerhalb der SES-Sandbox.
Konfigurieren Sie einen IAM-Zugriffsschlüssel und sein Geheimnis; temporäre Zugangsdaten benötigen außerdem ihren
Sitzungstoken
und eine Erneuerung durch den Administrator vor Ablauf.
SES-SMTP-Zugangsdaten sind keine SES-API-Zugangsdaten.

Erteilen Sie `ses:SendEmail` für die erlaubten Identitätsressourcen. Erteilen Sie `ses:GetAccount` und
`ses:GetMessageInsights` mit
Ressource `*`, da diese Abfragen keine Ressourcenbeschränkung auf einzelne Identitäten unterstützen.
Nachrichteninformationen benötigen die entsprechende Virtual-Deliverability-Manager-Funktion; deren Kosten fallen
zusätzlich zum
gewöhnlichen Versand an.
RenoP signiert Anfragen mit AWS SigV4, dem Dienst `ses` und der konfigurierten Region.

`POST /v2/email/outbound-emails` liefert `MessageId`; `GET /v2/email/account` liefert `SendingEnabled` und das gleitende
24-Stunden-Sendekontingent.
`GET /v2/email/insights/{message_id}/` liefert Empfängerereignisse. Harte SES-Sendegrenzen gelten auch im erzwungenen
Sendemodus.
Siehe [IAM-Aktionen](https://docs.aws.amazon.com/service-authorization/latest/reference/list_sesv2.html),
[Kontoabfrage](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetAccount.html),
[Nachrichteninformationen](https://docs.aws.amazon.com/ses/latest/APIReference-V2/API_GetMessageInsights.html)
und [regionale Endpunkte](https://docs.aws.amazon.com/general/latest/gr/ses.html).

## Twilio SendGrid

Authentifizieren Sie Absender beziehungsweise Domain und erstellen Sie bei Bedarf einen eingeschränkten API-Schlüssel
mit `mail.send`,
`messages.read` und `user.credits.read`.
Der Zugriff auf die Email Activity API benötigt das zusätzliche History-Produkt; ein reiner Sendeschlüssel oder
Sendetarif genügt
nicht für Statusabfragen.
EU-Versand erfordert einen geeigneten Pro- oder höheren Tarif, einen EU-Unterbenutzer und eine EU-IP; verwenden Sie
dessen Schlüssel
mit der EU-Voreinstellung.

RenoP ruft `POST /mail/send`, `GET /messages` und `GET /user/credits` unter der gewählten `/v3`-Basis auf.
Die bei Einreichung erhaltene `X-Message-Id` ist ein Präfix der Empfängeraktivitäts-IDs; der Statusabgleich prüft
außerdem den exakten Empfänger.
Die Abfrage verwendet doppelt zitierte Werte, etwa `msg_id LIKE "submission-id%"`.
Credits sind Nachrichtenkontingente und kein auszahlbares Kontoguthaben.
Siehe [API-Schlüssel-Scopes](https://www.twilio.com/docs/sendgrid/api-reference/api-key-permissions),
[Aktivitätszugriff](https://www.twilio.com/docs/sendgrid/api-reference/email-activity/filter-all-messages),
[Abfragesyntax](https://www.twilio.com/docs/sendgrid/for-developers/sending-email/getting-started-email-activity-api),
[Credits](https://www.twilio.com/docs/sendgrid/api-reference/users-api/retrieve-your-credit-balance)
und [regionalen Versand](https://www.twilio.com/docs/sendgrid/api-reference/mail-send/mail-send).

## Google Gmail

Aktivieren Sie die Gmail API im Google-Cloud-Projekt des OAuth-Clients und konfigurieren Sie den Zustimmungsbildschirm.
Autorisieren Sie den Postfachbenutzer mit `https://www.googleapis.com/auth/gmail.send` und
`https://www.googleapis.com/auth/gmail.metadata`.
Fordern Sie `access_type=offline` an; holen Sie erneut Zustimmung ein, wenn Google keinen anfänglichen Refresh-Token
ausstellt.
Eine externe Anwendung im Status „Testing“ kann Refresh-Token erhalten, die nach sieben Tagen ablaufen;
Veröffentlichungs- und
Prüfanforderungen für eingeschränkte Scopes hängen von der Anwendung ab.

Speichern Sie Client-ID, Client-Geheimnis und Refresh-Token. RenoP tauscht ihn unter
`https://oauth2.googleapis.com/token` aus.
Der konfigurierte Absender muss das authentifizierte Postfach oder ein autorisierter Send-as-Alias sein.
Diese E-Mail-Anbindung implementiert weder Dienstkonto-JSON-Schlüssel noch die Erzeugung von JWTs für domainweite
Delegierung.

`POST /users/me/messages/send` unter `https://gmail.googleapis.com/gmail/v1` akzeptiert base64url-kodiertes MIME und
liefert eine
Nachrichten-ID.
RenoP fragt `GET /users/me/messages/{message_id}` mit `format=minimal` ab und prüft das Label `SENT`.
Dies bestätigt `sent`, nicht die Zustellung. Gmail-API-Anfragekontingente sind von den Versandgrenzen des Postfachs
getrennt.
Siehe [Sende-Scopes](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/send),
[Metadatenzugriff](https://developers.google.com/workspace/gmail/api/reference/rest/v1/users.messages/get)
und [OAuth-Einrichtung](https://developers.google.com/identity/protocols/oauth2/web-server).

## Alibaba Cloud Direct Mail

Aktivieren Sie Direct Mail, verifizieren Sie die Domain und konfigurieren Sie die Absenderadresse in der ausgewählten
Region.
Verwenden Sie einen RAM-Zugriffsschlüssel mit Geheimnis und `dm:SingleSendMail`, `dm:DescAccountSummary`;
diese Aktionen verwenden Ressource `*`.
Für die optionale Guthabenkalibrierung erteilen Sie **`bss:DescribeAcccount`**: Die drei aufeinanderfolgenden `c`
entsprechen der
offiziellen Schreibweise der Berechtigung.
Die Abrechnungsaktion heißt weiterhin `QueryAccountBalance`, Version `2017-12-14`; sie ist keine `dm:`-Berechtigung.

RenoP verwendet signierte RPC-POST-Anfragen mit Direct-Mail-Version `2015-11-23`.
`SingleSendMail` liefert `EnvId`; `DescAccountSummary` liefert kostenlose Kontingente und den Kontostatus.
Nach erfolgreicher Einreichung ohne anfängliches Zustellungsergebnis speichert RenoP `accepted` und beendet
Statusabfragen bei Anbindungen ohne unterstützte
Einzelnachrichtenabfrage. Dazu gehören Cloudflare und Alibaba Direct Mail; Annahme beweist keine Zustellung. Vorhandene
`queued_provider`-Einträge erscheinen als `accepted` und werden nicht erneut versendet.
Verwenden Sie einen Absenderalias mit höchstens 15 Zeichen. Wählen Sie den Abrechnungsendpunkt unabhängig von der
Versandregion
nach der Geschäftsregion des Kontos; die Preiswährung muss der zurückgegebenen Währung entsprechen.

Siehe [Versand und Grenzen](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-singlesendmail),
[Kontingentberechtigung](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-descaccountsummary),
[Statistiken](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-senderstatisticsdetailbyparam),
[Guthabenautorisierung](https://www.alibabacloud.com/help/en/user-center/developer-reference/api-bssopenapi-2017-12-14-queryaccountbalance)
und [Endpunkte](https://www.alibabacloud.com/help/en/direct-mail/api-dm-2015-11-23-endpoint).

## Tencent Cloud SES

Verifizieren Sie Versanddomain und Absenderadresse und erteilen Sie die CAM-Aktionen `ses:SendEmail` und
`ses:GetSendEmailStatus`.
Beide Operationen verwenden in der dokumentierten CAM-Richtlinie Ressource `*`.
Der optionale Kontoguthabenzugriff verwendet `finance:DescribeAccountBalance`, obwohl der signierte API-Dienst `billing`
heißt.
Tragen Sie SecretId als `api_key`, SecretKey als `api_secret` und gegebenenfalls den temporären Token als
`session_token` ein.

Gewöhnliche Konten müssen eine vom Anbieter freigegebene Vorlage verwenden. Setzen Sie `tencent_template_id` auf deren
positive ID.
Erstellen Sie eine HTML-Vorlage mit den folgenden Textplatzhaltern, reichen Sie sie zur Anbieterfreigabe ein und
verwenden Sie anschließend ihre ID:

```html
<div style="padding:24px;background:#f3f5f8;font-family:Arial,sans-serif">
  <div style="max-width:600px;margin:auto;padding:24px;background:white;border:1px solid #dfe5ef;border-radius:20px">
    <p style="color:#3158c9;font-weight:bold">RenoP</p>
    <h1>{{subject}}</h1>
    <div style="white-space:pre-wrap;overflow-wrap:anywhere">{{text}}</div>
  </div>
</div>
```

RenoP liefert den Betreff und die vollständige Klartextbenachrichtigung; vor dem Einsetzen werden HTML-Zeichen maskiert.
Variablen dürfen nur im Textinhalt stehen, nie in Attributen oder Skripten. Das gesamte `TemplateData`-JSON ist auf 800
UTF-8-Bytes begrenzt; größere Benachrichtigungen scheitern vor der Einreichung und werden nicht gekürzt.
Die Anbieterfreigabe ist erforderlich und durch dieses Beispiel nicht garantiert. Im Vorlagenmodus bestimmt das
freigegebene
Anbieter-HTML das Erscheinungsbild.
Eine ID von null behält `Simple` für historische Konten mit ausdrücklicher Freigabe eigener Inhalte bei; sie erteilt
einem
gewöhnlichen Konto diese Berechtigung nicht.

`SendEmail` und `GetSendEmailStatus` verwenden Version `2020-10-02` und TC3-Signierung mit dem Dienst `ses`.
Der Statusabgleich prüft Nachrichten-ID und Empfänger; Annahme, Zustellung, Ablehnung und vorübergehende Zurückstellung
durch den
Anbieter bleiben getrennt.
`DescribeAccountBalance` verwendet Version `2018-07-09`; RenoP rechnet das verfügbare Guthaben von Cent in Währungs-
Millionstel um.
Chinesische und internationale Endpunkte verwenden ihre jeweiligen Kontosysteme und Währungen.
Siehe [SendEmail](https://intl.cloud.tencent.com/document/product/1084/39408),
[Vorlagen- und Statusfelder](https://intl.cloud.tencent.com/document/product/1084/39418),
[SES-CAM-Aktionen](https://intl.cloud.tencent.com/document/product/598/57150),
[Abrechnungsberechtigungen](https://cloud.tencent.com/document/product/555/61542)
und [Guthaben-API](https://cloud.tencent.com/document/api/555/20253).

## Feishu und Lark Mail

Erstellen und veröffentlichen Sie eine eigene Anwendung für eine Organisation mit aktivem Mail-Postfach.
Erteilen Sie `mail:user_mailbox.message:send`, `mail:user_mailbox.message:readonly` und `offline_access`.
Machen Sie die Anwendung für den sendenden Benutzer verfügbar, aktivieren Sie Token-Erneuerung, sofern die
Sicherheitseinstellungen der Anwendung diesen Schalter anbieten, und holen Sie die Benutzerzustimmung ein.
Verwenden Sie einen **Benutzer**-Access-/Refresh-Token; ein Mandantentoken autorisiert die hier verwendeten Versand- und
Zustellungsstatusoperationen nicht.

Konfigurieren Sie App-ID, App-Geheimnis, Refresh-Token und Postfachadresse oder `me`.
Feishu und Lark verwenden getrennte Anwendungsregistrierungen, Zugangsdaten und API-Basen:
`https://open.feishu.cn/open-apis` und `https://open.larksuite.com/open-apis`.
RenoP erneuert derzeit über die kompatible Schnittstelle `POST /authen/v2/oauth/token` und speichert jeden rotierten
Refresh-Token vor dem Versand.

`POST /mail/v1/user_mailboxes/{mailbox}/messages/send` akzeptiert base64url-kodiertes MIME mit Padding und liefert
`data.message_id`.
`GET /mail/v1/user_mailboxes/{mailbox}/messages/{message_id}/send_status` liefert Empfängerdetails:
4 bedeutet zugestellt; 3 und 6 bedeuten Fehler; bei 0, 1, 2 und 5 werden Statusabfragen fortgesetzt.
Nur empfängerbezogene Zustellungsergebnisse begründen den Status „zugestellt“.
Siehe [Versand](https://open.feishu.cn/document/server-docs/mail-v1/user_mailbox-message/send),
[Zustellungsstatus](https://open.feishu.cn/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status),
[Lark-Zustellungsstatus](https://open.larksuite.com/document/uAjLw4CM/ukTMukTMukTM/reference/mail-v1/user_mailbox-message/send_status)
und [Token-Erneuerung](https://open.feishu.cn/document/authentication-management/access-token/refresh-user-access-token).

## SMTP OAuth

Für Gmail SMTP autorisieren Sie `https://mail.google.com/`; der reine Sende-Scope der Gmail API reicht für SMTP nicht
aus.
Für Outlook.com/Microsoft 365 SMTP autorisieren Sie `https://outlook.office.com/SMTP.Send` sowie `offline_access`.
SMTP AUTH muss ebenfalls aktiviert sein, sofern die Organisations- oder Postfachrichtlinie von Microsoft 365 es
verlangt.
Setzen Sie den SMTP-Benutzernamen auf die Postfachadresse und konfigurieren Sie die zugehörigen Client- und
Refresh-Zugangsdaten.

RenoPs automatische SMTP-Erneuerung verwendet delegierte Zugangsdaten. Es beschafft keine SMTP-Anwendungstoken mit
`SMTP.SendAsApp`.
Ein extern verwalteter Access-Token kann konfiguriert werden; seine Erneuerung bleibt jedoch Aufgabe des Administrators.
Siehe [Google SASL OAuth](https://developers.google.com/workspace/gmail/imap/xoauth2-protocol)
und [Microsoft SMTP OAuth](https://learn.microsoft.com/en-us/exchange/client-developer/legacy-protocols/how-to-authenticate-an-imap-pop-smtp-application-by-using-oauth).

## Prüfung und Betrieb

Speichern Sie das Konto, senden Sie über die Administratoroberfläche eine Testnachricht und prüfen Sie den
abschließenden
Auftragsstatus sowie das Kalibrierungsergebnis.
Prüfen Sie den Empfang in einem von Ihnen kontrollierten Postfach. Eine Einreihungsantwort mit 202 prüft nur die Annahme
durch die Warteschlange.
Fehlende Statusberechtigungen können nach angenommenem Versand zu `unknown` führen; senden Sie nicht erneut, nur weil
die
Statusabfrage fehlgeschlagen ist.
Prüfen Sie den Anbietercode in den globalen Protokollen und erteilen Sie ausschließlich die fehlende Berechtigung.

Eine Prüfung offizieller Dokumente und lokale HTTP-Vertragstests beweisen nicht, dass Ihre Zugangsdaten, Ihr Tarif, Ihre
Absenderdomain oder Ihr regionales Konto funktionieren.
Für diese Prüfung wurden keine echten Anbieterzugangsdaten verwendet. Versand, Kontingent, Guthaben und Zustellung bei
echten Anbietern
müssen mit den eigenen Konten der Bereitstellung geprüft werden.
Für unbekannte Grenzen gilt das Verhalten aus [E-Mail-Versand](mail.md); bekannte Grenzen bleiben bei fehlgeschlagener
Kalibrierung erhalten.

