---
title: Anmelde- und Token-Sicherheit
order: 23
category: API-Referenz
description: Bindung der Sitzungsumgebung, Bestätigung ungewöhnlicher Anmeldungen und Token-IP-Richtlinien
---

# Anmelde- und Token-Sicherheit

## Umgebung der Browsersitzung

Browsersitzungen binden angezeigte Sprache, Sprachliste, User-Agent und vertrauenswürdig ermittelte Client-IP.
Eine Änderung widerruft die Sitzung und stellt eine Sicherheits-E-Mail in die Warteschlange, bevor `401` mit
`SESSION_ENVIRONMENT_CHANGED` zurückgegeben wird. Der Browser sendet `X-Renop-Display-Language` und
`X-Renop-Languages`; das Umgebungscookie liefert dieselben Einstellungen für Weiterleitungen. Weder Header
noch IP-Geolokalisierung beweisen die Echtheit eines Geräts oder einer Person.

## Ungewöhnliche Anmeldung bestätigen

Nach Prüfung von Zugangsdaten und erforderlicher MFA kann ein neuer oder unsicherer Ort die Browseranmeldung mit
`LOGIN_APPROVAL_REQUIRED` blockieren. Eine dauerhaft eingereihte E-Mail enthält einen Link mit einmaligem
256-Bit-Prüfwert im Fragment. Das Öffnen der Seite erteilt keine Zustimmung; der Benutzer muss Erlauben oder
Ablehnen wählen. Misslingt die Einreihung, scheitert die Anmeldung sicher mit `503 LOGIN_APPROVAL_DELIVERY_FAILED`
und gewährt niemals eine Sitzung.

| Methode und Pfad                                     | Berechtigung                       | Nachricht / Ergebnis                                                                                          |
|:-----------------------------------------------------|:-----------------------------------|:--------------------------------------------------------------------------------------------------------------|
| `POST /api/auth/login-approval`                      | Einmaliger Prüfwert aus E-Mail     | `LoginApprovalRequest`, höchstens 4 KiB; Entscheidung `204`, ungültig oder abgelaufen `400`, gedrosselt `429` |
| `GET /api/auth/profile/login-security`               | Browser-Kontositzung               | `LoginSecurityStatus`; `200`, `401`, `503`                                                                    |
| `GET /api/auth/profile/login-security?account=alice` | Systemadministrator-Browsersitzung | Dieselbe Nachricht; fremde Konten ohne Berechtigung `403`                                                     |

```json Decoded protobuf approval request
{"account":"alice","challenge":"<43-character-base64url-secret>","allow":true}
```

Erlauben vertraut exakt dieser Sprach-/Client-/IP-Umgebung für 30 Tage und überspringt weder Zugangsdaten noch MFA.
Ablehnen sperrt die Umgebung für 24 Stunden. Offene Links verfallen nach 30 Minuten. Häufige Orte benötigen drei
erfolgreiche Anmeldetage, unterstützen mehrere IPs und verfallen nach 90 ungenutzten Tagen. Benachbarte andere
Anbieter bleiben unbekannt. Proxy-, VPN-, Hosting-, Missbrauchs-, Honeypot-, Malware- und Phishing-Merkmale schließen
eine IP vom Lernen aus. Genaue Koordinaten und Proxy-Beobachtungen sehen nur Systemadministratoren;
Ortsschätzungen beweisen keinen tatsächlichen Aufenthaltsort.

## IP-Positivliste eines API-Tokens

`GET` und `PUT /api/auth/profile/api-tokens/:id/ip-policy` erfordern die Browsersitzung des Token-Eigentümers.
Anfragen und Antworten verwenden `APITokenIPPolicy`. PUT ist auf 32 KiB begrenzt und prüft höchstens 128 Regeln.
`404` bedeutet kein eigenes Token, `400` ungültige Regeln, `403` fehlende Berechtigung und `503` nicht verfügbare
Abfrage oder Speicherung.

```http Request
PUT /api/auth/profile/api-tokens/<token-id>/ip-policy HTTP/1.1
Content-Type: application/x-protobuf
Accept: application/x-protobuf

<binary APITokenIPPolicy>
```

