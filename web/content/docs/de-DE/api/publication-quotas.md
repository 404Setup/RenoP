---
title: Veröffentlichungskontingente
order: 18
category: API-Referenz
description: Periodische Veröffentlichungsgrenzen für Konten und globale Teams
---

# Veröffentlichungskontingente

Veröffentlichungskontingente begrenzen lokal hochgeladene Dateien, Bytes und abgeschlossene Projektveröffentlichungen.
Neue Installationen erlauben standardmäßig 600 Dateien, 40 MiB und 20 Veröffentlichungen pro Monat.
Ein Systemadministrator kann globale Standardwerte ändern oder konto- beziehungsweise teamspezifische Ausnahmen
festlegen.

## Richtlinie

`period` ist `day`, `week`, `month` oder `lifetime`; wiederkehrende Grenzen verwenden UTC.
Ein Limit von null ist nur bei einer Eigentümerausnahme zulässig und verhindert die betreffende Operation.
Die ausschließlich Administratoren erlaubte Ausnahme `unlimited` deaktiviert den Kontingentverbrauch dieses Eigentümers.
Ein leeres Ausnahmeobjekt stellt alle globalen Standardwerte wieder her.

Langfristige `lifetime`-Kontingente sammeln Nutzung ohne automatische Zurücksetzung und erzwingen weiterhin
sämtliche Grenzen. `period_start` und `period_end` sind beide `0`. Nutzung übersteht geplante Bereinigung und Neustarts.
Der Wechsel auf einen wiederkehrenden Zeitraum löscht die langfristige Nutzung nicht; beim Zurückwechseln wird
die gespeicherte Summe fortgeführt. Nutzung wiederkehrender Zeiträume wird nicht nachträglich zur Langzeitsumme addiert.

## Eigentümerschaft

Ein persönlich besessenes Paket verbraucht das Kontingent des veröffentlichenden Kontos.
Ein an ein globales Team gebundenes Paket oder eine Maven-Veröffentlichungsdomäne verbraucht nur dessen Kontingent.
Ein Eigentümerwechsel ändert den Kontingenteigentümer künftiger Veröffentlichungen, verschiebt aber keine vergangene
Nutzung.
Spiegeldownloads und Aktualisierungen von Spiegelkatalogen verbrauchen niemals Veröffentlichungskontingente.

## Nutzungsabrechnung

Cargo und npm zählen je angenommener Version eine gespeicherte Paketdatei und eine abgeschlossene Veröffentlichung.
Docker zählt Manifest-, Konfigurations- und Layer-Deskriptoren und schließt eine Veröffentlichung bei Manifestabgabe ab.
Maven zählt jeden Client-PUT als Datei und eine Projektveröffentlichung bei Annahme des POM.
Die unstrukturierte Files-Engine zählt jeden PUT als eine Datei und eine Veröffentlichung.
Vom Server erzeugte Indizes und Prüfsummen verursachen keine zusätzliche Nutzung.

Gleichzeitige Uploads erstellen zuerst eine dauerhafte, befristete Reservierung. Eine erfolgreiche Protokollprüfung
übernimmt sie; abgewiesene oder aufgegebene Reservierungen werden freigegeben oder planmäßig entfernt.
Der aktuelle Status enthält übernommene Nutzung und aktive Reservierungen, sodass parallele Anfragen kein Limit
überschreiten können.

## Endpunkte

```http
GET /api/publication-quota
GET /api/publication-quota/users/{username}
PUT /api/publication-quota/users/{username}
GET /api/publication-quota/super-teams/{prefix}
PUT /api/publication-quota/super-teams/{prefix}
GET /api/settings/publication-quota
PUT /api/settings/publication-quota
```

Das aktuelle Konto darf seinen eigenen Status lesen. Mitglieder globaler Teams dürfen den Status ihres Teams lesen.
Nur ein Systemadministrator darf ein anderes Konto lesen, Ausnahmen ändern, `unlimited` verwenden
oder globale Standardwerte aktualisieren.

## Durchsetzung

Ein erschöpftes Kontingent liefert `429 Too Many Requests`. `X-Renop-Error-Code` unterscheidet
`publication_file_quota`, `publication_byte_quota` und `publication_count_quota`.
Kontingente werden erst nach Authentifizierung, Repository-Berechtigung, Paketreservierung, Namensraumbindung
und Maven-Domänenprüfung angewandt. Sie gewähren niemals Rechte, die das Konto nicht ohnehin besitzt.
