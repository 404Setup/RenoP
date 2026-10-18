---
title: Docker-/OCI-Registry-v2-API
order: 6
category: API-Referenz
description: Endpunkte der OCI-Distribution-v2- und Docker-Registry-v2-Spezifikationen
---

# Docker-/OCI-Registry-v2-API

RenoP implementiert die Spezifikationen OCI Distribution v2 und Docker Registry v2.

Container-Images sind ausdrücklich angelegte Ressourcen. Erstellen Sie ein Image mit
`POST /api/docker/repositories/:repo/images` oder auf der Repository-Seite, bevor Sie Push-Zugangsdaten anfordern.
Registry-Blob- und Manifestendpunkte erstellen kein Image nebenbei. Bei der Erstellung kann ein Image privat
markiert werden. Private Images fehlen in unberechtigten Katalogen; Manifeste und referenzierte Blobs erfordern
eine ausdrückliche L0–L4-Image-Mitgliedschaft oder Administratorzugriff. Die Erstellung liefert `409 Conflict`,
wenn der normalisierte Name lokal oder auf einem einschlägigen aktivierten Spiegel bereits verwendet wird.
Bei einer unklaren Anbieterprüfung liefert sie `503 Service Unavailable`, statt den Namen zu beanspruchen.

Browser-Verwaltungsendpunkte behalten einen menschenlesbaren Klartext-Fehlerkörper und liefern zusätzlich
`X-Renop-Error-Code` für stabile programmgesteuerte Auswertung. Das RenoP-Frontend lokalisiert diesen Code anhand
der aktiven Sprache, statt rohen Servertext anzuzeigen. OCI-Distribution-Endpunkte verwenden weiterhin die
spezifikationsgemäße strukturierte `errors`-Antwort.

Image-Seiten bieten eine paketbezogene Markdown-README. Ein L3-/L4-Mitglied oder Administrator ändert sie über
`PUT /api/docker/repositories/{repo}/images?image={name}`. Der JSON-Wert `description` ist auf 512 KiB begrenzt und
wird mit der gemeinsamen Positivliste für Elemente und URLs dargestellt.

## Versionsprüfung

- **Pfad**: `GET /v2/` oder `HEAD /v2/`.
- **Antwort**:
    - `200 OK` mit `Docker-Distribution-API-Version: registry/2.0`.
    - `401 Unauthorized` mit `Www-Authenticate: Bearer realm="http://.../v2/token",service="renop"`, wenn eine
      Anmeldung erforderlich ist.

---

## Anmeldung mit Bearer-Token

- **Pfad**: `GET /v2/token` oder `GET /v2/auth`.
- **Beschreibung**: Tauscht Basic-Zugangsdaten gegen ein kurzzeitig gültiges Docker-Bearer-Token. Ein API-Token
  benötigt `repository:read` für Pull, `repository:publish` für Push und `repository:delete` zum Löschen
  veröffentlichter Manifeste oder Blobs. Image-Sichtbarkeit und L0–L4-Mitgliedschaft werden vor der Freigabe jeder
  angeforderten Aktion unabhängig geprüft.

---

## Katalog und Tags

### Repositorys auflisten

- **Pfad**: `GET /v2/_catalog`.
- **JSON-Antwort**: `{"repositories": ["my-org/my-app"]}`.

### Tags auflisten

- **Pfad**: `GET /v2/:name/tags/list`.
- **JSON-Antwort**: `{"name": "my-org/my-app", "tags": ["latest", "1.0.0"]}`.

---

## Manifestoperationen

- **Manifest abrufen**: `GET /v2/:name/manifests/:reference`.
- **Manifest hochladen**: `PUT /v2/:name/manifests/:reference`; vorher angelegtes Image und mindestens L1 nötig.
- **Manifest löschen**: `DELETE /v2/:name/manifests/:reference`.

Manifest-JSON ist auf 4 MiB begrenzt. Dieselbe Grenze gilt für lokale Uploads, Spiegelantworten und dauerhaft
gespeicherte Disk-/S3-Objekte. Zu große Inhalte werden vor Parsing oder Zwischenspeicherung abgelehnt. Der
angegebene SHA-256-Digest muss vor Speicherung oder Auslieferung außerdem exakt zu den JSON-Bytes passen.

Manifeste erfordern `schemaVersion: 2`, einen `config`-Deskriptor und ein `layers`-Array; Indizes ein
`manifests`-Array. Jeder Deskriptor benötigt Medientyp, nichtnegative Bytegröße und kanonischen SHA-256-Digest.
Leere Arrays sind zulässig; unbekannte Konfigurations- oder Schichtmedientypen bleiben undurchsichtig.
Optionale `subject`-Deskriptoren unterliegen denselben Prüfungen. OCI-Artefakte mit leerer Konfiguration benötigen
zusätzlich `artifactType`. Manifestbezogene `Content-Type`-Werte müssen zum Körper passen; Zeichensatzparameter
werden unterstützt. Ungültige Manifeste werden vor Kontingentreservierung, Speicherung oder Veröffentlichungsprüfung
abgewiesen.