```json Decoded protobuf policy
{"enabled":true,"common_nearby":false,"rules":[{"kind":"range","value":"127.0.0.1-127.1.1.1"},{"kind":"cidr","value":"127.0.0.1/16"},{"kind":"country","value":"DE"},{"kind":"asn","value":"AS15169"},{"kind":"geo","latitude":48.14,"longitude":11.58,"radius_km":50}]}
```

Regeln werden mit ODER verknüpft. Unterstützte Arten sind `ip`, `cidr`, `range`, `country` als ISO-Code,
`region`, `city`, `district`, `asn` und `geo`. Geografische Namen müssen den Feldern des konfigurierten Anbieters
entsprechen; fehlende Felder gewähren niemals Zugriff. `common_nearby` erlaubt sichere IPs innerhalb von 100 km
um gelernte häufige Orte beziehungsweise passende Stadt oder Region ohne Koordinaten. Eine aktivierte leere
Richtlinie verweigert alle IPs. Exakte IP-Regeln funktionieren ohne Ortsanbieter.

Bearer-, Paket-Basic- und abgeleitete Docker-Zugangsdaten erzwingen dieselbe Token-Richtlinie. Docker-Freigaben
prüfen aktuelle Token-Bereiche, deaktivierten oder abgelaufenen Zustand, IP-Richtlinie und Rotationsbindung erneut.
Richtlinienverweigerung liefert `403 API_TOKEN_IP_DENIED`, eine erforderliche nicht verfügbare Ortsabfrage `503`.
Nur konfigurierte vertrauenswürdige Proxys liefern weitergeleitete Client-Adressen.

## Kontostilllegung und Protokollbereinigung

`GET /api/auth/profile/retirement` liefert `AccountRetirementPlan`; DELETE akzeptiert
`AccountRetirementRequest` mit höchstens 1 KiB. Beide benötigen die Browsersitzung des Eigentümers. Die
Bestätigung muss exakt dem Benutzernamen entsprechen. Eine blockierte DELETE-Anfrage liefert `409` mit dem
protobuf-Plan, Erfolg `204`. Europäische IP-Klassifizierung löst die sofortige Entfernung gespeicherten
E-Mail-Eigentums, privater Sicherheitsdaten und zugehöriger Audit-Datensätze aus. Gewöhnliche öffentliche
Löschmarkierungen und Artefakthistorie bleiben erhalten. Klassifizierung ist weder Wohnsitzprüfung noch Ersatz
für die Prüfung von Löschrechten durch den Betreiber.

Administrator-Datenbankbereinigung erfasst Audit-, Aktivitäts-, System- und Verkehrsabzugsprotokolle älter als
30 Tage, erhält jüngere Protokolle und Aufbewahrungsfristen stillgelegter Konten und meldet Teilfehler statt still
Erfolg zu behaupten. Sicherungen und Aufbewahrung bei Drittanbietern bleiben Betreiberverantwortung.

## Anbietererweiterungen

OAuth-Einstellungen akzeptieren ein begrenztes anbieterspezifisches JSON-Objekt `perms`, eine optionale
Server-zu-Server-`logout_url` und `reuse_authorization`. Nur ausdrücklich kompatible Anbieter dürfen `perms` oder
POST-/Bearer-Abmeldung verwenden; Browser-End-Session-URLs sind nicht austauschbar. OpenID-Connect-Anmeldung
versucht `prompt=none` und höchstens einmal eine interaktive Wiederholung mit frischem State/PKCE und der
ursprünglichen kurzlebigen Zustimmungsschranke. Erforderliche Anbieterzustimmung lässt sich nicht unterdrücken.

`POST /api/auth/oauth/:provider/logout` akzeptiert nur die aktuelle passende Anbieter-Cookie-Sitzung und liefert
dasselbe protobuf `LogoutResponse` wie normale Abmeldung beziehungsweise `204` ohne Anbieternachweis. Lokaler
Widerruf erfolgt zuerst. `POST /api/auth/oauth/:provider/disconnect` und DELETE der Profilbindung erhalten den
Schutz der letzten Anmeldemethode; Trennen bedeutet keinen anbieterweiten Token-Widerruf. Signierte Widerrufs-
und Backchannel-Endpunkte behalten ihre gesonderten Prüfungen.
