---
title: GPG-Kryptografie-API
order: 11
category: API-Referenz
description: Öffentliche OpenPGP-Schlüssel und Veröffentlichungshistorie über binäres Protobuf verwalten
---

# GPG-Kryptografie-API

Diese Profilrouten verlangen eine Browsersitzung per Cookie; Basic-Zugangsdaten und API-Tokens werden nicht angenommen.
Anfragen und erfolgreiche Antworten verwenden binäres Protobuf (`application/x-protobuf`), nicht JSON.
Kodieren Sie Nachrichten aus `proto/api/v1/api.proto`; das folgende Schema beschreibt Felder, keinen Text-Anfragekörper.
Kontrollanfragen sind auf 1 MiB begrenzt. Schlüssel- und Verlaufsabfragen setzen `Cache-Control: no-store`.

## Endpunkte

| Methode und Pfad                            | Erfolg           | Nachricht oder Wirkung                               |
|:--------------------------------------------|:-----------------|:-----------------------------------------------------|
| `GET /api/auth/profile/gpg`                 | `200 OK`         | `GpgKeyList`                                         |
| `POST /api/auth/profile/gpg`                | `201 Created`    | `GpgKeyReferenceRequest` → `GpgKeyDto`               |
| `DELETE /api/auth/profile/gpg/:fingerprint` | `204 No Content` | Schlüsselzuordnung des aktuellen Benutzers entfernen |
| `GET /api/auth/profile/gpg/releases`        | `200 OK`         | `GpgReleaseList`                                     |

## Registrierte Schlüssel auflisten

`GpgKeyList.keys` enthält `GpgKeyDto` mit `fingerprint`, `key_id`, `primary_identity`, `key_created_at`,
`key_expires_at`, `added_at` und `refreshed_at`. Zeiten sind Unix-Millisekunden; eine fehlende Ablaufzeit ist null.
Ohne den Abfrageparameter `username` wird das aktuelle Konto gelesen. Andere Konten erfordern aktuelle
Verwaltungsrechte;
ein gewöhnliches Konto erhält `403 Forbidden` und kann fremde Schlüssel oder Veröffentlichungsverläufe nicht einsehen.

## Referenz auf einen öffentlichen Schlüssel registrieren

Geben Sie eine Schlüssel-ID oder einen vollständigen Fingerabdruck an, keinen hochgeladenen ASCII-Armor-Schlüssel.
RenoP löst den öffentlichen Schlüssel über konfigurierte HTTPS-Schlüsselserver oder einen verifizierten Cache auf.
Private Schlüssel gelangen niemals in RenoP. Ein vollständiger Fingerabdruck vermeidet mehrdeutige IDs.

```protobuf
message GpgKeyReferenceRequest {
  string key_id = 1;
}
```

Serialisieren Sie die Nachricht vor dem Senden in eine Binärdatei:

```bash
curl --cookie 'renop_session=REDACTED' \
  -H 'Content-Type: application/x-protobuf' \
  --data-binary @gpg-key-reference.pb \
  https://packages.example.com/api/auth/profile/gpg
```

Erfolg liefert `201 Created` mit `GpgKeyDto` und protokolliert ein Auditereignis. Ungültige Referenzen oder Nachrichten
liefern `400`; das Kontolimit von zehn Schlüsseln liefert `409`; mehrdeutige oder nicht auflösbare Referenzen liefern
`422`.
Zu große Anfragekörper liefern `413`. Infrastrukturfehler werden niemals als erfolgreiche Registrierung ausgegeben.

## Schlüsselzuordnung entfernen

Verwenden Sie den vollständigen Fingerabdruck in `DELETE /api/auth/profile/gpg/:fingerprint`. Geändert wird nur
die Zuordnung des authentifizierten Kontos, mit Auditereignis; ein Zielbenutzer zum Löschen fremder Schlüssel ist nicht
zulässig.
Bei aktivierter MFA ist ein frischer Sicherheitsnachweis nötig, andernfalls eine ausreichend neue primäre
Authentifizierung.
Den browsergebundenen Nachweisablauf beschreibt die [Anmelde- und Tokensicherheit](./login-security.md).

## Veröffentlichungsverlauf

`GpgReleaseList` enthält `releases`, `total`, `limit` und `offset`. `limit` ist standardmäßig 20 und auf 1–100 begrenzt;
`offset` ist standardmäßig null und darf nicht negativ sein. Für optionales `username` gelten dieselben
Verwaltungsrechte.
Der Verlauf enthält `queued`, `validating`, `success` und `failed`, nicht nur derzeit isolierte Uploads.
Jeder Datensatz enthält Repository/Pfad, Status und Fehlergrund, Signaturkennzeichen und Unix-Millisekundenzeiten.
Ausstehende Artefakte bleiben unsichtbar, bis die bestehenden Veröffentlichungs- und Signaturprüfungen erfolgreich sind.