Referenzierte Blobs müssen sowohl im Speicher als auch in der Datenbank vorhanden sein, zum Ziel-Image gehören
und ihre angegebenen Bytegrößen einhalten. Indexkinder müssen bereits in diesem Image veröffentlicht sein;
gespeichertes JSON, Medientypen, Größen und Digests müssen übereinstimmen. Verschachtelte Referenzen werden mit
höchstens Tiefe 32 und 64 MiB für eindeutige Manifest-JSON-Inhalte geprüft. Dieselben Prüfungen laufen erneut bei
Freigabe einer Veröffentlichung. Fehlender Inhalt liefert `MANIFEST_BLOB_UNKNOWN`, widersprüchliche Metadaten
`MANIFEST_INVALID`, beide mit HTTP 400. Eine fehlgeschlagene Freigabe lässt die Prüfung offen. Ein gültiges
`subject` darf auf ein noch nicht hochgeladenes Manifest verweisen. Jede Prüfung erlaubt höchstens 100000
eindeutige Blob- und Manifestreferenzen.

Blob-Mounts erfordern aktuelle Leserechte für das Quell-Image und passende Quell-Lesebereiche und -Ziele der
Zugangsdaten. Docker-Bearer-Tokens müssen außerdem Quell-`pull` erlauben; ein reines Ziel-Push-Recht reicht nicht.
API-Token-Leserechte werden anhand aktueller Einstellungen erneut geprüft. Ein Mount liefert nur dann 201, wenn
der Blob mit passenden Metadaten im Zielspeicher vorhanden ist. Fehlt er bei getrennten Speicherrepositorys,
liefert der Server 202 mit einer normalen Upload-Sitzung statt einer Referenz ohne gespeicherten Inhalt.
Widersprüche im Quell- oder Zielspeicher werden sicher abgewiesen.

---

## Blob-Schichtoperationen

- **Blob prüfen**: `HEAD /v2/:name/blobs/:digest`.
- **Blob herunterladen**: `GET /v2/:name/blobs/:digest`.
- **Upload starten**: `POST /v2/:name/blobs/uploads/`; unterstützt `?mount=<digest>&from=<other_repo>`.
- **Teil anhängen**: `PATCH /v2/:name/blobs/uploads/:uuid`.
- **Upload abschließen**: `PUT /v2/:name/blobs/uploads/:uuid?digest=sha256:...`.

## Ressourcensperren

Administratoren und Repository-Moderatoren setzen manuelle Sperren mit
`PUT /api/docker/repositories/{repo}/locks?image={name}` und entfernen sie mit
`DELETE /api/docker/repositories/{repo}/locks?image={name}`. Beide Aktionen benötigen ein aktuelles
Browser-Sitzungscookie. API-Tokens können Sperren nicht verwalten. Die Anfrage benennt einen vorhandenen
unveränderlichen Manifest-Digest; leeres `version` sperrt das gesamte Image.

```json
{"version":"sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","mode":"read","reason":"trojan"}
```

Die Modi lauten `write` und `read`. Öffentliche Gründe sind `hold`, `prohibited`, `expired`, `trojan`, `abuse`,
`dmca`, `reup`, `squatting` und `quality`. Lesesperren verhindern auch Änderungen: Nur Administratoren,
Repository-Moderatoren, Eigentümer und Mitwirkende einschließlich L0 dürfen Metadaten einsehen. Schicht- und
Konfigurationsdownloads sowie Mounts aus diesem Image werden allen verweigert. Kataloge, Suche, Tag-Seiten,
Profile und Teamressourcen verwenden dieselben Sichtbarkeitsregeln.

Digest-Sperren erfassen sämtliche Tag-Aliasse sowie referenzierte Kindmanifeste und Blobs eines
Mehrarchitekturindex. Erfasste Referenzen überstehen Neustarts und bleiben bis zum Entfernen ihrer Ursprungssperre
bestehen. Inspektionsantworten enthalten öffentliche Felder `locks`, `inherited`, `moderator`, `member` und
`version_locked`, aber keine Operatoridentitäten. Das Entfernen einer manuellen Sperre erhält System- und
geerbte Beschränkungen. Die Verarbeitung ist auf 8192 Digests und 64 MiB Manifestmetadaten begrenzt. Ungültige
oder zu große Referenzgraphen liefern `400`, ohne die vorherige Sperre zu ändern.

Gesperrte Änderungen liefern `423` mit `X-Renop-Error-Code: resource_locked`, einschließlich Tag-Neuzuordnung,
Veröffentlichungsfreigabe, Teamänderungen unter einer Image-Sperre und Löschung oder Abkündigung des gesamten
Images, sobald eine Version gesperrt ist. Löschung und Ersatz gemeinsamer Blobs prüfen auch Sperren anderer
Images desselben Repositorys. Eingefrorene Spiegelinhalte werden weder aktualisiert noch ersetzt.
